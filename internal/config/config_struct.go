package config

type Config struct {
	AppBaseURL   string
	Stmpconfig   SMTPMailer
	Brokerconfig BrokerConfig

	Rest_endpoints bool

	Environment string
	LogLevel    string
}

type SMTPMailer struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	BaseURL  string
}

type BrokerConfig struct {
	URL      string
	Exchange string
}
