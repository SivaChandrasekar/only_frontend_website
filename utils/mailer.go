package utils

import (
	"architect-backend/models"
	"fmt"
	"net/smtp"
	"os"
)

func SendInquiryEmail(lead models.ContactLead) error {
	// 1. Configuration
	from := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD") // This should be a Gmail App Password
	to := "sivasanthosh51788@gmail.com"
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	if from == "" || password == "" {
		return fmt.Errorf("SMTP credentials not set in environment")
	}

	// 2. Build Message
	subject := fmt.Sprintf("Subject: 🏠 New Project Inquiry from %s %s\n", lead.FirstName, lead.LastName)
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	
	body := fmt.Sprintf(`
		<html>
		<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
			<div style="max-width: 600px; margin: 0 auto; border: 1px solid #eee; padding: 20px;">
				<h2 style="color: #C5A46D;">New Project Inquiry</h2>
				<p>You have received a new message from the SJ Architects website contact form.</p>
				<hr style="border: 0; border-top: 1px solid #eee;">
				<table style="width: 100%%;">
					<tr><td style="font-weight: bold; width: 120px;">Client:</td><td>%s %s</td></tr>
					<tr><td style="font-weight: bold;">Email:</td><td>%s</td></tr>
					<tr><td style="font-weight: bold;">Phone:</td><td>%s</td></tr>
				</table>
				<h4 style="margin-top: 20px; color: #C5A46D;">Project Details / Scope:</h4>
				<div style="background: #f9f9f9; padding: 15px; border-left: 4px solid #C5A46D;">
					%s
				</div>
				<p style="font-size: 0.8em; color: #999; margin-top: 30px;">
					Sent from SJ Architects Web Portal
				</p>
			</div>
		</body>
		</html>
	`, lead.FirstName, lead.LastName, lead.Email, lead.Phone, lead.Comments)

	message := []byte(subject + mime + body)

	// 3. Authentication
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// 4. Sending
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, message)
	if err != nil {
		return err
	}

	return nil
}
