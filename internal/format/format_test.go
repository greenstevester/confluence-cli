package format

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestTableFormatRichPages(t *testing.T) {
	var buf bytes.Buffer
	f := &TableFormatter{}

	rows := []RichPageRow{
		{
			ID: "100", Title: "Meeting Notes", Space: "ENG",
			CreatedBy: "Jane Smith", CreatedDate: "2025-01-15 10:00",
			ModifiedBy: "Bob Jones", ModifiedDate: "2025-06-03 14:30",
		},
		{
			ID: "200", Title: "Design Doc", Space: "ENG",
			CreatedBy: "Alice", CreatedDate: "2025-03-01 09:00",
			ModifiedBy: "Alice", ModifiedDate: "2025-03-02 11:00",
		},
	}

	if err := f.FormatRichPages(&buf, rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()

	// Verify header
	if !strings.Contains(output, "ID") || !strings.Contains(output, "CREATED BY") || !strings.Contains(output, "MODIFIED BY") {
		t.Errorf("missing expected headers in:\n%s", output)
	}

	// Verify data rows
	if !strings.Contains(output, "Meeting Notes") {
		t.Errorf("missing 'Meeting Notes' in output:\n%s", output)
	}
	if !strings.Contains(output, "Jane Smith") {
		t.Errorf("missing 'Jane Smith' in output:\n%s", output)
	}
	if !strings.Contains(output, "Bob Jones") {
		t.Errorf("missing 'Bob Jones' in output:\n%s", output)
	}
}

func TestTableFormatRichPages_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := &TableFormatter{}

	if err := f.FormatRichPages(&buf, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	// Should still have the header row
	if !strings.Contains(output, "ID") {
		t.Errorf("expected header even with empty rows, got:\n%s", output)
	}
	// Should only be the header line
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 1 {
		t.Errorf("expected 1 line (header only), got %d", len(lines))
	}
}

func TestTableFormatRichPages_MissingFields(t *testing.T) {
	var buf bytes.Buffer
	f := &TableFormatter{}

	rows := []RichPageRow{
		{ID: "100", Title: "Orphan Page"},
	}

	if err := f.FormatRichPages(&buf, rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Orphan Page") {
		t.Errorf("missing page title in output:\n%s", output)
	}
}

func TestJSONFormatRichPages(t *testing.T) {
	var buf bytes.Buffer
	f := &JSONFormatter{}

	rows := []RichPageRow{
		{
			ID: "100", Title: "Meeting Notes", Space: "ENG",
			CreatedBy: "Jane Smith", CreatedDate: "2025-01-15 10:00",
			ModifiedBy: "Bob Jones", ModifiedDate: "2025-06-03 14:30",
		},
	}

	if err := f.FormatRichPages(&buf, rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Results []RichPageRow `json:"results"`
		Size    int           `json:"size"`
	}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v\nOutput: %s", err, buf.String())
	}
	if result.Size != 1 {
		t.Errorf("expected size 1, got %d", result.Size)
	}
	if result.Results[0].CreatedBy != "Jane Smith" {
		t.Errorf("expected 'Jane Smith', got %q", result.Results[0].CreatedBy)
	}
	if result.Results[0].ModifiedBy != "Bob Jones" {
		t.Errorf("expected 'Bob Jones', got %q", result.Results[0].ModifiedBy)
	}
}

func TestJSONFormatRichPages_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := &JSONFormatter{}

	if err := f.FormatRichPages(&buf, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Results []RichPageRow `json:"results"`
		Size    int           `json:"size"`
	}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result.Size != 0 {
		t.Errorf("expected size 0, got %d", result.Size)
	}
}

func TestTableFormatPage_WithHistory(t *testing.T) {
	var buf bytes.Buffer
	f := &TableFormatter{}

	detail := PageDetail{
		ID: "100", Title: "Meeting Notes", Space: "ENG",
		Status: "current", Version: 5,
		CreatedBy: "Jane Smith", CreatedDate: "2025-01-15 10:00",
		ModifiedBy: "Bob Jones", ModifiedDate: "2025-06-03 14:30",
		URL: "http://confluence/pages/100",
	}

	if err := f.FormatPage(&buf, detail); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"Created By:", "Jane Smith", "Modified By:", "Bob Jones", "Created:", "Modified:"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in output:\n%s", want, output)
		}
	}
}

func TestTableFormatPage_WithoutHistory(t *testing.T) {
	var buf bytes.Buffer
	f := &TableFormatter{}

	detail := PageDetail{
		ID: "100", Title: "Old Page", Space: "DS",
		Status: "current", Version: 1,
	}

	if err := f.FormatPage(&buf, detail); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	// Should not contain history labels when empty
	if strings.Contains(output, "Created By:") {
		t.Errorf("should not show 'Created By:' when empty, got:\n%s", output)
	}
	if strings.Contains(output, "Modified By:") {
		t.Errorf("should not show 'Modified By:' when empty, got:\n%s", output)
	}
}

func TestJSONFormatPage_WithHistory(t *testing.T) {
	var buf bytes.Buffer
	f := &JSONFormatter{}

	detail := PageDetail{
		ID: "100", Title: "Meeting Notes", Space: "ENG",
		Status: "current", Version: 5,
		CreatedBy: "Jane Smith", CreatedDate: "2025-01-15 10:00",
		ModifiedBy: "Bob Jones", ModifiedDate: "2025-06-03 14:30",
	}

	if err := f.FormatPage(&buf, detail); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result PageDetail
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result.CreatedBy != "Jane Smith" {
		t.Errorf("expected createdBy 'Jane Smith', got %q", result.CreatedBy)
	}
	if result.ModifiedDate != "2025-06-03 14:30" {
		t.Errorf("expected modifiedDate '2025-06-03 14:30', got %q", result.ModifiedDate)
	}
}
