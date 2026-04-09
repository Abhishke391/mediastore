package services

import (
	"fmt"
	"log"

	"github.com/Abhishke391/mediastore/internal/config"
	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/wneessen/go-mail"
)

// EmailService handles sending emails
type EmailService struct {
	config *config.Config
	client *mail.Client
}

// NewEmailService creates a new EmailService
func NewEmailService(cfg *config.Config) (*EmailService, error) {
	client, err := mail.NewClient(cfg.SMTPHost, mail.WithPort(cfg.SMTPPort), mail.WithSMTPAuth(mail.SMTPAuthPlain), mail.WithUsername(cfg.SMTPUser), mail.WithPassword(cfg.SMTPPass))
	if err != nil {
		return nil, fmt.Errorf("failed to create email client: %w", err)
	}

	return &EmailService{
		config: cfg,
		client: client,
	}, nil
}

// SendWelcomeEmail sends a welcome email to a new user
func (s *EmailService) SendWelcomeEmail(user *models.User) error {
	m := mail.NewMsg()
	if err := m.From(s.config.SMTPSender); err != nil {
		return fmt.Errorf("failed to set 'from' address: %w", err)
	}
	if err := m.To(user.Email); err != nil {
		return fmt.Errorf("failed to set 'to' address: %w", err)
	}
	m.Subject("Welcome to MediaStore!")
	m.SetBodyString(mail.TypeTextPlain, fmt.Sprintf("Hi %s,\n\nWelcome to MediaStore! We're glad to have you.", user.Name))

	if err := s.client.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	log.Printf("Welcome email sent to %s", user.Email)
	return nil
}
