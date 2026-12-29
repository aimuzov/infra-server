package main

import "testing"

func TestValidationPatterns(t *testing.T) {
	for _, value := range []string{"reabica", "foo.bar", "a-b"} {
		if !nameRE.MatchString(value) {
			t.Errorf("name %q rejected", value)
		}
	}
	for _, value := range []string{"../bad", "Upper"} {
		if nameRE.MatchString(value) {
			t.Errorf("name %q accepted", value)
		}
	}
	if !shaRE.MatchString("sha256:" + "aabbccdd" + "aabbccdd" + "aabbccdd" + "aabbccdd" + "aabbccdd" + "aabbccdd" + "aabbccdd" + "aabbccdd") {
		t.Fatal("digest rejected")
	}
	if !composeRE.MatchString("deploy/reabica.yml") {
		t.Fatal("compose path rejected")
	}
}

func TestDifferent(t *testing.T) {
	current := map[string]Container{"app": {ImageManifestDescriptor: struct {
		Digest string `json:"digest"`
	}{Digest: "sha256:" + "a" + "a" + "a" + "a"}}}
	images := map[string][2]string{"app": {"site-rollback/app:old", "sha256:bbbb"}}
	if !different(images, current) {
		t.Fatal("different images reported equal")
	}
}
