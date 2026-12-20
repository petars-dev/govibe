package codegraph

import (
	"context"
	"testing"
)

// The dynamic helpers are methods of the loaded config (rt.Config.Get, cfg.Unmarshal):
// reading a key that way is a use, so the key is not "declared but never read".
func TestConfigMethodReadsAreUses(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/mini\n\ngo 1.25\n")
	writeFile(t, root, "env.yml", `env: ${APP_ENV:local}
shop:
  currency: ${SHOP_CURRENCY:EUR}
  limits:
    max: 5
    min: 1
  other: x
unused:
  key: never read
`)
	writeFile(t, root, "config/config.go", `package config

// Config is the loaded configuration.
type Config struct {
	Env string `+"`yaml:\"env\"`"+`
}

// Get returns the value at a dotted path.
func (c Config) Get(path string) (any, bool) { return nil, false }

// Unmarshal decodes the subtree at a dotted path.
func (c Config) Unmarshal(path string, v any) error { return nil }
`)
	writeFile(t, root, "shop/shop.go", `package shop

import "example.com/mini/config"

// Runtime carries the configuration.
type Runtime struct{ Config config.Config }

// Currency reads one key through the runtime.
func Currency(rt *Runtime) any {
	v, _ := rt.Config.Get("shop.currency")
	return v
}

// Limits reads a whole group through a local config value.
func Limits(cfg config.Config) error {
	var l struct{ Max, Min int }
	return cfg.Unmarshal("shop.limits", &l)
}
`)

	h, _ := openStore(t)
	if _, err := New(h.QuadStore, Options{Root: root}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	m, err := Load(context.Background(), h.QuadStore)
	if err != nil {
		t.Fatal(err)
	}

	unused := map[string]bool{}
	for _, id := range byRule(m)["config.unused"] {
		unused[id] = true
	}
	if !unused["finding:config.unused:cfg:unused.key"] || !unused["finding:config.unused:cfg:shop.other"] {
		t.Errorf("keys nothing reads must still be reported: %v", unused)
	}
	for _, key := range []string{"shop.currency", "shop.limits.max", "shop.limits.min"} {
		if unused["finding:config.unused:cfg:"+key] {
			t.Errorf("%s is read through a config method and must not be reported unused", key)
		}
	}
	f := facts{storedLabel(t, h, "config")}
	for _, want := range [][2]string{
		{"func:shop.Currency", "cfg:shop.currency"},
		{"func:shop.Limits", "cfg:shop.limits.max"},
		{"func:shop.Limits", "cfg:shop.limits.min"},
		{"pkg:shop", "cfg:shop.currency"},
	} {
		if !f.has(want[0], "uses_config", iri(want[1])) {
			t.Errorf("missing %s uses_config %s", want[0], want[1])
		}
	}
}

// The struct `govibe make config` writes binds one section of env.yml (Load calls
// cfg.Unmarshal("<section>", &out)): its fields are keys below that section, not
// top-level ones, so reading them is neither undeclared nor leaves them unused.
func TestConfigStructBoundToSection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/mini\n\ngo 1.25\n")
	writeFile(t, root, "env.yml", `env: ${APP_ENV:local}
items_api:
  page_size: ${ITEMS_PAGE_SIZE:20}
  smtp:
    host: ${SMTP_HOST:localhost}
`)
	writeFile(t, root, "config/config.go", `package config

// Loaded is the loaded configuration.
type Loaded interface {
	Get(path string) (any, bool)
	Unmarshal(path string, v any) error
}

// Config is the "items_api" section of env.yml.
type Config struct {
	PageSize int `+"`yaml:\"page_size\"`"+`
	Smtp     struct {
		Host string `+"`yaml:\"host\"`"+`
	} `+"`yaml:\"smtp\"`"+`
}

// Load reads the section.
func Load(cfg Loaded) (Config, error) {
	var out Config
	if _, ok := cfg.Get("items_api"); !ok {
		return out, nil
	}
	err := cfg.Unmarshal("items_api", &out)
	return out, err
}
`)
	writeFile(t, root, "items/items.go", `package items

import "example.com/mini/config"

// PageSize reads a field of the section.
func PageSize(cfg config.Config) int { return cfg.PageSize }

// Host reads a nested field of the section.
func Host(cfg config.Config) string { return cfg.Smtp.Host }
`)

	h, _ := openStore(t)
	if _, err := New(h.QuadStore, Options{Root: root}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	m, err := Load(context.Background(), h.QuadStore)
	if err != nil {
		t.Fatal(err)
	}
	if got := byRule(m)["config.undeclared"]; len(got) != 0 {
		t.Errorf("fields of a section-bound struct reported undeclared: %v", got)
	}
	f := facts{storedLabel(t, h, "config")}
	for _, want := range [][2]string{
		{"func:items.PageSize", "cfg:items_api.page_size"},
		{"func:items.Host", "cfg:items_api.smtp.host"},
	} {
		if !f.has(want[0], "uses_config", iri(want[1])) {
			t.Errorf("missing %s uses_config %s", want[0], want[1])
		}
	}
	if got := f.one(t, "cfg:items_api.smtp.host", "field"); got != str("Config.Smtp.Host") {
		t.Errorf("items_api.smtp.host field = %v, want Config.Smtp.Host", got)
	}
}
