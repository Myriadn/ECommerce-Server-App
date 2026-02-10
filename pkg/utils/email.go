package utils

import (
	"crypto/tls"
	"fmt"

	"go.uber.org/zap"
	"gopkg.in/gomail.v2"
)

type EmailService struct {
	config *Config
}

func NewEmailService(config *Config) *EmailService {
	return &EmailService{config: config}
}

func (s *EmailService) SendPasswordResetEmail(toEmail, token string) error {
	resetURL := fmt.Sprintf("http://localhost:3000/reset-password?token=%s", token)

	subject := "Password Reset Request - E-Commerce Platform"
	body := fmt.Sprintf(`
		<html>
			<head>
				<style>
					body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
					.container { max-width: 600px; margin: 0 auto; padding: 20px; }
					.header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
					.content { background-color: #f9f9f9; padding: 20px; }
					.button { display: inline-block; padding: 12px 24px; background-color: #4CAF50; color: white; text-decoration: none; border-radius: 4px; margin: 20px 0; }
					.footer { text-align: center; padding: 20px; font-size: 12px; color: #666; }
				</style>
			</head>
			<body>
				<div class="container">
					<div class="header">
						<h2>Password Reset Request</h2>
					</div>
					<div class="content">
						<p>Hello,</p>
						<p>You requested to reset your password for your E-Commerce Platform account.</p>
						<p>Click the button below to reset your password:</p>
						<p style="text-align: center;">
							<a href="%s" class="button">Reset Password</a>
						</p>
						<p>Or copy this link to your browser:</p>
						<p style="word-break: break-all; background-color: #e9e9e9; padding: 10px;">%s</p>
						<p><strong>This link will expire in 1 hour.</strong></p>
						<p>If you didn't request this password reset, please ignore this email or contact support if you have concerns.</p>
					</div>
					<div class="footer">
						<p>&copy; 2025 E-Commerce Platform. All rights reserved.</p>
					</div>
				</div>
			</body>
		</html>
	`, resetURL, resetURL)

	return s.sendEmail(toEmail, subject, body)
}

func (s *EmailService) sendEmail(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.config.SMTP.FromEmail)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(
		s.config.SMTP.Host,
		s.config.SMTP.Port,
		s.config.SMTP.Username,
		s.config.SMTP.Password,
	)

	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		Error("Failed to send email", zap.String("to", to), zap.Error(err))
		return err
	}

	Info("Email sent successfully", zap.String("to", to), zap.String("subject", subject))
	return nil
}
