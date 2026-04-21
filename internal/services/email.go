package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"time"

	"github.com/Abhishke391/mediastore/internal/config"
)

type EmailService struct {
	config *config.Config
	auth   smtp.Auth
	// Channel for async email sending
	emailQueue chan *emailJob
	// Context for graceful shutdown
	ctx context.Context
	cancel context.CancelFunc
}

// emailJob represents a queued email task
type emailJob struct {
	to       string
	subject  string
	body     string
	attempts int
	maxRetries int
}

func NewEmailService(cfg *config.Config) (*EmailService, error) {
	var auth smtp.Auth
	// Only create auth if username is provided
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}

	ctx, cancel := context.WithCancel(context.Background())

	es := &EmailService{
		config:     cfg,
		auth:       auth,
		emailQueue: make(chan *emailJob, 100), // Buffer for 100 emails
		ctx:        ctx,
		cancel:     cancel,
	}

	// Start background email worker
	go es.emailWorker()

	return es, nil
}

// emailWorker processes queued emails in the background
func (e *EmailService) emailWorker() {
	for {
		select {
		case <-e.ctx.Done():
			// Drain remaining emails before shutting down
			for len(e.emailQueue) > 0 {
				job := <-e.emailQueue
				e.sendEmailInternal(job)
			}
			return
		case job := <-e.emailQueue:
			if job != nil {
				e.sendEmailInternal(job)
			}
		}
	}
}

// Close gracefully shuts down the email service
func (e *EmailService) Close() {
	e.cancel()
	close(e.emailQueue)
}

// queueEmail adds an email to the queue for asynchronous sending
func (e *EmailService) queueEmail(to, subject, body string) {
	job := &emailJob{
		to:         to,
		subject:    subject,
		body:       body,
		attempts:   0,
		maxRetries: 3,
	}

	select {
	case e.emailQueue <- job:
		log.Printf("Email queued for %s", to)
	case <-e.ctx.Done():
		log.Printf("Email service is shutting down, dropping email to %s", to)
	default:
		log.Printf("Email queue full, dropping email to %s", to)
	}
}

// SendVerificationEmail sends email verification link asynchronously
func (e *EmailService) SendVerificationEmail(to, token string) {
	verificationURL := fmt.Sprintf("%s/verify-email?token=%s", e.config.FrontendURL, token)

	subject := "Verify Your MediaStore Account"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { display: inline-block; padding: 12px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #888; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Welcome to MediaStore!</h1>
        </div>
        <div class="content">
            <h2>Verify Your Email Address</h2>
            <p>Thank you for signing up! Please verify your email address by clicking the button below:</p>
            <a href="%s" class="button">Verify Email</a>
            <p>Or copy and paste this link in your browser:</p>
            <p style="color: #667eea; word-break: break-all;">%s</p>
            <p>This link will expire in 24 hours.</p>
            <p>If you didn't create this account, you can safely ignore this email.</p>
        </div>
        <div class="footer">
            <p>&copy; 2026 MediaStore. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
	`, verificationURL, verificationURL)

	e.queueEmail(to, subject, body)
}

// SendPasswordResetEmail sends password reset link asynchronously
func (e *EmailService) SendPasswordResetEmail(to, token string) {
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", e.config.FrontendURL, token)

	subject := "Reset Your MediaStore Password"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { display: inline-block; padding: 12px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #888; font-size: 12px; }
        .warning { background: #fff3cd; border-left: 4px solid #ffc107; padding: 12px; margin: 20px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Password Reset Request</h1>
        </div>
        <div class="content">
            <h2>Reset Your Password</h2>
            <p>We received a request to reset your password. Click the button below to create a new password:</p>
            <a href="%s" class="button">Reset Password</a>
            <p>Or copy and paste this link in your browser:</p>
            <p style="color: #667eea; word-break: break-all;">%s</p>
            <div class="warning">
                <strong>⚠️ Security Notice:</strong> This link will expire in 1 hour. If you didn't request a password reset, please ignore this email and your password will remain unchanged.
            </div>
        </div>
        <div class="footer">
            <p>&copy; 2026 MediaStore. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
	`, resetURL, resetURL)

	e.queueEmail(to, subject, body)
}

