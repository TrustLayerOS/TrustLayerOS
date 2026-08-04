package mail

import (
	"fmt"
	"net/smtp"
	"strings"
)

// Config holds SMTP connection settings.
type Config struct {
	Host     string
	Port     int
	From     string
	User     string
	Password string
}

// Sender sends transactional email via SMTP (Mailpit in development).
type Sender struct {
	cfg Config
}

func NewSender(cfg Config) *Sender {
	return &Sender{cfg: cfg}
}

// Send delivers a plain-text email. Auth is optional (Mailpit needs none).
func (s *Sender) Send(to, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	from := s.cfg.From
	if from == "" {
		from = "noreply@trustlayer.local"
	}

	msg := strings.Builder{}
	msg.WriteString(fmt.Sprintf("From: TrustLayer <%s>\r\n", from))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", to))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)

	var auth smtp.Auth
	if s.cfg.User != "" {
		auth = smtp.PlainAuth("", s.cfg.User, s.cfg.Password, s.cfg.Host)
	}

	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}

// InvitationEmail builds and sends an org invitation.
func (s *Sender) InvitationEmail(to, inviterName, orgName, role, acceptURL string) error {
	subject := fmt.Sprintf("You're invited to join %s on TrustLayer", orgName)
	body := fmt.Sprintf(`Hi,

%s invited you to join %s on TrustLayer as a %s.

Accept your invitation:
%s

This link expires in 7 days.

— TrustLayer
`, inviterName, orgName, role, acceptURL)

	return s.Send(to, subject, body)
}
