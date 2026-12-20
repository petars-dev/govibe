package config

import (
	"strings"
	"testing"
)

func TestSettingsPrecedence(t *testing.T) {
	s := Settings{String("shop.code", "SHOP_CODE", "001"), Int("shop.limit", "SHOP_LIMIT", 5), Bool("shop.open", "SHOP_OPEN", true), RequiredString("shop.token", "SHOP_TOKEN")}
	for _, key := range []string{"PORT", "SHOP_CODE", "SHOP_LIMIT", "SHOP_OPEN", "SHOP_TOKEN"} {
		t.Setenv(key, "")
	}
	const file = "server: {port: 9000}\nshop: {limit: 0, open: false, token: abc}"
	c, err := s.Resolve(strings.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Port != "9000" || c.String("shop.code") != "001" || c.String("shop.limit") != "0" || c.String("shop.open") != "false" {
		t.Fatal(c.raw)
	}
	t.Setenv("PORT", "8888")
	t.Setenv("SHOP_LIMIT", "42")
	t.Setenv("SHOP_TOKEN", "override")
	c, err = s.Resolve(strings.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	limit, _ := c.Get("shop.limit")
	if c.Server.Port != "8888" || limit != 42 || c.String("shop.token") != "override" {
		t.Fatal(c.raw)
	}
	if c, err = s.Resolve(nil); err != nil || c.String("shop.open") != "true" {
		t.Fatal(c.raw, err)
	}
}

func TestSettingsErrors(t *testing.T) {
	t.Setenv("SHOP_TOKEN", "")
	t.Setenv("SHOP_LIMIT", "")
	s := Settings{Int("shop.limit", "SHOP_LIMIT", 2), RequiredString("shop.token", "SHOP_TOKEN")}
	for input, want := range map[string]string{"": "shop.token", "server: {prot: 80}": "server.prot", "shop: {limit: bad}": "shop.limit", "shop: []": "shop", "shop: {token: a}\n---\nx: b": "document"} {
		if _, err := s.Resolve(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %s", input, err, want)
		}
	}
}
