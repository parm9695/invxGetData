package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/gin-gonic/gin"

	"thai-stock-research/backend/queue"
	sb "thai-stock-research/backend/supabase"
)

type sendJobEmailRequest struct {
	RecipientIDs []string `json:"recipient_ids"`
}

type sendJobEmailResponse struct {
	Selected int    `json:"selected"`
	Sent     int    `json:"sent"`
	Skipped  int    `json:"skipped"`
	Failed   int    `json:"failed"`
	Filename string `json:"filename"`
}

type resendAttachment struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

type resendEmailRequest struct {
	From        string             `json:"from"`
	To          []string           `json:"to"`
	Subject     string             `json:"subject"`
	HTML        string             `json:"html"`
	Attachments []resendAttachment `json:"attachments,omitempty"`
}

func HandleSendJobEmail(q *queue.Client, supabase *sb.Client) gin.HandlerFunc {
	bucketName := os.Getenv("GCS_BUCKET_NAME")
	resendAPIKey := strings.TrimSpace(os.Getenv("RESEND_API_KEY"))
	emailFrom := strings.TrimSpace(os.Getenv("EMAIL_FROM"))
	httpClient := &http.Client{Timeout: 30 * time.Second}

	return func(c *gin.Context) {
		if resendAPIKey == "" || emailFrom == "" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "email delivery is not configured"})
			return
		}

		var body sendJobEmailRequest
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		recipientIDs := uniqueTrimmedStrings(body.RecipientIDs)
		if len(recipientIDs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "select at least one recipient"})
			return
		}

		job, err := q.GetJob(c.Request.Context(), c.Param("id"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": jobNotFoundMessage})
			return
		}
		if job.Status != "done" {
			c.JSON(http.StatusConflict, gin.H{"error": "job is not ready for export email"})
			return
		}
		if job.GCSOutput == "" {
			c.JSON(http.StatusConflict, gin.H{"error": "job output is not available"})
			return
		}

		recipients, err := resolveSelectedRecipients(c.Request.Context(), supabase, recipientIDs)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if len(recipients) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "selected recipients are not active"})
			return
		}

		artifactBytes, err := readJobArtifact(c.Request.Context(), bucketName, job.GCSOutput)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read exported workbook"})
			return
		}

		filename := downloadFilename(job)
		subject := fmt.Sprintf("Thai Stock Research Report — %s", strings.ToUpper(job.FileType))
		htmlBody := "<p>Attached is the exported Thai stock research workbook.</p>"
		response := sendJobEmailResponse{
			Selected: len(recipients),
			Filename: filename,
		}

		for _, recipient := range recipients {
			if err := sendResendEmail(httpClient, resendAPIKey, emailFrom, recipient.Email, subject, htmlBody, filename, artifactBytes); err != nil {
				response.Failed++
				_ = supabase.AddEmailLog(c.Request.Context(), sb.EmailLogEntry{
					JobID:     job.ID,
					Recipient: recipient.Email,
					Subject:   subject,
					Status:    "failed",
					ErrorMsg:  err.Error(),
				})
				continue
			}

			response.Sent++
			_ = supabase.AddEmailLog(c.Request.Context(), sb.EmailLogEntry{
				JobID:     job.ID,
				Recipient: recipient.Email,
				Subject:   subject,
				Status:    "sent",
			})
		}

		c.JSON(http.StatusOK, response)
	}
}

func resolveSelectedRecipients(ctx context.Context, supabase *sb.Client, ids []string) ([]sb.EmailRecipient, error) {
	recipients, err := supabase.ListActiveRecipients(ctx)
	if err != nil {
		return nil, err
	}

	lookup := make(map[string]sb.EmailRecipient, len(recipients))
	for _, recipient := range recipients {
		lookup[recipient.ID] = recipient
	}

	selected := make([]sb.EmailRecipient, 0, len(ids))
	for _, id := range ids {
		if recipient, ok := lookup[id]; ok {
			selected = append(selected, recipient)
		}
	}

	return selected, nil
}

func uniqueTrimmedStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func readJobArtifact(ctx context.Context, bucketName, artifactRef string) ([]byte, error) {
	if isLocalArtifact(artifactRef) {
		return os.ReadFile(resolveLocalArtifactPath(artifactRef))
	}

	gcsClient, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	defer gcsClient.Close()

	reader, err := gcsClient.Bucket(bucketName).Object(artifactRef).NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

func sendResendEmail(httpClient *http.Client, apiKey, from, to, subject, htmlBody, filename string, fileBytes []byte) error {
	body := resendEmailRequest{
		From:    from,
		To:      []string{to},
		Subject: subject,
		HTML:    htmlBody,
		Attachments: []resendAttachment{
			{
				Filename: filename,
				Content:  base64.StdEncoding.EncodeToString(fileBytes),
			},
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend error %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}

	return nil
}
