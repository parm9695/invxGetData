package api

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
)

func writeWorkbook(t *testing.T, sheetName string, cells map[string]any) string {
	t.Helper()

	f := excelize.NewFile()
	f.SetSheetName("Sheet1", sheetName)

	for cell, value := range cells {
		if err := f.SetCellValue(sheetName, cell, value); err != nil {
			t.Fatalf("set %s: %v", cell, err)
		}
	}

	path := filepath.Join(t.TempDir(), sheetName+".xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("save workbook: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close workbook: %v", err)
	}

	return path
}

func TestExtractTickersSimpleFiltersFooterRowsAndDuplicates(t *testing.T) {
	path := writeWorkbook(t, "stock", map[string]any{
		"B6":  "AGRO & FOOD INDUSTRY",
		"B7":  "Agribusiness",
		"A8":  1,
		"B8":  "GFPT",
		"A9":  1,
		"B9":  "LEE",
		"A10": 1,
		"B10": "GFPT",
		"B11": "SET",
		"B12": "SP",
		"A13": 1,
		"B13": "PTTGC",
	})

	got := extractTickersSimple(path, "4q25")
	want := []string{"GFPT", "LEE", "PTTGC"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected tickers: got %v want %v", got, want)
	}
}

func TestExtractTickersSimpleUsesReportSheetForInvx(t *testing.T) {
	path := writeWorkbook(t, "Report", map[string]any{
		"A6":  1,
		"B6":  "BBL",
		"A7":  2,
		"B7":  "KBANK",
		"B8":  "SET",
		"A9":  3,
		"B9":  "KBANK",
		"A10": 4,
		"B10": "SCB",
	})

	got := extractTickersSimple(path, "invx")
	want := []string{"BBL", "KBANK", "SCB"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected tickers: got %v want %v", got, want)
	}
}
