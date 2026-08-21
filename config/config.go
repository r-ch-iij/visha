package config

import (
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port            string
	DBPath          string
	JWTSecret       string
	AdminName       string
	AdminPassword   string
	MeiliHost       string
	MeiliMasterKey  string
	TimerStaleHours int
	TokenTTLHours   int
	StaticDir       string
}

func Load() *Config {
	var missing []string
	cfg := &Config{
		Port:            mustEnv("PORT", &missing),
		DBPath:          mustEnv("DB_PATH", &missing),
		JWTSecret:       mustEnv("JWT_SECRET", &missing),
		AdminName:       mustEnv("ADMIN_NAME", &missing),
		AdminPassword:   mustEnv("ADMIN_PASSWORD", &missing),
		MeiliHost:       mustEnv("MEILI_HOST", &missing),
		MeiliMasterKey:  os.Getenv("MEILI_MASTER_KEY"),
		TimerStaleHours: mustEnvInt("TIMER_STALE_HOURS", &missing),
		TokenTTLHours:   mustEnvInt("TOKEN_TTL_HOURS", &missing),
		StaticDir:       mustEnv("STATIC_DIR", &missing),
	}
	if len(missing) > 0 {
		log.Fatalf("[FATAL] 設定が足りません: %s\n"+
			".env に設定してください (未作成なら cp .env.example .env)。項目一覧: docs/reference/configuration.md",
			strings.Join(missing, ", "))
	}
	if cfg.MeiliMasterKey == "" {
		log.Println("[WARN] MEILI_MASTER_KEY is not set. Knowledge search will be unavailable until set.")
	}
	return cfg
}

func mustEnv(key string, missing *[]string) string {
	v := os.Getenv(key)
	if v == "" {
		*missing = append(*missing, key)
	}
	return v
}

func mustEnvInt(key string, missing *[]string) int {
	v := os.Getenv(key)
	if v == "" {
		*missing = append(*missing, key)
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*missing = append(*missing, key+" (数値ではない: "+strconv.Quote(v)+")")
		return 0
	}
	return n
}
