package export

import (
	"bytes"
	"fmt"

	"github.com/podpivasiki/musicbridge/internal/models"
)

type TextFormatter struct{}

func (f *TextFormatter) Format(tracks []models.TrackDTO) ([]byte, error) {
	var buf bytes.Buffer
	for i, t := range tracks {
		line := fmt.Sprintf("%d. %s - %s", i+1, t.Artist, t.Title)
		if t.Album != "" {
			line += fmt.Sprintf(" [%s]", t.Album)
		}
		buf.WriteString(line + "\n")
	}
	return buf.Bytes(), nil
}

func (f *TextFormatter) ContentType() string { return "text/plain; charset=utf-8" }
func (f *TextFormatter) Extension() string   { return ".txt" }
