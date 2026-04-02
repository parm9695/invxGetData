package api

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"thai-stock-research/backend/queue"
)

func defaultOutputFilename(sourceFilename, fileType string) string {
	base := strings.TrimSpace(sourceFilename)
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	if base == "" {
		base = strings.TrimSpace(fileType)
	}
	if base == "" {
		base = "research_export"
	}

	return normalizeOutputFilename(base+"_updated.xlsx", fmt.Sprintf("%s_updated.xlsx", fileType))
}

func normalizeOutputFilename(raw, fallback string) string {
	base := sanitizeOutputFilename(raw)
	if base == "" {
		base = sanitizeOutputFilename(fallback)
	}
	if base == "" {
		base = "research_export"
	}

	return base + ".xlsx"
}

func sanitizeOutputFilename(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}

	if ext := filepath.Ext(trimmed); strings.EqualFold(ext, ".xlsx") {
		trimmed = strings.TrimSuffix(trimmed, ext)
	}

	sanitized := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return r
		case strings.ContainsRune(" -_().[]", r):
			return r
		case unicode.IsSpace(r):
			return ' '
		default:
			return -1
		}
	}, trimmed)

	sanitized = strings.Join(strings.Fields(sanitized), " ")
	sanitized = strings.Trim(sanitized, " .-_()[]")
	return sanitized
}

func resolveManualSearchRange(fileType, preset string, now time.Time) (string, string, string, error) {
	if fileType != "4q25" {
		return "", "", "", nil
	}

	normalizedPreset := strings.ToLower(strings.TrimSpace(preset))
	if normalizedPreset == "" {
		normalizedPreset = "3m"
	}

	searchTo := now.Format(jobDateLayout)
	var searchFrom string

	switch normalizedPreset {
	case "today":
		searchFrom = now.Format(jobDateLayout)
	case "5d":
		searchFrom = now.AddDate(0, 0, -5).Format(jobDateLayout)
	case "1m":
		searchFrom = now.AddDate(0, -1, 0).Format(jobDateLayout)
	case "3m":
		searchFrom = now.AddDate(0, -3, 0).Format(jobDateLayout)
	default:
		return "", "", "", fmt.Errorf("invalid date range preset")
	}

	return normalizedPreset, searchFrom, searchTo, nil
}

func downloadFilename(job *queue.Job) string {
	if job == nil {
		return "research_export.xlsx"
	}

	fallback := defaultOutputFilename(job.Filename, job.FileType)
	return normalizeOutputFilename(job.OutputFilename, fallback)
}
