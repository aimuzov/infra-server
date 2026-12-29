package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

var version = "dev"

func shellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
func store(input io.Reader, target string) error {
	payload, err := io.ReadAll(io.LimitReader(input, 16385))
	if err != nil {
		return err
	}
	if len(payload) > 16384 {
		return errors.New("invalid subscription payload")
	}
	if strings.TrimSpace(string(payload)) == "" {
		return nil
	}
	var data struct {
		URL string `json:"vpn_subscription_url"`
	}
	if json.Unmarshal(payload, &data) != nil {
		return errors.New("invalid subscription payload")
	}
	parsed, err := url.Parse(data.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
		return errors.New("invalid subscription payload")
	}
	for _, r := range data.URL {
		if r < 32 {
			return errors.New("invalid subscription payload")
		}
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".subscription-")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0600); err == nil {
		_, err = fmt.Fprintln(f, "VPN_SUBSCRIPTION_URL="+shellQuote(data.URL))
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, target)
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("infra-server-store-subscription %s\n", version)
		return
	}
	target := filepath.Join(filepath.Dir(os.Args[0]), "subscription.env")
	if len(os.Args) == 2 {
		target = os.Args[1]
	}
	if err := store(os.Stdin, target); err != nil {
		fmt.Fprintln(os.Stderr, "vpn: could not save subscription secret")
		os.Exit(1)
	}
}
