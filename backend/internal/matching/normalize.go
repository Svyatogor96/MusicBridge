package matching

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	featPattern    = regexp.MustCompile(`(?i)\s*[\(\[](feat\.?|ft\.?|featuring)\s+[^\)\]]+[\)\]]`)
	remixPattern   = regexp.MustCompile(`(?i)\s*[\(\[](remix|mix|version|edit|remaster(ed)?)[^\)\]]*[\)\]]`)
	extraSpaces    = regexp.MustCompile(`\s+`)
	nonAlphanumeric = regexp.MustCompile(`[^\p{L}\p{N}\s]`)
)

func NormalizeString(s string) string {
	s = norm.NFC.String(s)
	s = strings.ToLower(s)
	s = featPattern.ReplaceAllString(s, "")
	s = remixPattern.ReplaceAllString(s, "")
	s = nonAlphanumeric.ReplaceAllString(s, "")
	s = extraSpaces.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	return s
}

func NormalizeArtist(s string) string {
	s = norm.NFC.String(s)
	s = strings.ToLower(s)

	separators := []string{" & ", " and ", " feat. ", " ft. ", ", ", " x "}
	for _, sep := range separators {
		s = strings.ReplaceAll(s, sep, "|")
	}

	parts := strings.Split(s, "|")
	normalized := make([]string, 0, len(parts))
	for _, p := range parts {
		p = nonAlphanumeric.ReplaceAllString(p, "")
		p = extraSpaces.ReplaceAllString(p, " ")
		p = strings.TrimSpace(p)
		if p != "" {
			normalized = append(normalized, p)
		}
	}

	return strings.Join(normalized, " ")
}

func RemoveDiacritics(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
