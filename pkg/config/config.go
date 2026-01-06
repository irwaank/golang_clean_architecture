package config

import (
	"os"
	"strconv"
)

type ApplicationConfiguration struct {
	Name string
	Port int
}

type ApplicationMailConfiguration struct {
	Host     string
	Port     int
	Username string
	Password string
	Sender   string
}

type config struct{}

type Configuration interface {
	ReadApplicationConfiguration() ApplicationConfiguration
	ReadApplicationDatabaseConfiguration() string
}

func NewConfiguration() Configuration {
	return &config{}
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return i
}

func (c *config) ReadApplicationConfiguration() ApplicationConfiguration {
	return ApplicationConfiguration{
		Name: getEnv("APPLICATION_NAME", "MyApp"),
		Port: getEnvInt("APPLICATION_PORT", 8080),
	}
}

func (c *config) ReadApplicationDatabaseConfiguration() string {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnvInt("DB_PORT", 5432)
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASS", "password")
	dbName := getEnv("DB_NAME", "mydb")
	
	return "postgres://" + dbUser + ":" + dbPass + "@" + dbHost + ":" + strconv.Itoa(dbPort) + "/" + dbName + "?sslmode=disable"
}