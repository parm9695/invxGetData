package config

import "os"

type Config struct {
	AppPort              string
	AppEnv               string
	SupabaseURL          string
	SupabaseServiceKey   string
	SupabaseJWTSecret    string
	RedisURL             string
	RedisJobTTLHours     string
	GCSBucketName        string
	GCPProjectID         string
	CronSecret           string
}

func Load() *Config {
	return &Config{
		AppPort:            getEnv("APP_PORT", "8080"),
		AppEnv:             getEnv("APP_ENV", "development"),
		SupabaseURL:        os.Getenv("SUPABASE_URL"),
		SupabaseServiceKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		SupabaseJWTSecret:  os.Getenv("SUPABASE_JWT_SECRET"),
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379/0"),
		RedisJobTTLHours:   getEnv("REDIS_JOB_TTL_HOURS", "24"),
		GCSBucketName:      os.Getenv("GCS_BUCKET_NAME"),
		GCPProjectID:       os.Getenv("GCP_PROJECT_ID"),
		CronSecret:         os.Getenv("CRON_SECRET"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
