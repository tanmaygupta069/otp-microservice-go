package mailer

import (
	"github.com/tanmaygupta069/otp-microservice-go/config"
	"net/smtp"
	"fmt"
)

var cfg,_ = config.GetConfig()

type MailerInterface interface{
	SendOtp(mail string,otp int) (string,error)
}

type MailerImplementation struct{
	SMTPServer   string
	Port         string
	SenderEmail  string
	SenderPass   string
}

func NewMailer() *MailerImplementation{
	return &MailerImplementation{
		SMTPServer:  cfg.MailerConfig.SMTPServer,
		Port:        cfg.MailerConfig.Port,
		SenderEmail: cfg.MailerConfig.SenderEmail,
		SenderPass:  cfg.MailerConfig.SenderPass,
	}
}

func (m *MailerImplementation) SendOtp(recipientEmail string, otp int) error {
	auth := smtp.PlainAuth("", m.SenderEmail, m.SenderPass, m.SMTPServer)

	subject := "Your OTP Code"
	body := fmt.Sprintf("Your OTP code is: %d", otp)
	msg := []byte("To: " + recipientEmail + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" + body + "\r\n")

	addr := m.SMTPServer + ":" + m.Port

	err := smtp.SendMail(addr, auth, m.SenderEmail, []string{recipientEmail}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}