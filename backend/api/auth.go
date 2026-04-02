package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type supabaseUser struct {
	ID string `json:"id"`
}

// SupabaseJWTMiddleware validates Supabase access tokens.
// It first tries the legacy JWT secret for HS* tokens, then falls back to
// Supabase Auth's /user endpoint so newer signing modes continue to work.
// Supports Authorization header and ?token= query param (for EventSource streams).
func SupabaseJWTMiddleware(supabaseURL, serviceKey, jwtSecret string) gin.HandlerFunc {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	supabaseURL = strings.TrimRight(supabaseURL, "/")

	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c)

		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		userID, err := validateSupabaseToken(c.Request.Context(), httpClient, supabaseURL, serviceKey, jwtSecret, tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}
	return c.Query("token")
}

func validateSupabaseToken(ctx context.Context, httpClient *http.Client, supabaseURL, serviceKey, jwtSecret, tokenStr string) (string, error) {
	if jwtSecret != "" {
		if userID, err := validateLegacyJWT(tokenStr, jwtSecret); err == nil {
			return userID, nil
		}
	}

	return validateWithSupabaseAuth(ctx, httpClient, supabaseURL, serviceKey, tokenStr)
}

func validateLegacyJWT(tokenStr, jwtSecret string) (string, error) {
	parser := jwt.NewParser(jwt.WithValidMethods([]string{
		jwt.SigningMethodHS256.Alg(),
		jwt.SigningMethodHS384.Alg(),
		jwt.SigningMethodHS512.Alg(),
	}))

	token, err := parser.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return "", fmt.Errorf("legacy jwt validation failed: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid jwt claims")
	}

	userID, _ := claims["sub"].(string)
	if userID == "" {
		return "", fmt.Errorf("missing jwt subject")
	}

	return userID, nil
}

func validateWithSupabaseAuth(ctx context.Context, httpClient *http.Client, supabaseURL, serviceKey, tokenStr string) (string, error) {
	if supabaseURL == "" || serviceKey == "" {
		return "", fmt.Errorf("supabase auth validation unavailable")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, supabaseURL+"/auth/v1/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+tokenStr)
	req.Header.Set("apikey", serviceKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("supabase auth rejected token: %d %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}

	var user supabaseUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return "", err
	}
	if user.ID == "" {
		return "", fmt.Errorf("supabase auth response missing user id")
	}

	return user.ID, nil
}

// CronSecretMiddleware validates pg_cron requests using a shared secret
func CronSecretMiddleware() gin.HandlerFunc {
	cronSecret := os.Getenv("CRON_SECRET")

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		expected := "Bearer " + cronSecret

		if cronSecret == "" || authHeader != expected {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid cron secret"})
			return
		}
		c.Next()
	}
}
