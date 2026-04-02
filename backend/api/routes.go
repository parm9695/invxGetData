package api

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"thai-stock-research/backend/queue"
	sb "thai-stock-research/backend/supabase"
)

func SetupRouter(q *queue.Client, supabase *sb.Client, supabaseURL, serviceKey, jwtSecret string) *gin.Engine {
	r := gin.Default()
	authMiddleware := SupabaseJWTMiddleware(supabaseURL, serviceKey, jwtSecret)

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return strings.HasPrefix(origin, "http://localhost:") ||
				strings.HasPrefix(origin, "http://127.0.0.1:") ||
				strings.HasSuffix(origin, ".run.app")
		},
		AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Health check (no auth)
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// pg_cron endpoint (uses CRON_SECRET, not JWT)
	r.POST("/api/jobs/auto-run", CronSecretMiddleware(), HandleAutoRun(q, supabase))

	// Authenticated routes
	auth := r.Group("/api", authMiddleware)
	{
		auth.POST("/upload", HandleUpload(q, supabase))
		auth.GET("/jobs", HandleListJobs(q))
		auth.GET("/jobs/:id", HandleGetJob(q))
		auth.POST("/jobs/:id/run", HandleRunJob(q, supabase))
		auth.GET("/jobs/:id/download", HandleJobDownload(q))
		auth.POST("/jobs/:id/email", HandleSendJobEmail(q, supabase))
		auth.DELETE("/jobs/:id", HandleDeleteJob(q))

		auth.GET("/recipients", HandleListRecipients(supabase))
		auth.POST("/recipients", HandleAddRecipient(supabase))
		auth.DELETE("/recipients/:id", HandleDeleteRecipient(supabase))
	}

	// SSE stream (authenticated)
	r.GET("/ws/jobs/:id", authMiddleware, HandleJobStream(q))

	return r
}
