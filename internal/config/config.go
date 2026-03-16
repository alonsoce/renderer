package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                 int
	MaxConcurrency       int
	RequestTimeoutMS     int
	MaxWidth             int
	MaxHeight            int
	BlockPrivateNetworks bool
	ChromeBin            string
	SettleDelayMS        int
}

func Load() Config {
	return Config{
		Port:                 getenvInt("PORT", 8080),
		MaxConcurrency:       getenvInt("MAX_CONCURRENCY", 4),
		RequestTimeoutMS:     getenvInt("REQUEST_TIMEOUT_MS", 10000),
		MaxWidth:             getenvInt("MAX_WIDTH", 2560),
		MaxHeight:            getenvInt("MAX_HEIGHT", 2560),
		BlockPrivateNetworks: getenvBool("BLOCK_PRIVATE_NETWORKS", true),
		ChromeBin:            os.Getenv("CHROME_BIN"),
		SettleDelayMS:        getenvInt("SETTLE_DELAY_MS", 250),
	}
}

func (c Config) Address() string {
	return ":" + strconv.Itoa(c.Port)
}

func getenvInt(name string, fallback int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func getenvBool(name string, fallback bool) bool {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return v
}
