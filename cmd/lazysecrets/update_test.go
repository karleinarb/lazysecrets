package main

import (
	"path/filepath"
	"testing"
	"time"

	"git.kebcloud.no/keb/lazysecrets/internal/store"
	"git.kebcloud.no/keb/lazysecrets/internal/update"
)

func TestRememberCheckIsWhatTheAppReads(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)

	r := update.Release{Tag: "v9.9.9", Body: "## v9.9.9\n\n- New", URL: "https://example.com/v9.9.9"}
	if err := rememberCheck(r); err != nil {
		t.Fatal(err)
	}

	st, err := store.Load(filepath.Join(dir, "lazysecrets", "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	got := st.UpdateCheck()
	if got.Tag != r.Tag || got.Notes != r.Body || got.URL != r.URL {
		t.Errorf("remembered %+v, want %+v", got, r)
	}
	if time.Since(got.At) > time.Minute {
		t.Errorf("remembered at %s, want now", got.At)
	}
}
