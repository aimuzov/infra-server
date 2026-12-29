package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func run(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).Output() }
func (Docker) Containers() ([]Container, error) {
	ids, err := run("docker", "ps", "-aq")
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(ids))
	if len(fields) == 0 {
		return []Container{}, nil
	}
	out, err := run("docker", append([]string{"inspect"}, fields...)...)
	if err != nil {
		return nil, err
	}
	var c []Container
	return c, json.Unmarshal(out, &c)
}
func (Docker) Image(ref string) (*Image, error) {
	cmd := exec.Command("docker", "image", "inspect", "--platform", "linux/amd64", "--format", "{{json .}}", ref)
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && strings.Contains(string(exit.Stderr), "No such image") {
			return nil, nil
		}
		return nil, err
	}
	var image Image
	return &image, json.Unmarshal(out, &image)
}
func (Docker) References() ([]string, error) {
	out, err := run("docker", "image", "ls", "--digests", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	scan := bufio.NewScanner(strings.NewReader(string(out)))
	for scan.Scan() {
		var row struct{ Repository, Digest, Tag string }
		if json.Unmarshal(scan.Bytes(), &row) != nil {
			continue
		}
		if row.Repository == "<none>" {
			continue
		}
		if shaRE.MatchString(row.Digest) {
			set[row.Repository+"@"+row.Digest] = true
		}
		if row.Tag != "<none>" {
			set[row.Repository+":"+row.Tag] = true
		}
	}
	result := []string{}
	for ref := range set {
		result = append(result, ref)
	}
	sort.Strings(result)
	return result, nil
}
func (Docker) Remove(ref string) error {
	cmd := exec.Command("docker", "image", "rm", ref)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func manifest(image *Image) (string, error) {
	if image == nil || !shaRE.MatchString(image.Descriptor.Digest) {
		return "", errors.New("Missing native image manifest")
	}
	return image.Descriptor.Digest, nil
}

type Retention struct {
	root   string
	docker DockerClient
}
