package matching

import (
	"context"
	"log"

	"github.com/adrg/strutil"
	"github.com/adrg/strutil/metrics"

	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
)

const (
	HighConfidenceThreshold = 0.85
	LowConfidenceThreshold  = 0.60
)

type Matcher struct {
	db *storage.DB
}

func NewMatcher(db *storage.DB) *Matcher {
	return &Matcher{db: db}
}

// MatchTracks matches source tracks against the target service.
// targetP must be a per-user Provider instance (already bound to a token).
func (m *Matcher) MatchTracks(
	ctx context.Context,
	tracks []models.TrackDTO,
	sourceProvider string,
	targetP provider.Provider,
) ([]models.MatchedTrackDTO, error) {
	targetName := targetP.Name()
	results := make([]models.MatchedTrackDTO, 0, len(tracks))

	for _, src := range tracks {
		matched := models.MatchedTrackDTO{
			Source: src,
			Status: models.MatchPending,
		}

		cached, err := m.db.GetTrackMatch(sourceProvider, src.ExternalID, targetName)
		if err == nil && cached.Status == models.MatchFound {
			matched.Status = models.MatchFound
			matched.Confidence = cached.Confidence
			matched.Target = &models.TrackDTO{ExternalID: cached.TargetID, Provider: targetName}
			results = append(results, matched)
			continue
		}

		candidates, err := targetP.SearchTrack(ctx, src.Artist, src.Title)
		if err != nil {
			log.Printf("search track in %s: %v", targetName, err)
			matched.Status = models.MatchNotFound
			results = append(results, matched)
			continue
		}

		best, confidence := m.findBestMatch(src, candidates)
		if best != nil && confidence >= HighConfidenceThreshold {
			matched.Target = best
			matched.Confidence = confidence
			matched.Status = models.MatchFound
		} else if best != nil && confidence >= LowConfidenceThreshold {
			matched.Target = best
			matched.Confidence = confidence
			matched.Status = models.MatchAmbiguous
		} else {
			matched.Status = models.MatchNotFound
		}

		targetID := ""
		if matched.Target != nil {
			targetID = matched.Target.ExternalID
		}
		_ = m.db.SaveTrackMatch(&models.TrackMatch{
			SourceProvider: sourceProvider,
			SourceID:       src.ExternalID,
			TargetProvider: targetName,
			TargetID:       targetID,
			Confidence:     matched.Confidence,
			Status:         matched.Status,
		})

		results = append(results, matched)
	}

	return results, nil
}

func (m *Matcher) findBestMatch(source models.TrackDTO, candidates []models.TrackDTO) (*models.TrackDTO, float64) {
	if len(candidates) == 0 {
		return nil, 0
	}

	jw := metrics.NewJaroWinkler()
	jw.CaseSensitive = false

	srcTitle := NormalizeString(source.Title)
	srcArtist := NormalizeArtist(source.Artist)

	var bestCandidate *models.TrackDTO
	bestScore := 0.0

	for i, c := range candidates {
		candTitle := NormalizeString(c.Title)
		candArtist := NormalizeArtist(c.Artist)

		titleSim := strutil.Similarity(srcTitle, candTitle, jw)
		artistSim := strutil.Similarity(srcArtist, candArtist, jw)

		score := titleSim*0.5 + artistSim*0.5

		if source.ISRC != "" && c.ISRC != "" && source.ISRC == c.ISRC {
			score = 1.0
		}

		if score > bestScore {
			bestScore = score
			bestCandidate = &candidates[i]
		}
	}

	return bestCandidate, bestScore
}

type ProviderNotFoundError struct {
	Name string
}

func (e *ProviderNotFoundError) Error() string {
	return "provider not found: " + e.Name
}
