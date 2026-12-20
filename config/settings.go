package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Settings declares application keys. Paths are dotted YAML paths.
type Settings []Setting

// Setting binds a path to an environment variable and a typed fallback.
type Setting struct {
	path, env string
	fallback  any
	required  bool
}

func String(path, env, fallback string) Setting          { return Setting{path, env, fallback, false} }
func RequiredString(path, env string) Setting            { return Setting{path, env, "", true} }
func Bool(path, env string, fallback bool) Setting       { return Setting{path, env, fallback, false} }
func Int(path, env string, fallback int) Setting         { return Setting{path, env, fallback, false} }
func Float64(path, env string, fallback float64) Setting { return Setting{path, env, fallback, false} }

// Resolve applies literal YAML and then nonempty environment overrides.
// A nil reader selects defaults and environment only.
func (s Settings) Resolve(file io.Reader) (Config, error) {
	return s.resolve(file, true)
}

// Describe resolves settings for offline inspection without requiring credentials.
func (s Settings) Describe(file io.Reader) (Config, error) {
	return s.resolve(file, false)
}

func (s Settings) resolve(file io.Reader, require bool) (Config, error) {
	var tree map[string]any
	if err := yaml.Unmarshal(defaultsYAML, &tree); err != nil {
		return Config{}, err
	}
	var defs Settings
	frameworkSettings(tree, "", &defs)
	for _, d := range s {
		if d.env == "" || d.path == "" {
			return Config{}, fmt.Errorf("config: empty setting path or environment name")
		}
		m, key, err := parent(tree, d.path, true)
		if err != nil {
			return Config{}, err
		}
		if _, ok := m[key]; ok {
			return Config{}, fmt.Errorf("config: duplicate setting %s", d.path)
		}
		m[key] = d.fallback
	}
	if file != nil {
		dec := yaml.NewDecoder(file)
		var values map[string]any
		if err := dec.Decode(&values); err != nil && !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("config: %w", err)
		}
		if err := dec.Decode(new(any)); err != io.EOF {
			return Config{}, fmt.Errorf("config: expected one YAML document")
		}
		if err := overlay(tree, values, ""); err != nil {
			return Config{}, err
		}
	}
	for _, d := range append(defs, s...) {
		m, key, err := parent(tree, d.path, false)
		if err != nil {
			return Config{}, err
		}
		value := fmt.Sprint(m[key])
		if v := os.Getenv(d.env); v != "" {
			value = v
		}
		if require && d.required && value == "" {
			return Config{}, fmt.Errorf("config: missing %s (%s)", d.path, d.env)
		}
		switch d.fallback.(type) {
		case bool:
			m[key], err = strconv.ParseBool(value)
		case int:
			m[key], err = strconv.Atoi(value)
		case float64:
			m[key], err = strconv.ParseFloat(value, 64)
		default:
			m[key] = value
		}
		if err != nil {
			return Config{}, fmt.Errorf("config: %s (%s) requires %T", d.path, d.env, d.fallback)
		}
	}
	return fromTree(tree)
}

// The internal defaults file also supplies the legacy loader and graph manifest.
func frameworkSettings(tree map[string]any, prefix string, defs *Settings) {
	for k, v := range tree {
		if sub, ok := v.(map[string]any); ok {
			frameworkSettings(sub, prefix+k+".", defs)
			continue
		}
		name, def, _ := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(v.(string), "${"), "}"), ":")
		d := String(prefix+k, name, def)
		if def == "true" || def == "false" {
			d = Bool(prefix+k, name, def == "true")
		}
		tree[k] = d.fallback
		*defs = append(*defs, d)
	}
}

func parent(m map[string]any, path string, create bool) (map[string]any, string, error) {
	parts := strings.Split(path, ".")
	for i, k := range parts {
		if k == "" {
			break
		}
		if i == len(parts)-1 {
			return m, k, nil
		}
		if _, ok := m[k]; !ok && create {
			m[k] = map[string]any{}
		}
		var ok bool
		m, ok = m[k].(map[string]any)
		if !ok {
			break
		}
	}
	return nil, "", fmt.Errorf("config: invalid or conflicting path %q", path)
}

func overlay(dst, src map[string]any, prefix string) error {
	for k, v := range src {
		path := prefix + k
		old, ok := dst[k]
		if !ok {
			return fmt.Errorf("config: unknown setting %s", path)
		}
		if sub, ok := old.(map[string]any); ok {
			values, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("config: %s requires a mapping", path)
			}
			if err := overlay(sub, values, path+"."); err != nil {
				return err
			}
			continue
		}
		switch v.(type) {
		case string, int, int64, uint64, bool, float64:
			dst[k] = v
		default:
			return fmt.Errorf("config: %s requires a scalar", path)
		}
	}
	return nil
}
