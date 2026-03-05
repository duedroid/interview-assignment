package config

import "time"

type Config struct {
	Port               string
	CorsAllowOrigin    []string
	JWTSecret          string
	JWTExpiration      time.Duration
	InfraAPIBaseURL    string
	InfraAPITimeout    time.Duration
	InfraAPIMaxRetries int
	InfraAPIRetryDelay time.Duration
}

func LoadConfig() *Config {
	return &Config{
		Port:               "8080",
		CorsAllowOrigin:    []string{"http://localhost:3000"},
		JWTSecret:          "secret",
		JWTExpiration:      time.Hour * 1,
		InfraAPIBaseURL:    "http://localhost:8081",
		InfraAPITimeout:    time.Second * 5,
		InfraAPIMaxRetries: 2,
		InfraAPIRetryDelay: time.Second * 1,
	}
}
