package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.kebcloud.no/keb/lazysecrets/internal/config"
	"git.kebcloud.no/keb/lazysecrets/internal/store"
	"git.kebcloud.no/keb/lazysecrets/internal/ui/app"
	"git.kebcloud.no/keb/lazysecrets/internal/update"
)

// updater is the app's way to find and install releases, replacing the
// binary that's running, from the servers (config releases) or the
// default ones.
func updater(servers []string) *app.Updater {
	c := &update.Client{Servers: servers}
	u := &app.Updater{
		Latest: c.Latest,
		Install: func(ctx context.Context, r update.Release) error {
			exe, err := update.Executable()
			if err != nil {
				return err
			}
			return c.Install(ctx, r, exe)
		},
	}
	if b, err := update.Running(); err == nil {
		u.Replaced = b.Replaced
	}
	return u
}

// updateCmd is lazysecrets update [--check]: the newer release's
// changelog, then (unless --check) install it.
func updateCmd(configPath string, args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	check := fs.Bool("check", false, "just say if there's a newer release")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: lazysecrets update [--check]")
	}
	current := versionString()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	c := &update.Client{Servers: updateSources(configPath, os.Stderr)}
	r, err := c.Latest(ctx)
	if err != nil {
		return fmt.Errorf("looking for a newer lazysecrets: %w", err)
	}
	if err := rememberCheck(r); err != nil {
		fmt.Fprintln(os.Stderr, "couldn't save the check for the app:", err)
	}
	if !update.Newer(current, r.Tag) {
		if strings.HasPrefix(current, "dev") {
			return fmt.Errorf("this is a development build (%s); the latest release is %s: install it with install.sh, or go install …@%s", current, r.Tag, r.Tag)
		}
		fmt.Printf("lazysecrets %s is the latest (%s)\n", current, r.Tag)
		return nil
	}
	fmt.Printf("lazysecrets %s is out (you have %s):\n\n%s\n\n", r.Tag, current, indent(r.Notes(current)))
	if *check {
		fmt.Println("lazysecrets update installs it.")
		return nil
	}
	exe, err := update.Executable()
	if err != nil {
		return err
	}
	fmt.Printf("Updating %s…\n", exe)
	if err := c.Install(ctx, r, exe); err != nil {
		return err
	}
	fmt.Printf("Updated to %s.\n", r.Tag)
	return nil
}

// updateSources are the config's updates.sources. A config that can't be
// read doesn't stop an update, which may be what it takes to read it: one
// written for a newer version. It is said on warn, and the default
// sources are used.
func updateSources(configPath string, warn io.Writer) []string {
	cfg, err := config.LoadAll(strings.Split(configPath, ","))
	if err != nil {
		fmt.Fprintf(warn, "lazysecrets: %v\nUpdating anyway, from the default sources: a newer lazysecrets may know this config.\n\n", err)
		return nil
	}
	return cfg.Updates.Sources
}

// rememberCheck records the latest release in the state file, as the
// app's own check does: otherwise the app keeps offering its older answer
// until that's a day old.
func rememberCheck(r update.Release) error {
	dir, err := config.StateDir()
	if err != nil {
		return err
	}
	st, err := store.Load(filepath.Join(dir, "state.json"))
	if err != nil {
		return err
	}
	return st.SetUpdateCheck(store.UpdateCheck{At: time.Now(), Tag: r.Tag, Notes: r.Body, URL: r.URL})
}

func indent(s string) string {
	if s == "" {
		return "  (no changelog)"
	}
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
