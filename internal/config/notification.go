package config

type NotificationConfig struct {
	SlackWebhookURL string

	SMTPHost string
	SMTPPort string

	SMTPUsername string
	SMTPPassword string

	EmailFrom string
	EmailTo   string
}

func LoadNotificationConfig() NotificationConfig {

	return NotificationConfig{
		SlackWebhookURL: getEnv(
			"SLACK_WEBHOOK_URL",
			"",
		),

		SMTPHost: getEnv(
			"SMTP_HOST",
			"",
		),

		SMTPPort: getEnv(
			"SMTP_PORT",
			"587",
		),

		SMTPUsername: getEnv(
			"SMTP_USERNAME",
			"",
		),

		SMTPPassword: getEnv(
			"SMTP_PASSWORD",
			"",
		),

		EmailFrom: getEnv(
			"EMAIL_FROM",
			"",
		),

		EmailTo: getEnv(
			"EMAIL_TO",
			"",
		),
	}
}