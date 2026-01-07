package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	VideoPath        string
	HLSPath          string
	EncryptedHlsPath string
	EncryptionKey    string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	return &Config{
		Port:             os.Getenv("PORT"),
		VideoPath:        os.Getenv("VIDEO_PATH"),
		HLSPath:          os.Getenv("HLS_PATH"),
		EncryptedHlsPath: os.Getenv("ENCRYPTED_HLS_PATH"),
		EncryptionKey:    os.Getenv("ENCRYPTION_KEY"),
	}
}
