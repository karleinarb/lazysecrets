package bitwarden

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"git.kebcloud.no/keb/lazysecrets/internal/provider"
)

const (
	folders = `[{"id":"f-work","name":"Work/AWS"},{"id":null,"name":"No Folder"}]`
	items   = `[
	{"id":"11111111-aaaa","folderId":"f-work","type":1,"name":"console","notes":"root account","revisionDate":"2026-01-02T03:04:05.000Z",
	 "fields":[{"name":"account id","value":"1234","type":0},{"name":"password","value":"old","type":1},{"name":"linked","value":null,"type":3}],
	 "login":{"username":"alice","password":"hunter2","totp":null,"uris":[{"uri":"https://aws.amazon.com"}]}},
	{"id":"22222222-bbbb","folderId":"f-work","type":1,"name":"console","login":{"username":"bob","password":"b","totp":"GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"}},
	{"id":"00000000-ffff","folderId":null,"type":1,"name":"steam","login":{"totp":"steam://ABCDEFGH"}},
	{"id":"33333333-cccc","folderId":null,"type":1,"name":"wifi","login":{"username":null,"password":"w1"}},
	{"id":"44444444-dddd","folderId":null,"type":1,"name":"wifi","login":{"username":null,"password":"w2"}},
	{"id":"55555555-eeee","folderId":null,"type":3,"name":"visa","card":{"number":"4111","code":"123","brand":null}}
	]`
)

// fakeBW answers bw commands by their first two arguments, and records
// them with the environment they ran in.
type fakeBW struct {
	mu     sync.Mutex
	status string // what bw status says; with it set, lists fail without the session "key"
	server string // as set with bw config server
	calls  []string
}

func (f *fakeBW) run(_ context.Context, env []string, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if args[len(args)-1] != "--nointeraction" {
		return nil, errors.New("would prompt")
	}
	cmd := strings.Join(args[:len(args)-1], " ")
	f.calls = append(f.calls, strings.Join(append(env, cmd), " "))
	switch {
	case cmd == "status":
		return []byte(`{"serverUrl":"` + f.server + `","status":"` + f.status + `"}`), nil
	case strings.HasPrefix(cmd, "config server "):
		f.server = strings.TrimPrefix(cmd, "config server ")
		return nil, nil
	case f.status != "" && !slices.Contains(env, "BW_SESSION=key"):
		return nil, errors.New("bw list: Vault is locked.")
	case cmd == "list folders":
		return []byte(folders), nil
	case cmd == "list items":
		return []byte(items), nil
	case cmd == "sync":
		return nil, nil
	case cmd == "get totp 00000000-ffff":
		return []byte("2BC4D\n"), nil
	}
	return nil, errors.New("unexpected: " + cmd)
}

func newFake(f *fakeBW) *Provider {
	p := New("", "", "", false)
	p.run = f.run
	return p
}

func names[T any](list []T, name func(T) string) string {
	var out []string
	for _, v := range list {
		out = append(out, name(v))
	}
	return strings.Join(out, ", ")
}

func TestFoldersItemsFields(t *testing.T) {
	ctx := context.Background()
	p := newFake(&fakeBW{})
	srcs, err := p.Sources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(srcs, func(s provider.Source) string { return s.ID + "=" + s.Name }); got != "f-work=Work/AWS, none=No Folder" {
		t.Fatalf("sources: %s", got)
	}

	work, _ := p.Containers(ctx, srcs[0])
	if got := names(work, func(c provider.Container) string { return c.Name + "|" + c.Detail }); got != "console (alice)|alice, console (bob)|bob" {
		t.Errorf("items sharing a name: %s", got)
	}
	if len(work[0].Attrs) != 2 || work[0].Attrs[0].Value != "alice" || work[0].Attrs[1].Value != "https://aws.amazon.com" {
		t.Errorf("attrs: %+v", work[0].Attrs)
	}
	loose, _ := p.Containers(ctx, srcs[1])
	if got := names(loose, func(c provider.Container) string { return c.Name + "|" + c.Detail }); got != "steam|, visa|card, wifi (33333333)|, wifi (44444444)|" {
		t.Errorf("items in no folder: %s", got)
	}

	objs, err := p.Objects(ctx, work[0], provider.TypeSecret)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(objs, func(o provider.Object) string { return o.Name }); got != "username, password, account id, password (2), notes" {
		t.Errorf("fields: %s", got)
	}
	if objs[0].Updated.IsZero() || objs[0].ID != "11111111-aaaa/username" {
		t.Errorf("object: %+v", objs[0])
	}
	for name, want := range map[string]string{"password": "hunter2", "password (2)": "old", "notes": "root account"} {
		v, err := p.Value(ctx, provider.Object{Container: work[0], Name: name})
		if err != nil || v.Reveal() != want {
			t.Errorf("%s = %q, %v; want %q", name, v.Reveal(), err, want)
		}
	}
	card, _ := p.Objects(ctx, loose[1], provider.TypeSecret)
	if got := names(card, func(o provider.Object) string { return o.Name }); got != "code, number" {
		t.Errorf("card fields: %s", got)
	}
	if _, err := p.Objects(ctx, work[0], provider.TypeKey); !errors.Is(err, provider.ErrUnsupported) {
		t.Errorf("keys: %v", err)
	}
}

