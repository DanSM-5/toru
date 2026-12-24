package libtorrent

import (
	"net/url"
	"strings"
	"testing"
)

func TestEpisodeStreamURL(t *testing.T) {
	paths := []string{
		"Show/Episode 01.mkv",
		"[Group] Show - 01 (1080p) [ABCD1234].mkv",
		"Show & Friends #1 + Extras/100% Episode=1?.mkv",
		"Séries/Épisode 01.mkv",
	}

	for _, p := range paths {
		link := episodeStreamURL("8888", "abc", p)

		if strings.ContainsAny(link, " +#") {
			t.Errorf("link for %q is not escaped: %s", p, link)
		}

		u, err := url.Parse(link)
		if err != nil {
			t.Fatalf("invalid link for %q: %v", p, err)
		}
		q := u.Query()
		if got := q.Get("filepath"); got != p {
			t.Errorf("filepath = %q, want %q (link %s)", got, p, link)
		}
		if got := q.Get("hash"); got != "abc" {
			t.Errorf("hash = %q, want %q (link %s)", got, "abc", link)
		}
	}
}
