// Package bitwarden is the Bitwarden provider, through the bw CLI. Sources
// are an account's folders, containers are items (a login, a note) and
// objects are an item's fields.
package bitwarden

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"

	"git.kebcloud.no/keb/lazysecrets/internal/provider"
)

// keyringService is where remembered session keys are kept in the
// system's keyring, one per account under the provider's ID.
const keyringService = "lazysecrets"

// noFolder is the source ID of the items in no folder, which bw lists as
// a folder without an ID.
const noFolder = "none"

// fieldLinked is a custom field that points at another field of its item,
// with no value of its own.
const fieldLinked = 3

var typeNames = map[int]string{2: "note", 3: "card", 4: "identity", 5: "SSH key"}

type folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type item struct {
	ID       string    `json:"id"`
	FolderID string    `json:"folderId"`
	Type     int       `json:"type"`
	Name     string    `json:"name"`
	Notes    string    `json:"notes"`
	Revised  time.Time `json:"revisionDate"`
	Fields   []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
		Type  int    `json:"type"`
	} `json:"fields"`
	Login *struct {
		Username string `json:"username"`
		Password string `json:"password"`
		TOTP     string `json:"totp"`
		URIs     []struct {
			URI string `json:"uri"`
		} `json:"uris"`
	} `json:"login"`
	Card     map[string]any `json:"card"`
	Identity map[string]any `json:"identity"`
	SSHKey   map[string]any `json:"sshKey"`
}

type field struct {
	name, value string
	// seed marks a login's TOTP seed: what is read is the code it gives.
	seed bool
}

// fields are the item's values that are set, each under a name of its own.
func (it item) fields() []field {
	var out []field
	add := func(name, value string) {
		if value == "" {
			return
		}
		// Custom fields can repeat a name, or take a built-in one.
		base := name
		for n := 2; slices.ContainsFunc(out, func(f field) bool { return f.name == name }); n++ {
			name = fmt.Sprintf("%s (%d)", base, n)
		}
		out = append(out, field{name: name, value: value})
	}
	if l := it.Login; l != nil {
		add("username", l.Username)
		add("password", l.Password)
		if l.TOTP != "" {
			out = append(out, field{name: "totp", value: l.TOTP, seed: true})
		}
	}
	for _, m := range []map[string]any{it.Card, it.Identity, it.SSHKey} {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if s, ok := m[k].(string); ok {
				add(k, s)
			}
		}
	}
	for _, f := range it.Fields {
		if f.Type != fieldLinked {
			add(cmp.Or(f.Name, "field"), f.Value)
		}
	}
	add("notes", it.Notes)
	return out
}

func (it item) username() string {
	if it.Login == nil {
		return ""
	}
	return it.Login.Username
}

// vault is an account's folders and items, values included, as bw
// decrypted them.
type vault struct {
	folders []folder
	items   []item
}

