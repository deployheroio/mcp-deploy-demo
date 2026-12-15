package main

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// The release marker must look like 2026.12.N: the "harmless check" the
// guide breaks on purpose to show that a failing test starts no rollout.
func TestReleaseMarker(t *testing.T) {
	if !regexp.MustCompile(`^\d{4}\.\d{2}\.\d+$`).MatchString(release()) {
		t.Fatalf("VERSION %q is not a release marker like 2026.12.1", release())
	}
}

func TestVersionEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/version", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), release()) {
		t.Fatalf("/version answered %d %q", rec.Code, rec.Body.String())
	}
}
