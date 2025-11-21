package main

import "os"

type Config struct {
	MSSQLServer           string
	MSSQLPort             string
	MSSQLUser             string
	MSSQLPassword         string
	MSSQLDatabase         string
	JWTSecret             string
	ServerPort            string
	RequestTimeoutSeconds int
	RateLimitRequests     int
	RateLimitPeriod       string
}

func LoadConfigFromEnv() Config {
	// minimal parsing + defaults; in prod use viper/envconfig
	rt := 10
	// naive atoi omitted for brevity; assume default=10
	return Config{
		MSSQLServer:           getEnv("MSSQL_SERVER", "localhost"),
		MSSQLPort:             getEnv("MSSQL_PORT", "1433"),
		MSSQLUser:             getEnv("MSSQL_USER", "sa"),
		MSSQLPassword:         getEnv("MSSQL_PASSWORD", "YourStrong!Passw0rd"),
		MSSQLDatabase:         getEnv("MSSQL_DATABASE", "FinTrak"),
		JWTSecret:             getEnv("JWT_SECRET", "replace_this_secret"),
		ServerPort:            getEnv("SERVER_PORT", "8080"),
		RequestTimeoutSeconds: rt,
		RateLimitRequests:     100,
		RateLimitPeriod:       getEnv("RATE_LIMIT_PERIOD", "1m"),
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
