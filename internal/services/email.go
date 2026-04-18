package services

import (
	"fmt"
	"net/smtp"

	"github.com/Abhishke391/mediastore/internal/config"
)

type EmailService struct {
	config *config.Config
	auth   smtp.Auth
}

func NewEmailService(cfg *config.Config) (*EmailService, error) {
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)

	return &EmailService{
		config: cfg,
		auth:   auth,
	}, nil
}

// SendVerificationEmail sends email verification link
func (e *EmailService) SendVerificationEmail(to, token string) error {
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

	return e.sendEmail(to, subject, body)
}

// SendPasswordResetEmail sends password reset link
func (e *EmailService) SendPasswordResetEmail(to, token string) error {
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

	return e.sendEmail(to, subject, body)
}

// sendEmail sends an email using SMTP
func (e *EmailService) sendEmail(to, subject, body string) error {
	// Build email message
	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n"+
		"\r\n"+
		"%s\r\n", e.config.SMTPFrom, to, subject, body))

	// Send email
	addr := fmt.Sprintf("%s:%s", e.config.SMTPHost, e.config.SMTPPort)
	err := smtp.SendMail(addr, e.auth, e.config.SMTPFrom, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendWelcomeEmail sends welcome email after verification
func (e *EmailService) SendWelcomeEmail(to, name string) error {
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
            <h2>Hi %s,</h2>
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
            
            <a href="%s/dashboard" class="button">Go to Dashboard</a>
            
            <p>Need help? Check out our <a href="%s/docs">documentation</a> or contact support.</p>
        </div>
        <div class="footer">
            <p>&copy; 2026 MediaStore. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
	`, name, e.config.FrontendURL, e.config.FrontendURL)

	return e.sendEmail(to, subject, body)
}
