package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Client struct {
	baseURL    string
	serviceKey string
	http       *http.Client
}

type RequestError struct {
	StatusCode int
	Body       string
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("supabase error %d: %s", e.StatusCode, e.Body)
}

func IsStatus(err error, statusCode int) bool {
	var requestErr *RequestError
	return errors.As(err, &requestErr) && requestErr.StatusCode == statusCode
}

func New() *Client {
	return &Client{
		baseURL:    os.Getenv("SUPABASE_URL"),
		serviceKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		http:       &http.Client{},
	}
}

func (c *Client) doRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.serviceKey)
	req.Header.Set("Authorization", "Bearer "+c.serviceKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, &RequestError{StatusCode: resp.StatusCode, Body: string(data)}
	}
	return data, nil
}

// ─── email_recipients ─────────────────────────────────────────────────────────

type EmailRecipient struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
	CreatedAt string `json:"created_at"`
}

func normalizeRecipientEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeRecipientName(name string) string {
	return strings.TrimSpace(name)
}

func (c *Client) ListRecipients(ctx context.Context) ([]EmailRecipient, error) {
	data, err := c.doRequest(ctx, "GET", "/rest/v1/email_recipients?order=created_at.asc", nil)
	if err != nil {
		return nil, err
	}
	var result []EmailRecipient
	return result, json.Unmarshal(data, &result)
}

func (c *Client) ListActiveRecipients(ctx context.Context) ([]EmailRecipient, error) {
	data, err := c.doRequest(ctx, "GET", "/rest/v1/email_recipients?active=eq.true&order=created_at.asc", nil)
	if err != nil {
		return nil, err
	}
	var result []EmailRecipient
	return result, json.Unmarshal(data, &result)
}

func (c *Client) AddRecipient(ctx context.Context, email, name string) (*EmailRecipient, error) {
	body := map[string]any{
		"email":  normalizeRecipientEmail(email),
		"active": true,
	}
	if normalizedName := normalizeRecipientName(name); normalizedName != "" {
		body["name"] = normalizedName
	}
	data, err := c.doRequest(ctx, "POST", "/rest/v1/email_recipients", body)
	if err != nil {
		return nil, err
	}
	var result []EmailRecipient
	if err := json.Unmarshal(data, &result); err != nil || len(result) == 0 {
		return nil, fmt.Errorf("unexpected response")
	}
	return &result[0], nil
}

func (c *Client) GetRecipientByEmail(ctx context.Context, email string) (*EmailRecipient, error) {
	path := fmt.Sprintf(
		"/rest/v1/email_recipients?email=eq.%s&limit=1",
		url.QueryEscape(normalizeRecipientEmail(email)),
	)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result []EmailRecipient
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil
	}

	return &result[0], nil
}

func (c *Client) DeleteRecipient(ctx context.Context, id string) error {
	_, err := c.doRequest(ctx, "DELETE", "/rest/v1/email_recipients?id=eq."+id, nil)
	return err
}

// ─── email_log ───────────────────────────────────────────────────────────────

type EmailLogEntry struct {
	JobID     string `json:"job_id"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Status    string `json:"status"`
	ErrorMsg  string `json:"error_msg,omitempty"`
}

func (c *Client) EmailAlreadySent(ctx context.Context, jobID, recipient string) (bool, error) {
	path := fmt.Sprintf(
		"/rest/v1/email_log?select=id&job_id=eq.%s&recipient=eq.%s&status=eq.sent&limit=1",
		url.QueryEscape(strings.TrimSpace(jobID)),
		url.QueryEscape(normalizeRecipientEmail(recipient)),
	)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return false, err
	}

	var result []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return false, err
	}

	return len(result) > 0, nil
}

func (c *Client) AddEmailLog(ctx context.Context, entry EmailLogEntry) error {
	body := map[string]any{
		"job_id":    strings.TrimSpace(entry.JobID),
		"recipient": normalizeRecipientEmail(entry.Recipient),
		"subject":   strings.TrimSpace(entry.Subject),
		"status":    strings.TrimSpace(entry.Status),
	}
	if trimmedError := strings.TrimSpace(entry.ErrorMsg); trimmedError != "" {
		body["error_msg"] = trimmedError
	}

	_, err := c.doRequest(ctx, "POST", "/rest/v1/email_log", body)
	return err
}

// ─── ticker_config ────────────────────────────────────────────────────────────

type TickerConfig struct {
	ID         string `json:"id"`
	FileType   string `json:"file_type"`
	Ticker     string `json:"ticker"`
	SourceFile string `json:"source_file"`
	AddedAt    string `json:"added_at"`
}

func (c *Client) GetTickersByFileType(ctx context.Context, fileType string) ([]string, error) {
	path := fmt.Sprintf("/rest/v1/ticker_config?file_type=eq.%s&select=ticker", fileType)
	data, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Ticker string `json:"ticker"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	tickers := make([]string, len(rows))
	for i, r := range rows {
		tickers[i] = r.Ticker
	}
	return tickers, nil
}

func normalizeTickers(tickers []string) []string {
	seen := make(map[string]struct{}, len(tickers))
	normalized := make([]string, 0, len(tickers))

	for _, ticker := range tickers {
		value := strings.ToUpper(strings.TrimSpace(ticker))
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	return normalized
}

func (c *Client) ReplaceTickers(ctx context.Context, fileType string, tickers []string, sourceFile string) error {
	normalized := normalizeTickers(tickers)
	if len(normalized) == 0 {
		return fmt.Errorf("no tickers to save for %s", fileType)
	}

	// Delete existing
	_, err := c.doRequest(ctx, "DELETE",
		fmt.Sprintf("/rest/v1/ticker_config?file_type=eq.%s", fileType), nil)
	if err != nil {
		return err
	}

	// Insert new in batches to avoid oversized payloads.
	const batchSize = 200
	for start := 0; start < len(normalized); start += batchSize {
		end := start + batchSize
		if end > len(normalized) {
			end = len(normalized)
		}

		rows := make([]map[string]any, 0, end-start)
		for _, ticker := range normalized[start:end] {
			rows = append(rows, map[string]any{
				"file_type":   fileType,
				"ticker":      ticker,
				"source_file": sourceFile,
			})
		}

		if _, err = c.doRequest(ctx, "POST", "/rest/v1/ticker_config", rows); err != nil {
			return err
		}
	}

	return nil
}
