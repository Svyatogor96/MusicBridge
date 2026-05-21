package matching

import "testing"

func TestNormalizeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello world"},
		{"Song (feat. Artist)", "song"},
		{"Song [Remix]", "song"},
		{"Song (Remastered 2023)", "song"},
		{"  Extra   Spaces  ", "extra spaces"},
		{"Don't Stop!", "dont stop"},
		{"Кино - Звезда по имени Солнце", "кино  звезда по имени солнце"},
	}

	for _, tt := range tests {
		result := NormalizeString(tt.input)
		if result != tt.expected {
			t.Errorf("NormalizeString(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestNormalizeArtist(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Artist1 & Artist2", "artist1 artist2"},
		{"Artist feat. Another", "artist another"},
		{"Artist, Singer, Band", "artist singer band"},
		{"Solo Artist", "solo artist"},
	}

	for _, tt := range tests {
		result := NormalizeArtist(tt.input)
		if result != tt.expected {
			t.Errorf("NormalizeArtist(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
