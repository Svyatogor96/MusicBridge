package export

import (
	"encoding/json"

	"github.com/podpivasiki/musicbridge/internal/models"
)

type JSONFormatter struct{}

func (f *JSONFormatter) Format(tracks []models.TrackDTO) ([]byte, error) {
	return json.MarshalIndent(tracks, "", "  ")
}

func (f *JSONFormatter) ContentType() string { return "application/json" }
func (f *JSONFormatter) Extension() string   { return ".json" }
