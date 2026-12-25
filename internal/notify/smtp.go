package notify

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

func SanitizeHeaderValue(val string) (string, error) {
	if strings.ContainsAny(val, "\r\n\x00") {
		return "", errors.New("header value contains forbidden CRLF or null byte")
	}
	return strings.TrimSpace(val), nil
}

func ParseRecipients(raw string) ([]string, error) {
	if strings.ContainsAny(raw, "\r\n\x00") {
		return nil, errors.New("recipients contain forbidden CRLF or null byte")
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool)
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		addr, err := mail.ParseAddress(trimmed)
		if err != nil || strings.TrimSpace(addr.Address) == "" {
			return nil, fmt.Errorf("invalid recipient email address: %q", trimmed)
		}
		lower := strings.ToLower(addr.Address)
		if !seen[lower] {
			seen[lower] = true
			out = append(out, addr.Address)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("at least one valid recipient email address is required")
	}
	return out, nil
}

func BuildSMTPMessage(fromAddr, fromName string, recipients []string, subject, body string) ([]byte, error) {
	cleanFrom, err := SanitizeHeaderValue(fromAddr)
	if err != nil || cleanFrom == "" {
		return nil, errors.New("invalid from_address")
	}
	parsedFrom, err := mail.ParseAddress(cleanFrom)
	if err != nil {
		return nil, fmt.Errorf("invalid from_address: %w", err)
	}
	cleanName, err := SanitizeHeaderValue(fromName)
	if err != nil {
		return nil, fmt.Errorf("invalid from_name: %w", err)
	}
	cleanSubject, err := SanitizeHeaderValue(subject)
	if err != nil {
		return nil, fmt.Errorf("invalid subject: %w", err)
	}
	if len(recipients) == 0 {
		return nil, errors.New("at least one recipient is required")
	}
	cleanRecips := make([]string, 0, len(recipients))
	for _, r := range recipients {
		cr, rErr := SanitizeHeaderValue(r)
		if rErr != nil {
			return nil, fmt.Errorf("invalid recipient: %w", rErr)
		}
		pr, pErr := mail.ParseAddress(cr)
		if pErr != nil {
			return nil, fmt.Errorf("invalid recipient %q: %w", cr, pErr)
		}
		cleanRecips = append(cleanRecips, pr.Address)
	}

	fromHeader := (&mail.Address{Name: cleanName, Address: parsedFrom.Address}).String()
	var b strings.Builder
	b.WriteString("From: " + fromHeader + "\r\n")
	b.WriteString("To: " + strings.Join(cleanRecips, ", ") + "\r\n")
	b.WriteString("Subject: " + cleanSubject + "\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n"))
	b.WriteString("\r\n")
	return []byte(b.String()), nil
}

func SendEmail(ctx context.Context, cfg SMTPConfig, subject, body string) error {
	host, err := SanitizeHeaderValue(cfg.Host)
	if err != nil || host == "" {
		return errors.New("smtp host is required")
	}
	port := cfg.Port
	if port < 1 || port > 65535 {
		port = 587
	}
	recipients, err := ParseRecipients(cfg.Recipients)
	if err != nil {
		return err
	}
	msg, err := BuildSMTPMessage(cfg.FromAddress, cfg.FromName, recipients, subject, body)
	if err != nil {
		return err
	}
	parsedFrom, _ := mail.ParseAddress(strings.TrimSpace(cfg.FromAddress))

	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	enc := strings.ToLower(strings.TrimSpace(cfg.Encryption))
	if enc == "" {
		enc = "starttls"
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second}
	tlsCfg := &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}

	var conn net.Conn
	if enc == "tls" {
		rawConn, dErr := dialer.DialContext(ctx, "tcp", addr)
		if dErr != nil {
			return fmt.Errorf("smtp tls dial failed: %w", dErr)
		}
		tConn := tls.Client(rawConn, tlsCfg)
		if hErr := tConn.HandshakeContext(ctx); hErr != nil {
			_ = rawConn.Close()
			return fmt.Errorf("smtp tls handshake failed: %w", hErr)
		}
		conn = tConn
	} else {
		rawConn, dErr := dialer.DialContext(ctx, "tcp", addr)
		if dErr != nil {
			return fmt.Errorf("smtp dial failed: %w", dErr)
		}
		conn = rawConn
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp client init failed: %w", err)
	}
	defer func() { _ = client.Close() }()

	if enc == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("smtp server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("smtp starttls failed: %w", err)
		}
	}

	if strings.TrimSpace(cfg.Username) != "" {
		auth := smtp.PlainAuth("", cfg.Username, cfg.Password, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth failed: %w", err)
		}
	}

	if err := client.Mail(parsedFrom.Address); err != nil {
		return fmt.Errorf("smtp MAIL FROM failed: %w", err)
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp RCPT TO failed: %w", err)
		}
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA failed: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		_ = w.Close()
		return fmt.Errorf("smtp write failed: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp close data failed: %w", err)
	}
	return client.Quit()
}
