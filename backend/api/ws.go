package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"thai-stock-research/backend/queue"
)

// WS /ws/jobs/:id — real-time progress via Server-Sent Events (SSE)
// Using SSE instead of raw WebSocket for simpler Cloud Run compatibility
func HandleJobStream(q *queue.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		ctx := c.Request.Context()

		setSSEHeaders(c)

		flusher, ok := c.Writer.(http.Flusher)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
			return
		}

		// Subscribe to Redis pub/sub for live updates
		updates, closeSub, err := q.Subscribe(ctx, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open job stream"})
			return
		}
		defer closeSub()

		// Send initial state
		job, _ := q.GetJob(ctx, id)
		if job != nil {
			sendSSE(c.Writer, flusher, job)
		}

		streamJobEvents(ctx, c.Writer, flusher, updates)
	}
}

func setSSEHeaders(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
}

func streamJobEvents(ctx context.Context, writer http.ResponseWriter, flusher http.Flusher, updates <-chan string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case payload, ok := <-updates:
			if !ok {
				return
			}
			if shouldClose := handleJobPayload(writer, flusher, payload); shouldClose {
				return
			}
		case <-ticker.C:
			writer.Write([]byte(": ping\n\n"))
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}

func handleJobPayload(writer http.ResponseWriter, flusher http.Flusher, payload string) bool {
	var job queue.Job
	if err := json.Unmarshal([]byte(payload), &job); err != nil {
		return false
	}

	sendSSE(writer, flusher, &job)
	return job.Status == "done" || job.Status == "error" || job.Status == "cancelled"
}

func sendSSE(w http.ResponseWriter, flusher http.Flusher, job *queue.Job) {
	data, err := json.Marshal(job)
	if err != nil {
		log.Printf("SSE marshal error: %v", err)
		return
	}
	w.Write([]byte("data: "))
	w.Write(data)
	w.Write([]byte("\n\n"))
	flusher.Flush()
}
