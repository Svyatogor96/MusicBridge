package export

import (
	"bytes"
	"encoding/csv"
	"strconv"

	"github.com/podpivasiki/musicbridge/internal/models"
)

type CSVFormatter struct{}

func (f *CSVFormatter) Format(tracks []models.TrackDTO) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := []string{"Title", "Artist", "Album", "Duration (ms)", "Provider", "External ID"}
	if err := w.Write(header); err != nil {
		return nil, err
	}

	for _, t := range tracks {
		row := []string{
			t.Title,
			t.Artist,
			t.Album,
			strconv.Itoa(t.DurationMs),
			t.Provider,
			t.ExternalID,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func (f *CSVFormatter) ContentType() string { return "text/csv" }
func (f *CSVFormatter) Extension() string   { return ".csv" }
