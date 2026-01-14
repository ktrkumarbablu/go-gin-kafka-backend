package config

import (
	"flag"
	"os"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	KafkaBrokers  []string
	KafkaTopic    string
	UseKafka      bool
	ServerPort    string
	GRPCPort      string
	WorkerPoolMin int
	WorkerPoolMax int

	// Security
	MaxFailedLoginAttempts int
	LockoutDurationMinutes int
	PasswordMinLength      int
}

func LoadConfig() *Config {
	cfg := &Config{}

	// Defaults and Env Vars
	cfg.DBHost = getEnv("DB_HOST", "localhost")
	cfg.DBPort = getEnv("DB_PORT", "5434")
	cfg.DBUser = getEnv("DB_USER", "postgres")
	cfg.DBPassword = getEnv("DB_PASSWORD", "postgres")
	cfg.DBName = getEnv("DB_NAME", "job_queue_db")

	// Kafka defaults
	cfg.KafkaBrokers = []string{getEnv("KAFKA_BROKER", "localhost:9092")}
	cfg.KafkaTopic = getEnv("KAFKA_TOPIC", "job-queue")

	// Server defaults
	cfg.ServerPort = getEnv("SERVER_PORT", "8095")
	cfg.GRPCPort = getEnv("GRPC_PORT", "50051")

	// Worker Pool defaults
	cfg.WorkerPoolMin = 5
	cfg.WorkerPoolMax = 20

	// Security defaults
	cfg.MaxFailedLoginAttempts = 5
	cfg.LockoutDurationMinutes = 30
	cfg.PasswordMinLength = 8

	// Flags
	useKafka := flag.Bool("kafka", false, "Use Kafka for job queue")
	flag.Parse()
	cfg.UseKafka = *useKafka

	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
