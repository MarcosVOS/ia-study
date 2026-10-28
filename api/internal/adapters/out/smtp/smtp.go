// Package smtp sends email through an SMTP server with the standard library (item 0007,
// door 6): Mailpit in DEV. net/smtp upgrades to STARTTLS when the server offers it.
package smtp

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	netsmtp "net/smtp"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// Mailer implements app.Mailer.
type Mailer struct {
	addr string
	from *mail.Address
}

var _ app.Mailer = (*Mailer)(nil)

// senderName is the display name of every email. It is not part of SMTP_FROM: a value with
// a space and angle brackets cannot be written in .env so that both the shell and make read it.
const senderName = "IA Study"

// New builds a mailer for the server at addr (host:port), sending from the address from.
func New(addr, from string) (*Mailer, error) {
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("SMTP_FROM %q: %w", from, err)
	}
	return &Mailer{addr: addr, from: &mail.Address{Name: senderName, Address: sender.Address}}, nil
}

// Send delivers m as a plain-text UTF-8 message.
func (m *Mailer) Send(ctx context.Context, msg app.Message) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", m.addr)
	if err != nil {
		return err
	}
	host, _, _ := net.SplitHostPort(m.addr)
	c, err := netsmtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(nil); err != nil {
			return err
		}
	}
	if err := c.Mail(m.from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(msg.To); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(m.render(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func (m *Mailer) render(msg app.Message) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", m.from.String())
	fmt.Fprintf(&b, "To: %s\r\n", msg.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", msg.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	qp := quotedprintable.NewWriter(&b)
	_, _ = qp.Write(bytes.ReplaceAll([]byte(msg.Text), []byte("\n"), []byte("\r\n")))
	_ = qp.Close()
	return b.Bytes()
}
