package configs

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Не удалось загрузить .env файл")
	}
	return &Config{
		Db: DatabaseConfig{
			Url: getEnvString("DATABASE_URL", ""),
			Dsn: getEnvString("DSN", ""),
		},
		// Auth: AuthConfig{
		// 	Secret: os.Getenv("SECRET"),
		// },
		Log: LogConfig{Level: getEnvInt("LOG_LEVEL", 0),
			Format: getEnvString("LOG_FORMAT", "json"),
		},
	}
}

type Config struct {
	Db DatabaseConfig
	// Auth AuthConfig
	Log LogConfig
}

// type AuthConfig struct {
// 	Secret string
// }

type DatabaseConfig struct {
	Url string
	Dsn string
}

// func NewDataBaseConfig() *DatabaseConfig {
// 	return &DatabaseConfig{
// 		Url: getEnvString("DATABASE_URL", ""),
// 	}
// }

type LogConfig struct {
	Level  int
	Format string
}

// func NewLogConfig() *LogConfig {
// 	return &LogConfig{
// 		Level:  getEnvInt("LOG_LEVEL", 0),
// 		Format: getEnvString("LOG_FORMAT", "json"),
// 	}
// }

func getEnvString(key string, def string) string {
	url := os.Getenv(key)
	if url == "" {
		return def
	}
	return url
}

func getEnvInt(key string, def int) int {
	urlInt, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return def
	}

	return urlInt
}

func getEnvBool(key string, def bool) bool {
	urlBool, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return def
	}
	return urlBool
}
