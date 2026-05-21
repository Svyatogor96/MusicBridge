package transfer

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/podpivasiki/musicbridge/internal/matching"
	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
)

const maxConcurrentTransfersPerUser = 3

type Service struct {
	db       *storage.DB
	registry *provider.Registry
	matcher  *matching.Matcher

	mu              sync.Mutex
	activeTransfers map[uint]int
}

func NewService(db *storage.DB, registry *provider.Registry, matcher *matching.Matcher) *Service {
	return &Service{
		db:              db,
		registry:        registry,
		matcher:         matcher,
		activeTransfers: make(map[uint]int),
	}
}

func (s *Service) acquireSlot(userID uint) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeTransfers[userID] >= maxConcurrentTransfersPerUser {
		return false
	}
	s.activeTransfers[userID]++
	return true
}

func (s *Service) releaseSlot(userID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activeTransfers[userID]--
	if s.activeTransfers[userID] <= 0 {
		delete(s.activeTransfers, userID)
	}
}

func (s *Service) Preview(
	ctx context.Context,
	userID uint,
	req models.TransferRequest,
) ([]models.MatchedTrackDTO, error) {
	srcP, err := s.userProvider(userID, req.SourceProvider)
	if err != nil {
		return nil, err
	}
	tgtP, err := s.userProvider(userID, req.TargetProvider)
	if err != nil {
		return nil, err
	}

	tracks, err := s.fetchTracks(ctx, srcP, req)
	if err != nil {
		return nil, fmt.Errorf("fetch source tracks: %w", err)
	}

	matched, err := s.matcher.MatchTracks(ctx, tracks, req.SourceProvider, tgtP)
	if err != nil {
		return nil, fmt.Errorf("match tracks: %w", err)
	}

	return matched, nil
}

func (s *Service) Execute(
	ctx context.Context,
	userID uint,
	req models.TransferRequest,
) (*models.Transfer, error) {
	if !s.acquireSlot(userID) {
		return nil, fmt.Errorf("too many concurrent transfers, maximum %d allowed", maxConcurrentTransfersPerUser)
	}

	srcP, err := s.userProvider(userID, req.SourceProvider)
	if err != nil {
		s.releaseSlot(userID)
		return nil, err
	}
	tgtP, err := s.userProvider(userID, req.TargetProvider)
	if err != nil {
		s.releaseSlot(userID)
		return nil, err
	}

	tracks, err := s.fetchTracks(ctx, srcP, req)
	if err != nil {
		s.releaseSlot(userID)
		return nil, fmt.Errorf("fetch source tracks: %w", err)
	}

	if len(req.TrackIDs) > 0 {
		tracks = filterTracks(tracks, req.TrackIDs)
	}

	if len(tracks) == 0 {
		s.releaseSlot(userID)
		return nil, fmt.Errorf("no tracks to transfer")
	}

	now := time.Now()
	t := &models.Transfer{
		UserID:         userID,
		SourceProvider: req.SourceProvider,
		TargetProvider: req.TargetProvider,
		Type:           req.Type,
		Status:         models.TransferRunning,
		TotalTracks:    len(tracks),
		StartedAt:      &now,
	}
	if err := s.db.SaveTransfer(t); err != nil {
		s.releaseSlot(userID)
		return nil, fmt.Errorf("save transfer: %w", err)
	}

	transferID := t.ID

	go s.executeAsync(transferID, userID, tracks, req, tgtP)

	return t, nil
}

