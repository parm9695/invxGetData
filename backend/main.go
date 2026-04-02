package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"thai-stock-research/backend/api"
	"thai-stock-research/backend/config"
	"thai-stock-research/backend/queue"
	sb "thai-stock-research/backend/supabase"
)

func main() {
	// Load .env file (ignore error if not found)
	if _, err := os.Stat(".env"); err == nil {
		godotenv.Load(".env")
	}
	if _, err := os.Stat("../.env"); err == nil {
		godotenv.Load("../.env")
	}
	cfg := config.Load()

	// Validate required config
	if cfg.SupabaseURL == "" {
		log.Fatalf("SUPABASE_URL environment variable must be set")
	}
	if cfg.SupabaseServiceKey == "" {
		log.Fatalf("SUPABASE_SERVICE_ROLE_KEY environment variable must be set")
	}

	q := queue.New()
	supabase := sb.New()

	router := api.SetupRouter(q, supabase, cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseJWTSecret)

	addr := ":" + cfg.AppPort
	log.Printf("Starting server on %s (env=%s)", addr, cfg.AppEnv)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
