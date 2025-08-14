package config

import "github.com/spf13/viper"

type Config struct {
	RabbitURL   string
	DatabaseURL string
	Workers     int32
	JWTIssuer   string
	JWTAud      string
	JWTPublic   string
	HTTPPort    string
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")
	v.AutomaticEnv()

	// Set defaults
	v.SetDefault("workers", 3)
	v.SetDefault("http_port", "8000")
	v.SetDefault("rabbit_url", "amqp://guest:guest@localhost:5672/")
	v.SetDefault("db_url", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")
	v.SetDefault("jwt_issuer", "example")
	v.SetDefault("jwt_aud", "example")
	v.SetDefault("jwt_public", "")

	_ = v.ReadInConfig()

	return Config{
		RabbitURL:   v.GetString("rabbit_url"),
		DatabaseURL: v.GetString("db_url"),
		Workers:     int32(v.GetInt("workers")),
		JWTIssuer:   v.GetString("jwt_issuer"),
		JWTAud:      v.GetString("jwt_aud"),
		JWTPublic:   v.GetString("jwt_public"),
		HTTPPort:    v.GetString("http_port"),
	}, nil
}
