package utils

import (
    "bytes"
    "fmt"
    "html/template"
    "net/smtp"
    "os"
)

// SendEmail sends a simple text or HTML email using SMTP
func SendEmail(to string, subject string, body string, isHTML bool) error {
    smtpHost := "smtp.gmail.com"
    smtpPort := "587"
    smtpUser :=	os.Getenv("ADMIN_EMAIL")
    smtpPass := os.Getenv("ADMIN_EMAIL_PASSWORD")

    var contentType string
    if isHTML {
        contentType = "Content-Type: text/html; charset=UTF-8"
    } else {
        contentType = "Content-Type: text/plain; charset=UTF-8"
    }

    msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n%s\r\n\r\n%s",
        smtpUser, to, subject, contentType, body)

    auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
    addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
    if err := smtp.SendMail(addr, auth, smtpUser, []string{to}, []byte(msg)); err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }
    return nil
}

// SendBookingConfirmationEmail sends a nicely formatted booking confirmation
func SendBookingConfirmationEmail(userEmail, userName string, bookingID uint, eventName string) error {
    tmpl := `
        <h2>Booking Confirmed!</h2>
        <p>Hello {{.Name}},</p>
        <p>Your booking for <b>{{.Event}}</b> is confirmed.</p>
        <p>Booking ID: <b>{{.BookingID}}</b></p>
        <p>Thank you for booking with us!</p>
    `
    data := struct {
        Name      string
        Event     string
        BookingID uint
    }{
        Name:      userName,
        Event:     eventName,
        BookingID: bookingID,
    }

    t, err := template.New("email").Parse(tmpl)
    if err != nil {
        return err
    }

    var body bytes.Buffer
    if err := t.Execute(&body, data); err != nil {
        return err
    }

    return SendEmail(userEmail, "Your Booking is Confirmed!", body.String(), true)
}
