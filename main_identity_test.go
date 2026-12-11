package main

import (
	"net/http/httptest"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestIdentityFromPlatformOnOwnDomain(t *testing.T) {
	// On the customer's own domain the host says nothing about the app; the
	// platform's variables do.
	r := httptest.NewRequest("GET", "https://hello.globalnexttechnologies.tech/api/info", nil)
	p := platformIdentity(env(map[string]string{
		"GLBNXT_APP":          "hello",
		"GLBNXT_ORGANISATION": "qa-test-org",
		"GLBNXT_URL":          "https://hello.globalnexttechnologies.tech/",
	}))
	got := resolveIdentity(p, r)
	want := identity{"hello", "qa-test-org", "https://hello.globalnexttechnologies.tech"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestIdentityFromPlatformWinsOverHost(t *testing.T) {
	// GLBNXT_URL is the address people use, also when this visit came in on
	// the GLBNXT name.
	r := httptest.NewRequest("GET", "http://hello.qa-test-org.glbnxt.com/api/info", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	p := platformIdentity(env(map[string]string{
		"GLBNXT_APP":          "hello",
		"GLBNXT_ORGANISATION": "qa-test-org",
		"GLBNXT_URL":          "https://hello.globalnexttechnologies.tech",
	}))
	if got := resolveIdentity(p, r).Address; got != "https://hello.globalnexttechnologies.tech" {
		t.Fatalf("address %q", got)
	}
}

func TestIdentityFallsBackToHost(t *testing.T) {
	// Without the variables (locally, or on an older platform) the address is read.
	r := httptest.NewRequest("GET", "http://hello.acme.localtest.me:8080/api/info", nil)
	got := resolveIdentity(platformIdentity(env(nil)), r)
	want := identity{"hello", "acme", "http://hello.acme.localtest.me:8080"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestIdentityUnknownOnOtherNameWithoutVariables(t *testing.T) {
	r := httptest.NewRequest("GET", "https://example.eu/api/info", nil)
	got := resolveIdentity(platformIdentity(env(nil)), r)
	if got.Application != "" || got.Organisation != "" {
		t.Fatalf("got %+v, want empty name and organisation", got)
	}
}
