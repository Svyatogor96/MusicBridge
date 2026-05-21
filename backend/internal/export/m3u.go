package export

import (
	"bytes"
	"fmt"

	"github.com/podpivasiki/musicbridge/internal/models"
)

type M3UFormatter struct{}

func (f *M3UFormatter) Format(tracks []models.TrackDTO) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("#EXTM3U\n")

	for _, t := range tracks {
		durationSec := t.DurationMs / 1000
		buf.WriteString(fmt.Sprintf("#EXTINF:%d,%s - %s\n", durationSec, t.Artist, t.Title))
		if t.URI != "" {
			buf.WriteString(t.URI + "\n")
		} else {
			buf.WriteString(fmt.Sprintf("# %s:%s\n", t.Provider, t.ExternalID))
		}
	}
	return buf.Bytes(), nil
}

func (f *M3UFormatter) ContentType() string { return "audio/x-mpegurl" }
func (f *M3UFormatter) Extension() string   { return ".m3u" }
