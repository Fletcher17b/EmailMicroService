package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func getEnv(key string) (string, error) {
	if value := os.Getenv(key); value != "" {
		return value, nil
	}

	return "", fmt.Errorf("%s not found", key)
}

func Mainloader() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	var appconfig Config

	port, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		return nil, err
	}

	baseURL, err := getEnv("APP_BASE_URL")
	if err != nil {
		return nil, err
	}

	rest_endpoints, err := getEnv("REST_ENDPOINTS")
	if err != nil {
		return nil, err
	}
	appconfig.Rest_endpoints = strings.EqualFold(rest_endpoints, "true")

	mailconfig, err := LoadMailerConfig(port, baseURL)
	if mailconfig == nil {
		return nil, errors.ErrUnsupported // nts: todo switch to correct error designation
	}

	appconfig.Stmpconfig = *mailconfig

	appconfig.Brokerconfig, err = LoadBrokerConfig()
	if err != nil {
		return nil, err
	}

	return &appconfig, nil

}

func LoadMailerConfig(port int, baseURL string) (*SMTPMailer, error) {

	host := os.Getenv("SMTP_HOST")
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_APP_PASSWORD")
	from := os.Getenv("SMTP_FROM")

	if host == "" || user == "" || pass == "" || from == "" {
		return nil, fmt.Errorf("error in mail config")
	}

	SMTPConf := SMTPMailer{
		Host:     host,
		Port:     port,
		Username: user,
		Password: pass,
		From:     from,
		BaseURL:  baseURL,
	}
	return &SMTPConf, nil
}

func LoadBrokerConfig() (BrokerConfig, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		log.Println("No RABBITMQ_URL configured, defaulting to amqp://guest:guest@localhost:5672/")
		url = "amqp://guest:guest@localhost:5672/" //nolint:gosec // Local fallback default
	}

	exchange := os.Getenv("RABBITMQ_EXCHANGE")
	if exchange == "" {
		exchange = "authapi.events"
	}

	return BrokerConfig{
		URL:      url,
		Exchange: exchange,
	}, nil
}
