package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (r Retention) directory(project string) (string, error) {
	if !nameRE.MatchString(project) {
		return "", errors.New("Invalid project name")
	}
	path := filepath.Join(r.root, project)
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("Project state directory is a symlink")
	}
	return path, nil
}
func (r Retention) config(project string) (map[string]any, error) {
	dir, err := r.directory(project)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "retention.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c map[string]any
	if json.Unmarshal(data, &c) != nil {
		return nil, fmt.Errorf("Invalid retention configuration for %s", project)
	}
	if c["version"] != float64(1) {
		return nil, fmt.Errorf("Invalid retention configuration for %s", project)
	}
	return c, nil
}
func (r Retention) writeConfig(project string, c map[string]any) error {
	dir := filepath.Join(r.root, project)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".retention-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	tmp.Chmod(0600)
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err = enc.Encode(c); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, filepath.Join(dir, "retention.json"))
}
func (r Retention) current(project string, names []string) (map[string]Container, error) {
	containers, err := r.docker.Containers()
	if err != nil {
		return nil, err
	}
	byName := map[string]Container{}
	for _, c := range containers {
		byName[strings.TrimPrefix(c.Name, "/")] = c
	}
	selected := map[string]Container{}
	for _, name := range names {
		c, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("Missing container %s", name)
		}
		service := c.Config.Labels["com.docker.compose.service"]
		if c.Config.Labels["com.docker.compose.project"] != project || !nameRE.MatchString(service) || selected[service].Name != "" {
			return nil, fmt.Errorf("Unexpected Compose identity for %s", name)
		}
		if !shaRE.MatchString(c.ImageManifestDescriptor.Digest) {
			return nil, errors.New("Missing container image manifest")
		}
		selected[service] = c
	}
	return selected, nil
}
func revisionExists(project, revision, compose string) bool {
	for _, target := range []string{revision + "^{commit}", revision + ":" + compose} {
		if err := exec.Command("git", "-C", "/srv/"+project, "cat-file", "-e", target).Run(); err != nil {
			return false
		}
	}
	return true
}
