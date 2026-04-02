package api

import (
	"testing"
	"time"
)

func TestDefaultOutputFilename(t *testing.T) {
	got := defaultOutputFilename("4Q25 Data (5).xlsx", "4q25")
	want := "4Q25 Data (5)_updated.xlsx"

	if got != want {
		t.Fatalf("defaultOutputFilename() = %q, want %q", got, want)
	}
}

func TestNormalizeOutputFilenameAddsExtensionAndSanitizes(t *testing.T) {
	got := normalizeOutputFilename(`SET Review:/Apr*2026`, "fallback.xlsx")
	want := "SET ReviewApr2026.xlsx"

	if got != want {
		t.Fatalf("normalizeOutputFilename() = %q, want %q", got, want)
	}
}

func TestResolveManualSearchRange(t *testing.T) {
	now := time.Date(2026, time.April, 2, 9, 30, 0, 0, time.UTC)

	tests := []struct {
		name       string
		fileType   string
		preset     string
		wantPreset string
		wantFrom   string
		wantTo     string
		wantErr    bool
	}{
		{name: "today", fileType: "4q25", preset: "today", wantPreset: "today", wantFrom: "2026-04-02", wantTo: "2026-04-02"},
		{name: "5d", fileType: "4q25", preset: "5d", wantPreset: "5d", wantFrom: "2026-03-28", wantTo: "2026-04-02"},
		{name: "1m", fileType: "4q25", preset: "1m", wantPreset: "1m", wantFrom: "2026-03-02", wantTo: "2026-04-02"},
		{name: "default 3m", fileType: "4q25", preset: "", wantPreset: "3m", wantFrom: "2026-01-02", wantTo: "2026-04-02"},
		{name: "invx ignores range", fileType: "invx", preset: "5d", wantPreset: "", wantFrom: "", wantTo: ""},
		{name: "invalid preset", fileType: "4q25", preset: "bad", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotPreset, gotFrom, gotTo, err := resolveManualSearchRange(tc.fileType, tc.preset, now)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPreset != tc.wantPreset || gotFrom != tc.wantFrom || gotTo != tc.wantTo {
				t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotPreset, gotFrom, gotTo, tc.wantPreset, tc.wantFrom, tc.wantTo)
			}
		})
	}
}
