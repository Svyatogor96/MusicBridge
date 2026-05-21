package export

import (
	"fmt"

	"github.com/podpivasiki/musicbridge/internal/models"
)

type Formatter interface {
	Format(tracks []models.TrackDTO) ([]byte, error)
	ContentType() string
	Extension() string
}

type Service struct {
	formatters map[string]Formatter
}

func NewService() *Service {
	s := &Service{
		formatters: make(map[string]Formatter),
	}
	s.formatters["json"] = &JSONFormatter{}
	s.formatters["csv"] = &CSVFormatter{}
	s.formatters["txt"] = &TextFormatter{}
	s.formatters["m3u"] = &M3UFormatter{}
	return s
}

func (s *Service) Export(tracks []models.TrackDTO, format string) (data []byte, contentType string, ext string, err error) {
	f, ok := s.formatters[format]
	if !ok {
		return nil, "", "", fmt.Errorf("unsupported format: %s", format)
	}

	data, err = f.Format(tracks)
	if err != nil {
		return nil, "", "", fmt.Errorf("format tracks: %w", err)
	}

	return data, f.ContentType(), f.Extension(), nil
}
