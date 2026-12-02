package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// GitHub has left a published release out of its list while the "latest" address already named it.
func TestAReleaseThatTheListLeftOutIsAddedFromLatest(t *testing.T) {
	latest := `{"tag_name":"v1.11.0","assets":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/releases":
			_, _ = w.Write([]byte(`[{"tag_name":"v1.10.1","assets":[]}]`))
		case r.URL.Path == "/releases/latest" && latest != "":
			_, _ = w.Write([]byte(latest))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	s := &jsonSource{url: srv.URL + "/releases", latest: srv.URL + "/releases/latest", client: srv.Client()}
	tags := func() []string {
		rels, err := s.Releases(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rels {
			out = append(out, r.Tag)
		}
		return out
	}
	if got := tags(); len(got) != 2 || got[1] != "v1.11.0" {
		t.Fatalf("the missing release must be added: %v", got)
	}
	latest = `{"tag_name":"v1.10.1","assets":[]}`
	if got := tags(); len(got) != 1 {
		t.Fatalf("a release of the list is not taken twice: %v", got)
	}
	// without a "latest" answer the list is enough
	latest = ""
	if got := tags(); len(got) != 1 || got[0] != "v1.10.1" {
		t.Fatalf("got %v", got)
	}
}

func TestOnlyGitHubHasALatestAddress(t *testing.T) {
	if s := GitHub("").(*jsonSource); s.latest != "https://api.github.com/repos/"+DefaultRepo+"/releases/latest" {
		t.Fatalf("got %q", s.latest)
	}
	if s := URL("https://mirror.example/linager").(*jsonSource); s.latest != "" {
		t.Fatalf("a mirror has none: %q", s.latest)
	}
}
