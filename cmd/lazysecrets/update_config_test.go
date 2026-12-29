package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A config this version can't read, a newer one's, doesn't stop the
// update that would make it readable.
func TestUpdateSourcesDespiteConfig(t *testing.T) {
	dir := t.TempDir()
	write := func(name, yaml string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	var warn strings.Builder
	good := write("good.yaml", "updates:\n  sources: [https://git.example.com/me/lazysecrets]\n")
	if got := updateSources(good, &warn); !slices.Equal(got, []string{"https://git.example.com/me/lazysecrets"}) || warn.Len() != 0 {
		t.Errorf("sources %v, warning %q", got, warn.String())
	}

	newer := write("newer.yaml", "updates:\n  sources: [https://git.example.com/me/lazysecrets]\nfromTheFuture: true\n")
	if got := updateSources(newer, &warn); got != nil {
		t.Errorf("sources from a config that can't be read: %v", got)
	}
	for _, want := range []string{"newer.yaml", "fromTheFuture", "Updating anyway, from the default sources"} {
		if !strings.Contains(warn.String(), want) {
			t.Errorf("warning lacks %q:\n%s", want, warn.String())
		}
	}
}