// SendWelcomeEmail sends welcome email asynchronously
func (e *EmailService) SendWelcomeEmail(to, name string) {
	subject := "Welcome to MediaStore!"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { display: inline-block; padding: 12px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .feature { background: white; padding: 15px; margin: 10px 0; border-left: 4px solid #667eea; }
        .footer { text-align: center; margin-top: 20px; color: #888; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🎉 Welcome to MediaStore!</h1>
        </div>
        <div class="content">
            <h2>Hi %%s,</h2>
            <p>Your account is now verified and ready to use! Here's what you can do:</p>
            
            <div class="feature">
                <strong>📁 Upload Files</strong><br>
                Store images, videos, and documents with automatic optimization
            </div>
            
            <div class="feature">
                <strong>🔄 Transform Images</strong><br>
                Resize, crop, blur, and convert formats on-the-fly
            </div>
            
            <div class="feature">
                <strong>🔑 API Access</strong><br>
                Generate API keys to integrate MediaStore into your apps
            </div>
            
            <div class="feature">
                <strong>📊 Analytics</strong><br>
                Track your usage and storage with detailed analytics
            </div>
            
            <a href="%%s/dashboard" class="button">Go to Dashboard</a>
            
            <p>Need help? Check out our <a href="%%s/docs">documentation</a> or contact support.</p>
        </div>
        <div class="footer">
            <p>&copy; 2026 MediaStore. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
	`, name, e.config.FrontendURL, e.config.FrontendURL)

	e.queueEmail(to, subject, body)
}

// sendEmailInternal sends an email using SMTP with retries
func (e *EmailService) sendEmailInternal(job *emailJob) {
	// Build email message
	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n"+
		"\r\n"+
		"%s\r\n", e.config.SMTPFrom, job.to, job.subject, job.body))

	log.Printf("Processing email job for %s (attempt %d/%d)", job.to, job.attempts+1, job.maxRetries)

	if err := e.sendEmail(job.to, msg); err != nil {
		job.attempts++
		if job.attempts < job.maxRetries {
			log.Printf("Email send failed for %s, retrying... Error: %v", job.to, err)
			// Re-queue the job for retry
			select {
			case e.emailQueue <- job:
				// Successfully requeued
			case <-e.ctx.Done():
				log.Printf("Email service shutting down, dropping retry for %s", job.to)
			default:
				log.Printf("Queue full, dropping retry for %s", job.to)
			}
		} else {
			log.Printf("Email send failed for %s after %d attempts: %v", job.to, job.maxRetries, err)
		}
	} else {
		log.Printf("Email sent successfully to %s", job.to)
	}
}

// sendEmail sends an email using SMTP with TLS/STARTTLS support and timeouts
func (e *EmailService) sendEmail(to string, msg []byte) error {
	addr := fmt.Sprintf("%s:%d", e.config.SMTPHost, e.config.SMTPPort)

	// Create a dialer with timeout
	var dialer net.Dialer
	dialer.Timeout = 10 * time.Second

	// Create TLS configuration
	tlsConfig := &tls.Config{
		ServerName: e.config.SMTPHost,
	}

	// Try connecting with TLS first (for implicit TLS on port 465)
	conn, err := tls.DialWithDialer(&dialer, "tcp", addr, tlsConfig)
	if err != nil {
		// If TLS connection fails, try plain connection (for STARTTLS on port 587 or unencrypted)
		netConn, err := dialer.Dial("tcp", addr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		client, err := smtp.NewClient(netConn, e.config.SMTPHost)
		if err != nil {
			_ = netConn.Close()
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer func() {
			_ = client.Close()
		}()

		// Set deadline for operations
		_ = netConn.SetDeadline(time.Now().Add(30 * time.Second))

		// Try STARTTLS
		if err := client.StartTLS(tlsConfig); err != nil {
			log.Printf("STARTTLS failed (continuing anyway): %v", err)
		}

		// Authenticate if auth is provided
		if e.auth != nil {
			if err := client.Auth(e.auth); err != nil {
				return fmt.Errorf("authentication failed: %w", err)
			}
		}

		// Send mail
		if err := client.Mail(e.config.SMTPFrom); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("failed to get data writer: %w", err)
		}

		if _, err := w.Write(msg); err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}

		if err := w.Close(); err != nil {
			return fmt.Errorf("failed to close data writer: %w", err)
		}

		return client.Quit()
	}

	// Connection was via TLS (implicit TLS)
	client, err := smtp.NewClient(conn, e.config.SMTPHost)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	// Set deadline for operations
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	// Authenticate if auth is provided
	if e.auth != nil {
		if err := client.Auth(e.auth); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
	}

	// Send mail
	if err := client.Mail(e.config.SMTPFrom); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}

