package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type fakeDocker struct {
	containers []Container
	images     map[string]*Image
	refs       []string
	removed    []string
}

func (f *fakeDocker) Containers() ([]Container, error) { return f.containers, nil }
func (f *fakeDocker) Image(ref string) (*Image, error) { return f.images[ref], nil }
func (f *fakeDocker) References() ([]string, error)    { return f.refs, nil }
func (f *fakeDocker) Remove(ref string) error          { f.removed = append(f.removed, ref); return nil }

func TestRegisterAndCleanupWithDockerContract(t *testing.T) {
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	currentImage := "ghcr.io/aimuzov/example@" + digest
	staleRef := "ghcr.io/aimuzov/example:old"
	c := Container{Name: "/example-app", Image: "sha256:container", State: struct{ Running bool }{Running: true}}
	c.ImageManifestDescriptor.Digest = digest
	c.Config.Image = currentImage
	c.Config.Labels = map[string]string{"com.docker.compose.project": "example", "com.docker.compose.service": "app"}
	docker := &fakeDocker{containers: []Container{c}, images: map[string]*Image{staleRef: {ID: "sha256:stale", Descriptor: struct {
		Digest string `json:"digest"`
	}{Digest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}, refs: []string{staleRef}}
	retention := Retention{root: t.TempDir(), docker: docker}

	if err := retention.register("example", []string{"example-app"}, ""); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(retention.root, "example", "retention.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if config["version"] != float64(1) {
		t.Fatalf("unexpected config: %s", data)
	}
	if err := retention.cleanup(nil, false); err != nil {
		t.Fatal(err)
	}
	if len(docker.removed) != 1 || docker.removed[0] != staleRef {
		t.Fatalf("removed %v", docker.removed)
	}
}
