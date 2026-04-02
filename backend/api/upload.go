package api

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"cloud.google.com/go/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"thai-stock-research/backend/queue"
	sb "thai-stock-research/backend/supabase"
)

// detectFileType from filename
func detectFileType(name string) string {
	upper := strings.ToUpper(name)
	if strings.Contains(upper, "4Q") || (strings.Contains(upper, "DATA") && !strings.Contains(upper, "INVX")) {
		return "4q25"
	}
	if strings.Contains(upper, "INVX") || strings.Contains(upper, "MONTHLY") || strings.Contains(upper, "REPORT") {
		return "invx"
	}
	return ""
}

// isStockTicker checks if a value looks like a SET ticker
func isStockTicker(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" || strings.Contains(v, " ") || strings.Contains(v, "&") {
		return false
	}
	if len(v) < 2 || len(v) > 6 {
		return false
	}
	for _, r := range v {
		if !unicode.IsUpper(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func isTickerDataRow(row []string) bool {
	if len(row) == 0 {
		return false
	}
	return strings.TrimSpace(row[0]) != ""
}

type UploadResponse struct {
	JobID           string   `json:"job_id"`
	FileType        string   `json:"file_type"`
	Filename        string   `json:"filename"`
	Tickers         []string `json:"tickers"`
	OutputFilename  string   `json:"output_filename"`
	DateRangePreset string   `json:"date_range_preset,omitempty"`
}

type uploadError struct {
	status  int
	message string
}

func (e *uploadError) Error() string {
	return e.message
}

func writeUploadError(c *gin.Context, err error) {
	var requestErr *uploadError
	if ok := errorAs(err, &requestErr); ok {
		c.JSON(requestErr.status, gin.H{"error": requestErr.message})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

func errorAs(err error, target **uploadError) bool {
	requestErr, ok := err.(*uploadError)
	if !ok {
		return false
	}

	*target = requestErr
	return true
}

func saveUploadedWorkbook(file multipart.File, filename string) (string, error) {
	tmpPath := filepath.Join(os.TempDir(), uuid.New().String()+".xlsx")
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return "", &uploadError{status: http.StatusInternalServerError, message: "failed to save file"}
	}

	if _, err := io.Copy(tmpFile, file); err != nil {
		tmpFile.Close()
		_ = os.Remove(tmpPath)
		return "", &uploadError{status: http.StatusInternalServerError, message: "failed to write file"}
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", &uploadError{status: http.StatusInternalServerError, message: "failed to finalize uploaded file"}
	}

	return tmpPath, nil
}

func uploadWorkbookToGCS(ctx context.Context, tmpPath, bucketName, gcsPath string) string {
	gcsClient, err := storage.NewClient(ctx)
	if err != nil {
		return ""
	}
	defer gcsClient.Close()

	bucket := gcsClient.Bucket(bucketName)
	blob := bucket.Object(gcsPath)
	w := blob.NewWriter(ctx)
	f, err := os.Open(tmpPath)
	if err != nil {
		_ = w.Close()
		return ""
	}
	defer f.Close()

	if _, err := io.Copy(w, f); err != nil {
		_ = w.Close()
		return ""
	}

	if err := w.Close(); err != nil {
		return ""
	}

	return gcsPath
}

func persistUploadedWorkbook(ctx context.Context, tmpPath, fileType, bucketName string) (string, error) {
	gcsPath := fmt.Sprintf("input/%s_latest.xlsx", fileType)
	if jobInputRef := uploadWorkbookToGCS(ctx, tmpPath, bucketName, gcsPath); jobInputRef != "" {
		return jobInputRef, nil
	}

	localRef := localArtifactReference("input", fmt.Sprintf("%s_latest.xlsx", fileType))
	if err := copyFile(tmpPath, resolveLocalArtifactPath(localRef)); err != nil {
		return "", &uploadError{status: http.StatusInternalServerError, message: "failed to persist uploaded file"}
	}

	return localRef, nil
}

func buildPendingManualJob(filename, fileType, jobInputRef string, total int) *queue.Job {
	dateRangePreset := ""
	if fileType == "4q25" {
		dateRangePreset = "3m"
	}

	return &queue.Job{
		ID:              uuid.New().String(),
		FileType:        fileType,
		Mode:            "manual",
		Filename:        filename,
		OutputFilename:  defaultOutputFilename(filename, fileType),
		DateRangePreset: dateRangePreset,
		GCSInput:        jobInputRef,
		Status:          "pending",
		Total:           total,
		CreatedAt:       time.Now().UTC(),
	}
}

// POST /api/upload
func HandleUpload(q *queue.Client, supabase *sb.Client) gin.HandlerFunc {
	bucketName := os.Getenv("GCS_BUCKET_NAME")

	return func(c *gin.Context) {
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			writeUploadError(c, &uploadError{status: http.StatusBadRequest, message: "file required"})
			return
		}
		defer file.Close()

		filename := header.Filename
		fileType := detectFileType(filename)
		if fileType == "" {
			writeUploadError(c, &uploadError{status: http.StatusBadRequest, message: "unknown file type — expected 4Q25 or INVX file"})
			return
		}

		tmpPath, err := saveUploadedWorkbook(file, filename)
		if err != nil {
			writeUploadError(c, err)
			return
		}
		defer os.Remove(tmpPath)

		ctx := context.Background()
		jobInputRef, err := persistUploadedWorkbook(ctx, tmpPath, fileType, bucketName)
		if err != nil {
			writeUploadError(c, err)
			return
		}

		tickers := extractTickersSimple(tmpPath, fileType)
		if len(tickers) == 0 {
			writeUploadError(c, &uploadError{status: http.StatusBadRequest, message: "no tickers found in workbook"})
			return
		}

		if err := supabase.ReplaceTickers(ctx, fileType, tickers, filename); err != nil {
			writeUploadError(c, &uploadError{status: http.StatusInternalServerError, message: "failed to save ticker configuration"})
			return
		}

		job := buildPendingManualJob(filename, fileType, jobInputRef, len(tickers))
		if err := q.SaveJob(ctx, job); err != nil {
			writeUploadError(c, &uploadError{status: http.StatusInternalServerError, message: "failed to save job"})
			return
		}

		c.JSON(http.StatusOK, UploadResponse{
			JobID:           job.ID,
			FileType:        fileType,
			Filename:        filename,
			Tickers:         tickers,
			OutputFilename:  job.OutputFilename,
			DateRangePreset: job.DateRangePreset,
		})
	}
}

// extractTickersSimple reads col B (ticker column) from Excel starting at row 6
// Uses excelize to parse Excel files
func extractTickersSimple(path, fileType string) []string {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return []string{}
	}
	defer f.Close()

	// Determine sheet name based on file type
	sheetName := "stock"
	if fileType == "invx" {
		sheetName = "Report"
	}

	// Read all rows from the sheet
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return []string{}
	}

	var tickers []string
	seen := make(map[string]struct{})
	// Start from row index 5 (row 6 in Excel, 1-based indexing)
	// Rows are 0-indexed in GetRows, so row 6 = index 5
	for i := 5; i < len(rows); i++ {
		if !isTickerDataRow(rows[i]) || len(rows[i]) <= 1 {
			continue
		}

		value := strings.TrimSpace(rows[i][1]) // col B = index 1 (0-indexed)
		if !isStockTicker(value) {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		tickers = append(tickers, value)
	}
	return tickers
}
