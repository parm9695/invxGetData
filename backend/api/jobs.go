package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"cloud.google.com/go/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"thai-stock-research/backend/queue"
	sb "thai-stock-research/backend/supabase"
)

const (
	jobNotFoundMessage = "job not found"
	jobDateLayout      = "2006-01-02"
)

type runJobRequest struct {
	OutputFilename  string `json:"output_filename"`
	DateRangePreset string `json:"date_range_preset"`
}

func decodeRunJobRequest(c *gin.Context) (runJobRequest, error) {
	var body runJobRequest
	if c.Request.ContentLength == 0 {
		return body, nil
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return body, err
	}
	return body, nil
}

func applyManualRunOptions(job *queue.Job, body runJobRequest, now time.Time) error {
	job.OutputFilename = normalizeOutputFilename(body.OutputFilename, defaultOutputFilename(job.Filename, job.FileType))
	dateRangePreset, searchFrom, searchTo, err := resolveManualSearchRange(job.FileType, body.DateRangePreset, now)
	if err != nil {
		return err
	}

	job.DateRangePreset = dateRangePreset
	job.SearchFrom = searchFrom
	job.SearchTo = searchTo
	return nil
}

func isCancellableJobStatus(status string) bool {
	switch status {
	case "pending", "queued", "running":
		return true
	default:
		return false
	}
}

// GET /api/jobs
func HandleListJobs(q *queue.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		jobs, err := q.ListJobs(c.Request.Context(), 50)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, jobs)
	}
}

// GET /api/jobs/:id
func HandleGetJob(q *queue.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		job, err := q.GetJob(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": jobNotFoundMessage})
			return
		}
		c.JSON(http.StatusOK, job)
	}
}

// POST /api/jobs/:id/run — Mode 2 trigger (manual upload)
func HandleRunJob(q *queue.Client, supabase *sb.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		job, err := q.GetJob(c.Request.Context(), id)
		if err != nil || job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": jobNotFoundMessage})
			return
		}

		if job.Status != "pending" {
			c.JSON(http.StatusConflict, gin.H{"error": "job already started"})
			return
		}

		body, err := decodeRunJobRequest(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := applyManualRunOptions(job, body, time.Now()); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		job.Status = "queued"

		if err := q.SaveJob(c.Request.Context(), job); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update job"})
			return
		}

		// Enqueue Celery task
		if err := q.EnqueueCeleryTask(
			c.Request.Context(),
			job.ID,
			job.FileType,
			job.Mode,
			job.GCSInput,
		); err != nil {
			job.Status = "pending"
			_ = q.SaveJob(c.Request.Context(), job)
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"job_id": id, "status": "queued"})
	}
}

// POST /api/jobs/auto-run — Mode 1 trigger (pg_cron)
func HandleAutoRun(q *queue.Client, supabase *sb.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		for _, fileType := range []string{"4q25", "invx"} {
			tickers, err := supabase.GetTickersByFileType(ctx, fileType)
			if err != nil || len(tickers) == 0 {
				continue
			}

			jobID := uuid.New().String()
			now := time.Now().UTC()
			job := &queue.Job{
				ID:              jobID,
				FileType:        fileType,
				Mode:            "auto",
				OutputFilename:  defaultOutputFilename(fileType, fileType),
				GCSInput:        fmt.Sprintf("input/%s_latest.xlsx", fileType),
				Status:          "queued",
				Total:           len(tickers),
				DateRangePreset: map[string]string{"4q25": "1m"}[fileType],
				SearchFrom:      now.AddDate(0, -1, 0).Format(jobDateLayout),
				SearchTo:        now.Format(jobDateLayout),
				CreatedAt:       now,
			}

			if err := q.SaveJob(ctx, job); err != nil {
				continue
			}

			q.EnqueueCeleryTask(ctx, jobID, fileType, "auto", job.GCSInput)
		}

		c.JSON(http.StatusOK, gin.H{"status": "triggered"})
	}
}

// DELETE /api/jobs/:id
func HandleDeleteJob(q *queue.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		job, err := q.GetJob(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": jobNotFoundMessage})
			return
		}
		if job.Status == "cancelled" {
			c.JSON(http.StatusOK, gin.H{"status": "cancelled"})
			return
		}
		if !isCancellableJobStatus(job.Status) {
			c.JSON(http.StatusConflict, gin.H{"error": "job can no longer be cancelled"})
			return
		}

		job.Status = "cancelled"
		if err := q.SaveJob(c.Request.Context(), job); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "cancelled"})
	}
}

// GET /api/recipients
func HandleListRecipients(supabase *sb.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := supabase.ListRecipients(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, list)
	}
}

// POST /api/recipients
func HandleAddRecipient(supabase *sb.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email string `json:"email" binding:"required,email"`
			Name  string `json:"name"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		r, err := supabase.AddRecipient(c.Request.Context(), body.Email, body.Name)
		if err != nil {
			if sb.IsStatus(err, http.StatusConflict) {
				existing, lookupErr := supabase.GetRecipientByEmail(c.Request.Context(), body.Email)
				if lookupErr == nil && existing != nil {
					c.JSON(http.StatusConflict, gin.H{
						"error":     "recipient already exists",
						"recipient": existing,
					})
					return
				}

				c.JSON(http.StatusConflict, gin.H{"error": "recipient already exists"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, r)
	}
}

// DELETE /api/recipients/:id
func HandleDeleteRecipient(supabase *sb.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := supabase.DeleteRecipient(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "deleted"})
	}
}

// GET /api/jobs/:id/download — Download updated Excel file from GCS
func HandleJobDownload(q *queue.Client) gin.HandlerFunc {
	bucketName := os.Getenv("GCS_BUCKET_NAME")

	return func(c *gin.Context) {
		id := c.Param("id")
		ctx := c.Request.Context()

		// Get job from Redis to find GCS output path
		job, err := q.GetJob(ctx, id)
		if err != nil || job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": jobNotFoundMessage})
			return
		}

		// Check job is completed
		if job.Status != "done" {
			c.JSON(http.StatusConflict, gin.H{"error": "job not completed"})
			return
		}

		// Check gcs_output is set
		if job.GCSOutput == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "output file not available"})
			return
		}

		if isLocalArtifact(job.GCSOutput) {
			localPath := resolveLocalArtifactPath(job.GCSOutput)
			filename := downloadFilename(job)
			c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
			c.File(localPath)
			return
		}

		// Download from GCS
		gcsClient, err := storage.NewClient(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to connect to GCS"})
			return
		}
		defer gcsClient.Close()

		bucket := gcsClient.Bucket(bucketName)
		reader, err := bucket.Object(job.GCSOutput).NewReader(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file from GCS"})
			return
		}
		defer reader.Close()

		// Set response headers for file download
		filename := downloadFilename(job)
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

		// Stream file to response
		if _, err := io.Copy(c.Writer, reader); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to download file"})
			return
		}
	}
}
