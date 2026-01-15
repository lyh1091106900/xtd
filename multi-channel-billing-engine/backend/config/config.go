package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
}

type Config struct {
	DBGlobal DatabaseConfig `json:"db_global"`
}

// SetupDatabase initializes the database connection based on APP_ENV
func SetupDatabase() *gorm.DB {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
		log.Println("APP_ENV not set, defaulting to 'development'")
	}

	log.Printf("Initializing database for environment: %s", env)

	// Get the directory of the current file to locate the config files absolutely or relatively
	_, b, _, _ := runtime.Caller(0)
	baseDir := filepath.Dir(b)
	configPath := filepath.Join(baseDir, env, "config.json")

	log.Printf("Loading config from: %s", configPath)

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("Could not read config file: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(configFile, &cfg); err != nil {
		log.Fatalf("Could not parse config file: %v", err)
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		cfg.DBGlobal.Host,
		cfg.DBGlobal.User,
		cfg.DBGlobal.Password,
		cfg.DBGlobal.DBName,
		cfg.DBGlobal.Port,
	)

	log.Printf("Connecting to database: host=%s port=%d user=%s dbname=%s",
		cfg.DBGlobal.Host, cfg.DBGlobal.Port, cfg.DBGlobal.User, cfg.DBGlobal.DBName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}

	log.Println("Successfully connected to the database")

	return db
}
