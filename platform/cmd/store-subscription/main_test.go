package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "subscription.env")
	err := store(strings.NewReader(`{"vpn_subscription_url":"https://example.test/sub?q='"}`), target)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	if !strings.Contains(string(data), "VPN_SUBSCRIPTION_URL=") || !strings.Contains(string(data), "example.test") {
		t.Fatalf("unexpected %q", data)
	}
	if os.FileMode(mustStat(t, target).Mode().Perm()) != 0600 {
		t.Fatal("wrong mode")
	}
}

func TestRejects(t *testing.T) {
	for _, input := range []string{`{}`, `{"vpn_subscription_url":"http://example.test"}`, `{"vpn_subscription_url":"https://user@example.test"}`} {
		if err := store(strings.NewReader(input), filepath.Join(t.TempDir(), "subscription.env")); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
}

func mustStat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}
