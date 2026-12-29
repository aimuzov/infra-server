package main

import "regexp"

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)
var shaRE = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var stateRE = regexp.MustCompile(`^rollback\.[A-Za-z0-9]+$`)
var composeRE = regexp.MustCompile(`^deploy/[a-zA-Z0-9_.-]+\.yml$`)
var registryRE = regexp.MustCompile(`^(ghcr\.io/(?:aimuzov|lazyvimx)/[a-z0-9_.-]+)@(sha256:[0-9a-f]{64})$`)
var revisionRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

type Container struct {
	Name                    string
	Image                   string
	ImageManifestDescriptor struct {
		Digest string `json:"digest"`
	}
	Config struct {
		Image  string
		Labels map[string]string
	}
	State struct{ Running bool }
}
type Image struct {
	ID         string `json:"Id"`
	Descriptor struct {
		Digest string `json:"digest"`
	}
}
type Docker struct{}

type DockerClient interface {
	Containers() ([]Container, error)
	Image(string) (*Image, error)
	References() ([]string, error)
	Remove(string) error
}