// containers are the items in a folder, by name. Items sharing a name are
// told apart by username, or by ID when that doesn't, so each has a link
// of its own.
func (v *vault) containers(src provider.Source) []provider.Container {
	var in []item
	names, logins := map[string]int{}, map[[2]string]int{}
	for _, it := range v.items {
		if cmp.Or(it.FolderID, noFolder) == src.ID {
			in = append(in, it)
			names[it.Name]++
			logins[[2]string{it.Name, it.username()}]++
		}
	}
	out := make([]provider.Container, 0, len(in))
	for _, it := range in {
		c := provider.Container{Source: src, ID: it.ID, Name: it.Name, Detail: cmp.Or(it.username(), typeNames[it.Type])}
		if names[it.Name] > 1 {
			suffix := it.username()
			if suffix == "" || logins[[2]string{it.Name, suffix}] > 1 {
				suffix = it.ID[:min(8, len(it.ID))]
			}
			c.Name += " (" + suffix + ")"
		}
		if it.Login != nil {
			if it.Login.Username != "" {
				c.Attrs = append(c.Attrs, provider.Attr{Label: "username", Value: it.Login.Username})
			}
			for _, u := range it.Login.URIs {
				c.Attrs = append(c.Attrs, provider.Attr{Label: "URL", Value: u.URI})
			}
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b provider.Container) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

// item finds c's item: by ID, or by name when c comes from a link.
func (v *vault) item(c provider.Container) (item, error) {
	id := c.ID
	if id == "" {
		for _, listed := range v.containers(c.Source) {
			if listed.Name == c.Name {
				id = listed.ID
			}
		}
	}
	for _, it := range v.items {
		if it.ID == id && id != "" {
			return it, nil
		}
	}
	return item{}, fmt.Errorf("no item %q in Bitwarden: it may have been renamed, moved or deleted (refresh the Sources pane)", c.Name)
}

// Provider reads one Bitwarden account. bw decrypts the whole vault in one
// call, so it is read once and kept in memory, values too, until the
// sources are refreshed.
type Provider struct {
	name    string // the account's, from the config; empty for bw's own
	dataDir string
	server  string // set in bw before signing in; empty leaves bw's
	// remember keeps the session key in the system's keyring, so the
	// next start needs no master password.
	remember bool
	run      func(ctx context.Context, env []string, args ...string) ([]byte, error)
	now      func() time.Time

	// recall asks the keyring for the session key, before the first bw
	// command: the vault's lists run two at once.
	recall sync.Once

	mu      sync.Mutex
	session string // from bw unlock; empty uses $BW_SESSION, if set
	vault   *vault
}

var (
	_ provider.Provider = (*Provider)(nil)
	_ provider.Locator  = (*Provider)(nil)
)

// New returns the provider for the account whose bw state is in dataDir
// (empty: bw's own), signing in at server (empty: the one bw is set to).
// remember keeps its session key between runs.
func New(name, dataDir, server string, remember bool) *Provider {
	return &Provider{name: name, dataDir: dataDir, server: strings.TrimSuffix(server, "/"), remember: remember, run: run, now: time.Now}
}

func run(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "bw", args...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return nil, errors.New("the Bitwarden CLI (bw) isn't installed")
	case errors.As(err, &exit):
		return nil, fmt.Errorf("bw %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return out, err
}

func (p *Provider) Kind() provider.Kind { return provider.KindBitwarden }

func (p *Provider) ID() string {
	if p.name == "" {
		return string(provider.KindBitwarden)
	}
	return string(provider.KindBitwarden) + ":" + p.name
}

func (p *Provider) Label() string {
	if p.name == "" {
		return string(provider.KindBitwarden)
	}
	return string(provider.KindBitwarden) + " · " + p.name
}

// env points bw at the account's state.
func (p *Provider) env() []string {
	if p.dataDir == "" {
		return nil
	}
	return []string{"BITWARDENCLI_APPDATA_DIR=" + p.dataDir}
}

// bw runs a bw command that must not prompt: locked, it fails instead of
// waiting for a password nobody can type. p.mu must be held.
func (p *Provider) bw(ctx context.Context, args ...string) ([]byte, error) {
	p.recall.Do(func() {
		if !p.remember {
			return
		}
		// No key, or no keyring to ask: the vault is locked, and says so.
		if key, err := keyring.Get(keyringService, p.ID()); err == nil {
			p.session = key
		}
	})
	env := p.env()
	if p.session != "" {
		// In the environment, not --session: arguments show in ps.
		env = append(env, "BW_SESSION="+p.session)
	}
	return p.run(ctx, env, append(args, "--nointeraction")...)
}

func (p *Provider) list(ctx context.Context, what string, into any) error {
	out, err := p.bw(ctx, "list", what)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, into); err != nil {
		return fmt.Errorf("bw list %s: %w", what, err)
	}
	return nil
}

// read loads the vault from bw's local copy. p.mu must be held.
func (p *Provider) read(ctx context.Context) error {
	var v vault
	var folderErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		folderErr = p.list(ctx, "folders", &v.folders)
	}()
	err := p.list(ctx, "items", &v.items)
	<-done
	if err := cmp.Or(err, folderErr); err != nil {
		return p.classify(ctx, err)
	}
	p.vault = &v
	return nil
}

// classify turns a failure into a *provider.AuthError when bw says the
// account is signed out or locked. Both sign-ins print the session key
// that unlocks the vault, which only this process keeps.
func (p *Provider) classify(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	out, statusErr := p.bw(ctx, "status")
	var status struct {
		Status string `json:"status"`
		Server string `json:"serverUrl"`
	}
	if statusErr != nil || json.Unmarshal(out, &status) != nil {
		return err
	}
	// bw only takes another server while signed out: the configured one,
	// or else the one picked when signing in.
	var choice *provider.Choice
	switch {
	case status.Status != "unauthenticated":
	case p.server == "":
		choice = p.serverChoice(status.Server)
	case p.server != status.Server:
		if _, err := p.bw(ctx, "config", "server", p.server); err != nil {
			return err
		}
	}
	login := map[string][]string{
		"unauthenticated": {"bw", "login", "--raw"},
		"locked":          {"bw", "unlock", "--raw"},
	}[status.Status]
	if login == nil {
		return err
	}
	auth := &provider.AuthError{Kind: provider.KindBitwarden, Login: login, Env: p.env(), Choice: choice, Err: err}
	if p.name != "" {
		auth.Account = p.Label()
	}
	auth.Output = func(key []byte) error {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.session = strings.TrimSpace(string(key))
		if !p.remember {
			return nil
		}
		if err := keyring.Set(keyringService, p.ID(), p.session); err != nil {
			return fmt.Errorf("the session key isn't remembered: %w", err)
		}
		return nil
	}
	return auth
}

const (
	serverUS = "https://vault.bitwarden.com"
	serverEU = "https://vault.bitwarden.eu"
)

// serverChoice asks where to sign in. current is the server bw is set to,
// empty for its default, the US cloud.
func (p *Provider) serverChoice(current string) *provider.Choice {
	c := &provider.Choice{Title: "Sign in to " + p.Label() + " at", Pick: p.setServer}
	if current != "" && current != serverUS && current != serverEU {
		c.Options = append(c.Options, provider.ChoiceOption{Key: "k", Label: current, Value: current})
	}
	c.Options = append(c.Options,
		provider.ChoiceOption{Key: "u", Label: "Bitwarden, US (bitwarden.com)", Value: serverUS},
		provider.ChoiceOption{Key: "e", Label: "Bitwarden, EU (bitwarden.eu)", Value: serverEU},
		provider.ChoiceOption{Key: "s", Label: "Self-hosted (Bitwarden or Vaultwarden)", Ask: "URL: "},
	)
	return c
}

func (p *Provider) setServer(ctx context.Context, server string) error {
	if !strings.Contains(server, "://") {
		server = "https://" + server
	}
	u, err := url.Parse(server)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("%q is not a server's URL", server)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err = p.bw(ctx, "config", "server", strings.TrimSuffix(server, "/"))
	return err
}

// loaded is the vault, read the first time it's asked for.
func (p *Provider) loaded(ctx context.Context) (*vault, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.vault == nil {
		if err := p.read(ctx); err != nil {
			return nil, err
		}
	}
	return p.vault, nil
}

// Sources lists the folders. The first time it reads bw's local copy as
// it is, to start fast; after that it is a refresh, and syncs first.
func (p *Provider) Sources(ctx context.Context) ([]provider.Source, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.vault != nil {
		if _, err := p.bw(ctx, "sync"); err != nil {
			return nil, p.classify(ctx, err)
		}
	}
	if err := p.read(ctx); err != nil {
		return nil, err
	}
	out := make([]provider.Source, 0, len(p.vault.folders))
	for _, f := range p.vault.folders {
		out = append(out, provider.Source{Kind: provider.KindBitwarden, ID: cmp.Or(f.ID, noFolder), Name: f.Name})
	}
	slices.SortStableFunc(out, func(a, b provider.Source) int {
		if a, b := a.ID == noFolder, b.ID == noFolder; a != b {
			if a {
				return 1
			}
			return -1
		}
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

func (p *Provider) Containers(ctx context.Context, src provider.Source) ([]provider.Container, error) {
	v, err := p.loaded(ctx)
	if err != nil {
		return nil, err
	}
	return v.containers(src), nil
}

func (p *Provider) Objects(ctx context.Context, c provider.Container, t provider.ObjectType) ([]provider.Object, error) {
	if t != provider.TypeSecret {
		return nil, provider.ErrUnsupported
	}
	v, err := p.loaded(ctx)
	if err != nil {
		return nil, err
	}
	it, err := v.item(c)
	if err != nil {
		return nil, err
	}
	c.ID = it.ID
	var out []provider.Object
	for _, f := range it.fields() {
		out = append(out, provider.Object{
			Container: c, Type: provider.TypeSecret,
			ID: c.ID + "/" + f.name, Name: f.name, Updated: it.Revised,
		})
	}
	return out, nil
}

func (p *Provider) Describe(ctx context.Context, o provider.Object) (provider.Object, error) {
	return o, ctx.Err()
}

func (p *Provider) Versions(context.Context, provider.Object) ([]provider.Object, error) {
	return nil, provider.ErrUnsupported
}

func (p *Provider) Value(ctx context.Context, o provider.Object) (provider.SecretValue, error) {
	v, err := p.loaded(ctx)
	if err != nil {
		return provider.SecretValue{}, err
	}
	it, err := v.item(o.Container)
	if err != nil {
		return provider.SecretValue{}, err
	}
	for _, f := range it.fields() {
		switch {
		case f.name != o.Name:
		case f.seed:
			if code, until, ok := totpCode(f.value, p.now()); ok {
				return provider.NewSecretValue([]byte(code)).Expiring(until), nil
			}
			return p.totp(ctx, it.ID)
		default:
			return provider.NewSecretValue([]byte(f.value)), nil
		}
	}
	return provider.SecretValue{}, fmt.Errorf("%s has no field %q", it.Name, o.Name)
}

// totp asks bw for the code of a seed that isn't standard TOTP.
func (p *Provider) totp(ctx context.Context, id string) (provider.SecretValue, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	code, err := p.bw(ctx, "get", "totp", id)
	if err != nil {
		return provider.SecretValue{}, p.classify(ctx, err)
	}
	return provider.NewSecretValue([]byte(strings.TrimSpace(string(code)))), nil
}

// Locate finds the folder a link names.
func (p *Provider) Locate(ctx context.Context, name string) (string, bool, error) {
	v, err := p.loaded(ctx)
	if err != nil {
		return "", false, err
	}
	for _, f := range v.folders {
		if strings.EqualFold(f.Name, name) {
			return cmp.Or(f.ID, noFolder), true, nil
		}
	}
	return "", false, nil
}
