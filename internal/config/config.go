package config

import "os"

type Config struct {
	DBDSN    string
	HTTPAddr string
}

func Load() Config {
	return Config{
		DBDSN: getEnv(
			"DB_DSN",
			"user=postgres password=123 dbname=KeyboardGO sslmode=disable host=localhost port=5432",
		),
		HTTPAddr: getEnv("HTTP_ADDR", ":1000"),
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}