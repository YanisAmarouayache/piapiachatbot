package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                     string
	DatabaseURL              string
	TwilioAccountSID         string
	TwilioAuthToken          string
	TwilioWhatsAppFrom       string
	TwilioSignatureValidation bool
	MetaVerifyToken          string
}

func Load() Config {
	return Config{
		Port:                      getEnv("PORT", "8080"),
		DatabaseURL:               getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/hotel_chat?sslmode=disable"),
		TwilioAccountSID:          os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:           os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioWhatsAppFrom:        getEnv("TWILIO_WHATSAPP_FROM", "whatsapp:+14155238886"),
		TwilioSignatureValidation: getBool("TWILIO_SIGNATURE_VALIDATION", false),
		MetaVerifyToken:           getEnv("META_VERIFY_TOKEN", "change-me"),
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getBool(k string, def bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