func (s *Service) executeAsync(
	transferID uint,
	userID uint,
	tracks []models.TrackDTO,
	req models.TransferRequest,
	targetP provider.Provider,
) {
	defer s.releaseSlot(userID)

	ctx := context.Background()

	update := func(fn func(t *models.Transfer)) {
		t, err := s.db.GetTransfer(transferID)
		if err != nil {
			log.Printf("load transfer %d for update: %v", transferID, err)
			return
		}
		fn(t)
		if err := s.db.SaveTransfer(t); err != nil {
			log.Printf("save transfer %d: %v", transferID, err)
		}
	}

	matched, err := s.matcher.MatchTracks(ctx, tracks, req.SourceProvider, targetP)
	if err != nil {
		log.Printf("match tracks in async: %v", err)
		update(func(t *models.Transfer) {
			t.Status = models.TransferFailed
			t.ErrorMessage = "matching failed"
			now := time.Now()
			t.CompletedAt = &now
		})
		return
	}

	var matchedCount, failedCount int
	var matchedIDs []string
	for _, m := range matched {
		if (m.Status == models.MatchFound || m.Status == models.MatchAmbiguous) && m.Target != nil {
			matchedIDs = append(matchedIDs, m.Target.ExternalID)
			matchedCount++
		} else {
			failedCount++
		}
	}

	var transferErr string
	addFailed := false
	if len(matchedIDs) > 0 {
		switch req.Type {
		case models.TransferLiked:
			if err := s.addTracksWithRetry(ctx, targetP, matchedIDs); err != nil {
				log.Printf("add tracks to liked: %v", err)
				transferErr = "failed to add tracks to liked"
				addFailed = true
			}
		case models.TransferPlaylist:
			name := req.PlaylistID
			if name == "" {
				name = fmt.Sprintf("Imported from %s", req.SourceProvider)
			}
			_, err := targetP.CreatePlaylist(ctx, name, "", matchedIDs)
			if err != nil {
				log.Printf("create playlist: %v", err)
				transferErr = "failed to create playlist"
				addFailed = true
			}
		}
	}

	update(func(t *models.Transfer) {
		t.Matched = matchedCount
		t.Failed = failedCount
		t.ErrorMessage = transferErr
		now := time.Now()
		t.CompletedAt = &now
		if addFailed || matchedCount == 0 {
			t.Status = models.TransferFailed
		} else {
			t.Status = models.TransferCompleted
		}
	})
}

func (s *Service) addTracksWithRetry(ctx context.Context, p provider.Provider, ids []string) error {
	const batchSize = 50
	for i := 0; i < len(ids); i += batchSize {
		end := i + batchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[i:end]

		var lastErr error
		for attempt := 0; attempt < 3; attempt++ {
			if err := p.AddToLiked(ctx, batch); err != nil {
				lastErr = err
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			lastErr = nil
			break
		}
		if lastErr != nil {
			return fmt.Errorf("batch %d-%d: %w", i, end, lastErr)
		}
	}
	return nil
}

func (s *Service) userProvider(userID uint, providerName string) (provider.Provider, error) {
	tmpl, ok := s.registry.Get(providerName)
	if !ok {
		return nil, fmt.Errorf("unknown provider: %s", providerName)
	}

	token, err := s.db.GetUserToken(userID, providerName)
	if err != nil {
		return nil, fmt.Errorf("not connected to %s", providerName)
	}

	return tmpl.WithToken(token.AccessToken), nil
}

func (s *Service) fetchTracks(
	ctx context.Context,
	srcP provider.Provider,
	req models.TransferRequest,
) ([]models.TrackDTO, error) {
	switch req.Type {
	case models.TransferLiked:
		return srcP.GetLikedTracks(ctx)
	case models.TransferPlaylist:
		if req.PlaylistID == "" {
			return nil, fmt.Errorf("playlist_id is required for playlist transfer")
		}
		return srcP.GetPlaylistTracks(ctx, req.PlaylistID)
	default:
		return nil, fmt.Errorf("unknown transfer type: %s", req.Type)
	}
}

func filterTracks(tracks []models.TrackDTO, allowedIDs []string) []models.TrackDTO {
	allowed := make(map[string]struct{}, len(allowedIDs))
	for _, id := range allowedIDs {
		allowed[id] = struct{}{}
	}
	filtered := make([]models.TrackDTO, 0, len(allowedIDs))
	for _, t := range tracks {
		if _, ok := allowed[t.ExternalID]; ok {
			filtered = append(filtered, t)
		}
	}
	return filtered
}
