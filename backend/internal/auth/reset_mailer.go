package auth

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ResetMailer struct {
	address, host, port, username, password, from, resetURL string
}

func NewResetMailer(address, username, password, from, publicOrigin string) (*ResetMailer, error) {
	if address == "" && username == "" && password == "" && from == "" {
		return nil, nil
	}
	host, port, err := net.SplitHostPort(address)
	number, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || portErr != nil || number == 0 ||
		username == "" || password == "" || !isEmail(from) {
		return nil, errors.New("invalid SMTP configuration")
	}
	if publicOrigin == "" {
		publicOrigin = "https://pochta-premium.tech"
	}
	origin, err := url.Parse(publicOrigin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil ||
		(origin.Path != "" && origin.EscapedPath() != "/") || origin.ForceQuery ||
		origin.RawQuery != "" || strings.Contains(publicOrigin, "#") {
		return nil, errors.New("PASSWORD_RESET_ORIGIN must be an HTTPS origin")
	}
	return &ResetMailer{address, host, strconv.FormatUint(number, 10), username, password, from,
		origin.JoinPath("auth", "reset-password").String()}, nil
}

func (m *ResetMailer) sendCode(ctx context.Context, email, code string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", m.address)
	if err != nil {
		return fmt.Errorf("connect to SMTP: %w", err)
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set SMTP deadline: %w", err)
	}

	tlsConfig := &tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12}
	transport := conn
	if m.port == "465" {
		transport = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(transport, m.host)
	if err != nil {
		return fmt.Errorf("start SMTP session: %w", err)
	}
	if m.port != "465" {
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("secure SMTP session: %w", err)
		}
	}
	if err := client.Auth(smtp.PlainAuth("", m.username, m.password, m.host)); err != nil {
		return fmt.Errorf("authenticate to SMTP: %w", err)
	}
	if err := client.Mail(m.from); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := client.Rcpt(email); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open SMTP message: %w", err)
	}
	if _, err := writer.Write(resetEmail(m.from, email, code, m.resetURL)); err != nil {
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("submit SMTP message: %w", err)
	}
	_ = client.Quit()
	return nil
}

func resetEmail(from, to, code, resetURL string) []byte {
	var message bytes.Buffer
	fmt.Fprintf(&message, "From: <%s>\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\n",
		from, to, mime.BEncoding.Encode("UTF-8", "Код восстановления пароля"), time.Now().UTC().Format(time.RFC1123Z))
	message.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	body := quotedprintable.NewWriter(&message)
	_, _ = fmt.Fprintf(body, "Код восстановления пароля для «Почта Премиум»: %s\r\n\r\n", code)
	credentials := url.Values{"email": {to}, "code": {code}}
	_, _ = fmt.Fprintf(body, "Чтобы сразу задать новый пароль, откройте ссылку ниже. Если вы уже открыли форму, можно ввести код вручную.\r\n\r\n%s#%s\r\n\r\n",
		resetURL, credentials.Encode())
	_, _ = fmt.Fprint(body, "Код действует 10 минут. Если вы не запрашивали смену пароля, проигнорируйте письмо.\r\n")
	_ = body.Close()
	return message.Bytes()
}
