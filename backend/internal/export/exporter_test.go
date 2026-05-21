package export

import (
	"strings"
	"testing"

	"github.com/podpivasiki/musicbridge/internal/models"
)

var testTracks = []models.TrackDTO{
	{
		Title:      "Bohemian Rhapsody",
		Artist:     "Queen",
		Album:      "A Night at the Opera",
		DurationMs: 354000,
		ExternalID: "123",
		Provider:   "spotify",
	},
	{
		Title:      "Stairway to Heaven",
		Artist:     "Led Zeppelin",
		Album:      "Led Zeppelin IV",
		DurationMs: 482000,
		ExternalID: "456",
		Provider:   "spotify",
	},
}

func TestJSONExport(t *testing.T) {
	f := &JSONFormatter{}
	data, err := f.Format(testTracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	s := string(data)
	if !strings.Contains(s, "Bohemian Rhapsody") {
		t.Error("expected track title in JSON output")
	}
	if !strings.Contains(s, "Queen") {
		t.Error("expected artist in JSON output")
	}
}

func TestCSVExport(t *testing.T) {
	f := &CSVFormatter{}
	data, err := f.Format(testTracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		t.Errorf("expected 3 lines (header + 2 tracks), got %d", len(lines))
	}
	if !strings.Contains(lines[0], "Title") {
		t.Error("expected header with 'Title'")
	}
}

func TestTextExport(t *testing.T) {
	f := &TextFormatter{}
	data, err := f.Format(testTracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	s := string(data)
	if !strings.Contains(s, "1. Queen - Bohemian Rhapsody") {
		t.Error("expected formatted first track")
	}
	if !strings.Contains(s, "[A Night at the Opera]") {
		t.Error("expected album in brackets")
	}
}

func TestM3UExport(t *testing.T) {
	f := &M3UFormatter{}
	data, err := f.Format(testTracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	s := string(data)
	if !strings.HasPrefix(s, "#EXTM3U") {
		t.Error("expected M3U header")
	}
	if !strings.Contains(s, "#EXTINF:354,Queen - Bohemian Rhapsody") {
		t.Error("expected EXTINF line")
	}
}

func TestServiceExport_UnsupportedFormat(t *testing.T) {
	svc := NewService()
	_, _, _, err := svc.Export(testTracks, "xlsx")
	if err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestServiceExport_AllFormats(t *testing.T) {
	svc := NewService()

	formats := []struct {
		format      string
		contentType string
		ext         string
	}{
		{"json", "application/json", ".json"},
		{"csv", "text/csv", ".csv"},
		{"txt", "text/plain; charset=utf-8", ".txt"},
		{"m3u", "audio/x-mpegurl", ".m3u"},
	}

	for _, f := range formats {
		data, ct, ext, err := svc.Export(testTracks, f.format)
		if err != nil {
			t.Errorf("format %s: unexpected error: %v", f.format, err)
			continue
		}
		if len(data) == 0 {
			t.Errorf("format %s: empty data", f.format)
		}
		if ct != f.contentType {
			t.Errorf("format %s: content type = %s, want %s", f.format, ct, f.contentType)
		}
		if ext != f.ext {
			t.Errorf("format %s: extension = %s, want %s", f.format, ext, f.ext)
		}
	}
}
