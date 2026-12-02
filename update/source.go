// Package update finds, downloads and verifies Linager releases.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/release"
)

// DefaultRepo is the GitHub repository releases are read from.
const DefaultRepo = "bolgov0zero/linager"

// Release is one published release.
type Release struct {
	Tag        string
	Prerelease bool
	Notes      string
	Assets     map[string]string // asset name -> download URL
}

// Complete reports whether the release has everything needed for an update.
func (r Release) Complete() bool {
	for _, n := range []string{release.BinaryAsset(release.ArchAMD64), "manifest.json", "manifest.json.minisig"} {
		if r.Assets[n] == "" {
			return false
		}
	}
	return true
}

// Source lists releases.
type Source interface {
	Releases(ctx context.Context) ([]Release, error)
}

type ghRelease struct {
	Tag        string `json:"tag_name"`
	Prerelease bool   `json:"prerelease"`
	Draft      bool   `json:"draft"`
	Body       string `json:"body"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

type jsonSource struct {
	url string
	// latest is the address of the newest stable release beside the list (GitHub only; a mirror has none).
	latest string
	client *http.Client
}

// GitHub returns the source for a "owner/repo" repository.
func GitHub(repo string) Source {
	if repo == "" {
		repo = DefaultRepo
	}
	api := "https://api.github.com/repos/" + repo + "/releases"
	return &jsonSource{url: api + "?per_page=30", latest: api + "/latest", client: &http.Client{Timeout: 30 * time.Second}}
}

// URL returns a source reading a GitHub-shaped releases.json from base (a mirror or an offline server).
func URL(base string) Source {
	return &jsonSource{url: strings.TrimRight(base, "/") + "/releases.json", client: &http.Client{Timeout: 30 * time.Second}}
}

// NewSource picks GitHub for an empty value or "owner/repo", otherwise treats it as a mirror URL.
func NewSource(spec string) Source {
	if strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://") {
		return URL(spec)
	}
	return GitHub(spec)
}

// get reads one JSON answer of the release source into v.
func (s *jsonSource) get(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "linager-updater")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("release list: %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(v)
}

// Releases lists the releases, with the newest stable one added when the list does not have it: GitHub has kept a published
// release out of its list for hours while its "latest" address already answered with it.
func (s *jsonSource) Releases(ctx context.Context) ([]Release, error) {
	var raw []ghRelease
	if err := s.get(ctx, s.url, &raw); err != nil {
		return nil, err
	}
	if s.latest != "" {
		// only an addition: when it cannot be read, the list stands as it is
		var l ghRelease
		if err := s.get(ctx, s.latest, &l); err == nil && l.Tag != "" && !slices.ContainsFunc(raw, func(g ghRelease) bool { return g.Tag == l.Tag }) {
			raw = append(raw, l)
		}
	}
	out := make([]Release, 0, len(raw))
	for _, g := range raw {
		if g.Draft {
			continue
		}
		r := Release{Tag: g.Tag, Prerelease: g.Prerelease, Notes: g.Body, Assets: map[string]string{}}
		for _, a := range g.Assets {
			r.Assets[a.Name] = a.URL
		}
		out = append(out, r)
	}
	return out, nil
}

// Channel names.
const (
	Stable = "stable"
	Beta   = "beta"
)

// Latest returns the highest complete release for the channel (stable skips pre-releases).
func Latest(rels []Release, channel string) (Release, bool) {
	var best Release
	found := false
	for _, r := range rels {
		v := release.ParseVersion(r.Tag)
		if !r.Complete() || !v.Valid {
			continue
		}
		// The pre-release flag comes from the (unsigned) release list; the tag is bound to the signed
		// manifest, so a version with a suffix never counts as stable whatever the list claims.
		if channel != Beta && (r.Prerelease || v.Pre != "") {
			continue
		}
		if !found || release.Newer(r.Tag, best.Tag) {
			best, found = r, true
		}
	}
	return best, found
}

// Find returns the release with the given tag (with or without a leading v).
func Find(rels []Release, version string) (Release, error) {
	want := strings.TrimPrefix(version, "v")
	for _, r := range rels {
		if strings.TrimPrefix(r.Tag, "v") == want {
			if !r.Complete() {
				return Release{}, errors.New("release " + r.Tag + " is incomplete")
			}
			return r, nil
		}
	}
	return Release{}, errors.New("release " + version + " not found")
}

// NotesLines turns release notes into short bullet lines.
func NotesLines(body string) []string {
	out := []string{} // never nil: the web reads notes.length
	full := false
	for _, raw := range strings.Split(body, "\n") {
		l := strings.TrimSpace(raw)
		item := strings.TrimSpace(strings.TrimLeft(l, "-*• "))
		if item == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(strings.ToLower(item), "full changelog") {
			continue
		}
		// An indented line that is not a new bullet continues the previous item (wrapped CHANGELOG lines).
		if len(out) > 0 && raw != l && !strings.ContainsAny(l[:1], "-*•") {
			if !full {
				out[len(out)-1] += " " + item
			}
			continue
		}
		if full = len(out) >= 12; !full {
			out = append(out, item)
		}
	}
	return out
}