// A remembered key opens the vault on the next start, until bw stops
// taking it.
func TestRememberSession(t *testing.T) {
	ctx := context.Background()
	keyring.MockInit()
	start := func() (*Provider, error) {
		p := New("home", "", "", true)
		p.run = (&fakeBW{status: "locked"}).run
		_, err := p.Sources(ctx)
		return p, err
	}
	_, err := start()
	var auth *provider.AuthError
	if !errors.As(err, &auth) {
		t.Fatalf("nothing remembered yet: %v", err)
	}
	if err := auth.Output([]byte("key\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := start(); err != nil {
		t.Fatalf("with the key remembered: %v", err)
	}
	if err := keyring.Set(keyringService, "Bitwarden:home", "stale"); err != nil {
		t.Fatal(err)
	}
	if _, err := start(); !errors.As(err, &auth) {
		t.Fatalf("with a key bw no longer takes: %v", err)
	}

	forgetful := New("home", "", "", false)
	forgetful.run = (&fakeBW{status: "locked"}).run
	if _, err := forgetful.Sources(ctx); !errors.As(err, &auth) {
		t.Fatalf("not asked to remember: %v", err)
	}
}

// The code is worked out from the seed, which never leaves the provider;
// a seed that isn't standard TOTP is bw's to work out.
func TestTOTP(t *testing.T) {
	ctx := context.Background()
	f := &fakeBW{}
	p := newFake(f)
	p.now = func() time.Time { return time.Unix(59, 0) }
	srcs, _ := p.Sources(ctx)
	work, _ := p.Containers(ctx, srcs[0])
	objs, _ := p.Objects(ctx, work[1], provider.TypeSecret)
	if got := names(objs, func(o provider.Object) string { return o.Name }); got != "username, password, totp" {
		t.Fatalf("fields: %s", got)
	}
	v, err := p.Value(ctx, objs[2])
	if err != nil || v.Reveal() != "287082" || v.Expires().Unix() != 60 {
		t.Fatalf("totp = %q until %v, %v", v.Reveal(), v.Expires(), err)
	}
	if strings.Contains(strings.Join(f.calls, "\n"), "get totp") {
		t.Errorf("asked bw: %v", f.calls)
	}

	loose, _ := p.Containers(ctx, srcs[1])
	steam, _ := p.Objects(ctx, loose[0], provider.TypeSecret)
	v, err = p.Value(ctx, steam[len(steam)-1])
	if err != nil || v.Reveal() != "2BC4D" || !v.Expires().IsZero() {
		t.Fatalf("steam = %q until %v, %v", v.Reveal(), v.Expires(), err)
	}
}

// A link names the folder and the item: no IDs.
func TestReadByName(t *testing.T) {
	ctx := context.Background()
	p := newFake(&fakeBW{})
	id, ok, err := p.Locate(ctx, "work/aws")
	if err != nil || !ok || id != "f-work" {
		t.Fatalf("Locate = %q, %v, %v", id, ok, err)
	}
	if id, ok, _ := p.Locate(ctx, "no folder"); !ok || id != noFolder {
		t.Errorf("no folder: %q, %v", id, ok)
	}
	if _, ok, _ := p.Locate(ctx, "elsewhere"); ok {
		t.Error("found a folder that isn't there")
	}
	c := provider.Container{Source: provider.Source{ID: id}, Name: "console (bob)"}
	v, err := p.Value(ctx, provider.Object{Container: c, Name: "password"})
	if err != nil || v.Reveal() != "b" {
		t.Errorf("value = %q, %v", v.Reveal(), err)
	}
	c.Name = "gone"
	if _, err := p.Value(ctx, provider.Object{Container: c, Name: "password"}); err == nil {
		t.Error("no error for an item that isn't there")
	}
}

func TestLockedThenUnlocked(t *testing.T) {
	ctx := context.Background()
	for status, login := range map[string]string{"locked": "bw unlock --raw", "unauthenticated": "bw login --raw"} {
		f := &fakeBW{status: status}
		p := New("personal", "/bw/personal", "", false)
		p.run = f.run
		_, err := p.Sources(ctx)
		var auth *provider.AuthError
		if !errors.As(err, &auth) {
			t.Fatalf("%s: %v is no AuthError", status, err)
		}
		if got := strings.Join(auth.Login, " "); got != login || auth.Account != "Bitwarden · personal" ||
			!slices.Equal(auth.Env, []string{"BITWARDENCLI_APPDATA_DIR=/bw/personal"}) {
			t.Errorf("%s: login %q, account %q, env %v", status, got, auth.Account, auth.Env)
		}

		auth.Output([]byte("key\n"))
		srcs, err := p.Sources(ctx)
		if err != nil || len(srcs) != 2 {
			t.Fatalf("%s, unlocked: %v, %v", status, srcs, err)
		}
		if last := f.calls[len(f.calls)-1]; !strings.HasPrefix(last, "BITWARDENCLI_APPDATA_DIR=/bw/personal BW_SESSION=key list ") {
			t.Errorf("%s: ran %q", status, last)
		}
	}
}

func TestOtherFailuresStay(t *testing.T) {
	p := newFake(&fakeBW{status: "unlocked"})
	_, err := p.Sources(context.Background())
	var auth *provider.AuthError
	if err == nil || errors.As(err, &auth) {
		t.Errorf("err = %v", err)
	}
}

// The first load reads bw's local copy; a refresh syncs it first.
func TestRefreshSyncs(t *testing.T) {
	ctx := context.Background()
	f := &fakeBW{}
	p := newFake(f)
	if _, err := p.Sources(ctx); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(f.calls, "sync") {
		t.Errorf("synced on the first load: %v", f.calls)
	}
	if _, err := p.Containers(ctx, provider.Source{ID: noFolder}); err != nil || len(f.calls) != 2 {
		t.Errorf("listing items ran bw again: %v, %v", f.calls, err)
	}
	if _, err := p.Sources(ctx); err != nil || f.calls[2] != "sync" {
		t.Errorf("refresh: %v, %v", f.calls, err)
	}
}

// bw takes another server only while signed out: the configured one is
// set just before the sign-in, and without one the sign-in asks.
func TestServer(t *testing.T) {
	ctx := context.Background()
	signIn := func(status, configured string) (*fakeBW, *provider.AuthError) {
		f := &fakeBW{status: status, server: "https://other.example.com"}
		p := New("", "", configured, false)
		p.run = f.run
		var auth *provider.AuthError
		if _, err := p.Sources(ctx); !errors.As(err, &auth) {
			t.Fatalf("%s: %v is no AuthError", status, err)
		}
		return f, auth
	}
	if f, auth := signIn("unauthenticated", "https://vault.example.com/"); f.server != "https://vault.example.com" || auth.Choice != nil {
		t.Errorf("configured: bw's server is %s, choice %+v", f.server, auth.Choice)
	}
	if f, auth := signIn("locked", "https://vault.example.com"); f.server != "https://other.example.com" || auth.Choice != nil {
		t.Errorf("signed in: bw's server is %s, choice %+v", f.server, auth.Choice)
	}

	f, auth := signIn("unauthenticated", "")
	if auth.Choice == nil || f.server != "https://other.example.com" {
		t.Fatalf("no choice, or the server changed unasked: %+v, %s", auth.Choice, f.server)
	}
	if got := names(auth.Choice.Options, func(o provider.ChoiceOption) string { return o.Key + "=" + o.Value }); got !=
		"k=https://other.example.com, u=https://vault.bitwarden.com, e=https://vault.bitwarden.eu, s=" {
		t.Errorf("options: %s", got)
	}
	if err := auth.Choice.Pick(ctx, "vault.example.com/"); err != nil || f.server != "https://vault.example.com" {
		t.Errorf("picked: %s, %v", f.server, err)
	}
	if err := auth.Choice.Pick(ctx, "ftp://vault.example.com"); err == nil {
		t.Error("took a URL that isn't http(s)")
	}
}
