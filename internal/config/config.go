package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	EthRPCURL     string
	BtcRPCURL     string
	DBURL         string
	StartEthBlock uint64
	StartBtcBlock uint64
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	return &Config{
		EthRPCURL:     getEnv("ETH_RPC_URL", ""),
		BtcRPCURL:     getEnv("BTC_RPC_URL", ""),
		DBURL:         getEnv("DB_URL", ""),
		StartEthBlock: getEnvAsUint64("START_ETH_BLOCK", 0),
		StartBtcBlock: getEnvAsUint64("START_BTC_BLOCK", 0),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsUint64(key string, defaultValue uint64) uint64 {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseUint(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}
	return value
}
