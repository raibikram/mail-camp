package mailer

// Config holds SMTP configuration for the mailer.
type Config struct {
	Host        string
	Port        string
	SenderEmail string
}
