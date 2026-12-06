package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// Emails are sent through any SMTP server (Gmail, Outlook, your host...).
// Set these in .env:  SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASSWORD, SMTP_FROM
// If SMTP_HOST is empty, nothing is sent: the reply is still saved and shown in the dashboard.

var errMailOff = errors.New("email is not set up")

func mailEnabled() bool { return getEnv("SMTP_HOST", "") != "" }

// validEmail returns the clean address, or "" if it is not a real looking email.
func validEmail(s string) string {
	addr, err := mail.ParseAddress(strings.TrimSpace(s))
	if err != nil || !strings.Contains(addr.Address, ".") {
		return ""
	}
	return addr.Address
}

func sendMail(to, subject, body string) error {
	host := getEnv("SMTP_HOST", "")
	if host == "" {
		return errMailOff
	}
	to = validEmail(to)
	if to == "" {
		return errors.New("bad email address")
	}
	port := getEnv("SMTP_PORT", "587")
	user := getEnv("SMTP_USER", "")
	from := getEnv("SMTP_FROM", user)
	fromAddr := validEmail(from)
	if fromAddr == "" {
		return errors.New("SMTP_FROM is not a valid email")
	}
	// no new lines in the subject, so nobody can add their own headers
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)

	msg := strings.Join([]string{
		"From: " + (&mail.Address{Name: getEnv("SMTP_NAME", "St. Joseph's High School"), Address: fromAddr}).String(),
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		strings.ReplaceAll(body, "\n", "\r\n"),
	}, "\r\n")

	addr := net.JoinHostPort(host, port)
	var conn net.Conn
	var err error
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	if port == "465" { // SSL from the start
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: host})
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if user != "" {
		if err := c.Auth(smtp.PlainAuth("", user, getEnv("SMTP_PASSWORD", ""), host)); err != nil {
			return err
		}
	}
	if err := c.Mail(fromAddr); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// replyMail is the email someone gets when the admin answers their message.
func replyMail(name, subject, question, reply string) (string, string) {
	if subject == "" {
		subject = "your message"
	}
	body := fmt.Sprintf("Dear %s,\n\n%s\n\nRegards,\nSchool office\nSt. Joseph's High School, Khulna\n\n"+
		"---- Your message ----\n%s\n", name, reply, question)
	return "Re: " + subject, body
}

func logMailError(err error) {
	if err != nil && err != errMailOff {
		log.Println("email not sent:", err)
	}
}
