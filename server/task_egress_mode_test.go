package server

import (
	"strings"
	"testing"
)

func TestNormalizeTaskEgressMode(t *testing.T) {
	cases := map[string]string{
		"":              "",
		"inherit":       "",
		"POOL":          "pool",
		" pool ":        "pool",
		"direct":        "direct",
		"none":          "direct",
		"off":           "direct",
		"proxy":         "proxy",
		"  PROXY  ":     "proxy",
		"somethingelse": "",
	}
	for in, want := range cases {
		if got := normalizeTaskEgressMode(in); got != want {
			t.Errorf("normalizeTaskEgressMode(%q)=%q want %q", in, got, want)
		}
	}
}

func TestValidateTaskEgress(t *testing.T) {
	// proxy requires a valid address.
	if _, _, err := validateTaskEgress("proxy", ""); err == nil {
		t.Fatal("proxy without address should fail")
	}
	if _, _, err := validateTaskEgress("proxy", "not-a-url"); err == nil {
		t.Fatal("proxy with invalid address should fail")
	}
	mode, proxy, err := validateTaskEgress("proxy", "socks5://user:pass@127.0.0.1:1080")
	if err != nil {
		t.Fatalf("valid socks5 proxy rejected: %v", err)
	}
	if mode != "proxy" || proxy == "" {
		t.Fatalf("got mode=%q proxy=%q", mode, proxy)
	}

	// pool/direct/inherit ignore the proxy field.
	for _, in := range []string{"pool", "direct", "inherit", ""} {
		_, proxy, err := validateTaskEgress(in, "http://1.2.3.4:8080")
		if err != nil {
			t.Errorf("%q: unexpected error %v", in, err)
		}
		if proxy != "" {
			t.Errorf("%q: proxy should be cleared, got %q", in, proxy)
		}
	}
}

func TestMaskProxyForLog(t *testing.T) {
	if got := maskProxyForLog("socks5://user:secret@1.2.3.4:1080"); strings.Contains(got, "secret") {
		t.Fatalf("password leaked: %q", got)
	}
	if got := maskProxyForLog("http://1.2.3.4:8080"); got != "http://1.2.3.4:8080" {
		t.Fatalf("plain proxy altered: %q", got)
	}
	if got := maskProxyForLog(""); got != "" {
		t.Fatalf("empty should stay empty, got %q", got)
	}
}
