package matching

import (
	"testing"

	"github.com/podpivasiki/musicbridge/internal/models"
)

func TestFindBestMatch_ExactMatch(t *testing.T) {
	m := &Matcher{}

	source := models.TrackDTO{
		Title:  "Bohemian Rhapsody",
		Artist: "Queen",
	}

	candidates := []models.TrackDTO{
		{Title: "We Will Rock You", Artist: "Queen", ExternalID: "1"},
		{Title: "Bohemian Rhapsody", Artist: "Queen", ExternalID: "2"},
		{Title: "Another One Bites the Dust", Artist: "Queen", ExternalID: "3"},
	}

	best, confidence := m.findBestMatch(source, candidates)
	if best == nil {
		t.Fatal("expected a match, got nil")
	}
	if best.ExternalID != "2" {
		t.Errorf("expected ExternalID=2, got %s", best.ExternalID)
	}
	if confidence < HighConfidenceThreshold {
		t.Errorf("expected high confidence, got %f", confidence)
	}
}

func TestFindBestMatch_ISRCMatch(t *testing.T) {
	m := &Matcher{}

	source := models.TrackDTO{
		Title:  "Some Song",
		Artist: "Some Artist",
		ISRC:   "USRC12345678",
	}

	candidates := []models.TrackDTO{
		{Title: "Completely Different", Artist: "Nobody", ISRC: "USRC12345678", ExternalID: "1"},
		{Title: "Some Song", Artist: "Some Artist", ISRC: "OTHER999", ExternalID: "2"},
	}

	best, confidence := m.findBestMatch(source, candidates)
	if best == nil {
		t.Fatal("expected a match, got nil")
	}
	if best.ExternalID != "1" {
		t.Errorf("expected ISRC match (ExternalID=1), got %s", best.ExternalID)
	}
	if confidence != 1.0 {
		t.Errorf("expected confidence 1.0 for ISRC match, got %f", confidence)
	}
}

func TestFindBestMatch_NoCandidates(t *testing.T) {
	m := &Matcher{}

	source := models.TrackDTO{Title: "Test", Artist: "Test"}
	best, confidence := m.findBestMatch(source, nil)

	if best != nil {
		t.Errorf("expected nil, got %+v", best)
	}
	if confidence != 0 {
		t.Errorf("expected 0 confidence, got %f", confidence)
	}
}

func TestFindBestMatch_FuzzyMatch(t *testing.T) {
	m := &Matcher{}

	source := models.TrackDTO{
		Title:  "Smells Like Teen Spirit",
		Artist: "Nirvana",
	}

	candidates := []models.TrackDTO{
		{Title: "Smells Like Teen Spirit - Remastered", Artist: "Nirvana", ExternalID: "1"},
		{Title: "Come As You Are", Artist: "Nirvana", ExternalID: "2"},
	}

	best, confidence := m.findBestMatch(source, candidates)
	if best == nil {
		t.Fatal("expected a match")
	}
	if best.ExternalID != "1" {
		t.Errorf("expected ExternalID=1, got %s", best.ExternalID)
	}
	if confidence < LowConfidenceThreshold {
		t.Errorf("expected reasonable confidence, got %f", confidence)
	}
}
