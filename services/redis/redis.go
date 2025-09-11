package redis

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func RDB() *redis.Client {
	return rdb
}

func Ctx() context.Context {
	return ctx
}


var (
    ErrNotFound      = errors.New("reservation not found")
    ErrNotAuthorized = errors.New("not authorized")
    ErrExpired       = errors.New("reservation expired")
    ErrSoldOut       = errors.New("sold_out")
)

// InitRedis initializes Upstash Redis client with TLS
func InitRedis(url, password string) {
	// Configure TLS for Upstash Redis
	rdb = redis.NewClient(&redis.Options{
		Addr:     url, // host:port format
		Password: password,
		DB:       0,
		TLSConfig: &tls.Config{
			InsecureSkipVerify: false, // Set to true only for testing
		},
	})
	
	// Test connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis ping failed: %v", err)
	}
	
	log.Println("Connected to Upstash Redis successfully")
}

// SyncEventCapacity sets available seats for an event
func SyncEventCapacity(eventID uint, capacity uint, bookedCount uint) error {
    key := fmt.Sprintf("available:%d", eventID)
    remaining := int64(capacity) - int64(bookedCount)
    if remaining < 0 {
        remaining = 0
    }
    return rdb.Set(ctx, key, remaining, 0).Err()
}

// ReserveSeat reserves a seat in Redis and returns reservation_id
func ReserveSeat(eventID uint, userID uint, ttl time.Duration, idempotencyKey string) (string, time.Time, error) {
    availKey := fmt.Sprintf("available:%d", eventID)
    resID := uuid.New().String()
    resKey := fmt.Sprintf("reservation:%s", resID)
    zKey := fmt.Sprintf("reservations:%d", eventID)
    expiresAt := time.Now().Add(ttl).Unix()

    script := `
    local existing = redis.call('GET', KEYS[4])
    if existing then
        local exp = redis.call('HGET', 'reservation:' .. existing, 'expires_at')
        return {existing, exp}
    end
    local avail = redis.call('GET', KEYS[1])
    if not avail or tonumber(avail) <= 0 then
        return 'SOLD_OUT'
    end
    redis.call('DECR', KEYS[1])
    redis.call('HSET', KEYS[2],
        'user_id', ARGV[1],
        'event_id', ARGV[2],
        'status', 'reserved',
        'expires_at', ARGV[3],
        'idempotency_key', ARGV[4]
    )
    redis.call('ZADD', KEYS[3], ARGV[3], ARGV[5])
    return ARGV[5]
    `

    result, err := rdb.Eval(ctx, script,
        []string{availKey, resKey, zKey},
        fmt.Sprint(userID),
        fmt.Sprint(eventID),
        fmt.Sprint(expiresAt),
        idempotencyKey,
        resID,
    ).Result()

    if result == "SOLD_OUT" {
        return "", time.Time{}, ErrSoldOut
    }

    if err != nil {
        return "", time.Time{}, err
    }

    return fmt.Sprint(result), time.Unix(expiresAt, 0), nil
}

// ConfirmReservation validates reservation and removes it atomically.
// Returns userID and eventID for DB persistence.
func ConfirmReservation(reservationID string, userID uint) (uint, uint, error) {
    resKey := fmt.Sprintf("reservation:%s", reservationID)

    vals, err := rdb.HMGet(ctx, resKey, "user_id", "event_id", "expires_at").Result()
    if err != nil {
        return 0, 0, err
    }
    if vals[0] == nil {
        return 0, 0, ErrNotFound
    }

    // Validate ownership
    storedUserID, _ := strconv.ParseUint(fmt.Sprint(vals[0]), 10, 64)
    if uint(storedUserID) != userID {
        return 0, 0, ErrNotAuthorized
    }

    // Validate expiration
    expiresAt, _ := strconv.ParseInt(fmt.Sprint(vals[2]), 10, 64)
    if time.Now().Unix() > expiresAt {
        // Remove expired reservation and restore seat
        CancelReservation(reservationID, userID)
        return 0, 0, ErrExpired
    }

    // Fetch eventID
    evID, _ := strconv.ParseUint(fmt.Sprint(vals[1]), 10, 64)
    eventID := uint(evID)

    // Delete reservation and remove from sorted set
    zKey := fmt.Sprintf("reservations:%d", eventID)
    pipe := rdb.TxPipeline()
    pipe.Del(ctx, resKey)
    pipe.ZRem(ctx, zKey, reservationID)
    _, err = pipe.Exec(ctx)
    if err != nil {
        return 0, 0, err
    }

    return userID, eventID, nil
}

// CancelReservation removes reservation and restores available seat
func CancelReservation(reservationID string, userID uint) error {
    resKey := fmt.Sprintf("reservation:%s", reservationID)

    vals, err := rdb.HMGet(ctx, resKey, "user_id", "event_id").Result()
    if err != nil {
        return err
    }
    if vals[0] == nil {
        return ErrNotFound
    }

    // Validate ownership
    storedUserID, _ := strconv.ParseUint(fmt.Sprint(vals[0]), 10, 64)
    if uint(storedUserID) != userID {
        return ErrNotAuthorized
    }

    eventID, _ := strconv.ParseUint(fmt.Sprint(vals[1]), 10, 64)
    availKey := fmt.Sprintf("available:%d", eventID)
    zKey := fmt.Sprintf("reservations:%d", eventID)

    pipe := rdb.TxPipeline()
    pipe.Del(ctx, resKey)
    pipe.ZRem(ctx, zKey, reservationID)
    pipe.Incr(ctx, availKey)
    _, err = pipe.Exec(ctx)
    return err
}

// RunJanitor periodically checks for expired reservations and cancels them
func RunJanitor() {
    ticker := time.NewTicker(1 * time.Minute)
    defer ticker.Stop()

    for range ticker.C {
        now := time.Now().Unix()

        // scan all reservation sets: reservations:<event_id>
        iter := rdb.Scan(ctx, 0, "reservations:*", 0).Iterator()
        for iter.Next(ctx) {
            zKey := iter.Val()

            // find expired reservations
            expired, err := rdb.ZRangeByScore(ctx, zKey, &redis.ZRangeBy{
                Min: "0",
                Max: fmt.Sprintf("%d", now),
            }).Result()
            if err != nil {
                log.Println("janitor scan error:", err)
                continue
            }

            for _, resID := range expired {
                // get user_id from reservation hash
                resKey := fmt.Sprintf("reservation:%s", resID)
                userIDStr, err := rdb.HGet(ctx, resKey, "user_id").Result()
                if err != nil {
                    if err != redis.Nil {
                        log.Println("janitor HGet error:", err)
                    }
                    continue
                }
                userID, _ := strconv.ParseUint(userIDStr, 10, 64)

                // reuse existing cancel logic
                if err := CancelReservation(resID, uint(userID)); err != nil {
                    log.Printf("janitor failed to cancel %s: %v\n", resID, err)
                } else {
                    log.Printf("janitor cancelled expired reservation %s\n", resID)
                }
            }
        }
        if err := iter.Err(); err != nil {
            log.Println("janitor iteration error:", err)
        }
    }
}

