package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func (r Retention) state(project, path string, current map[string]Container) (map[string][2]string, bool) {
	dir, err := r.directory(project)
	if err != nil {
		return nil, false
	}
	parent := filepath.Dir(path)
	info, err := os.Lstat(path)
	if err != nil || parent != dir || !stateRE.MatchString(filepath.Base(path)) || info.Mode()&os.ModeSymlink != 0 {
		return nil, false
	}
	read := func(n string) (string, bool) {
		b, e := os.ReadFile(filepath.Join(path, n))
		return strings.TrimSpace(string(b)), e == nil
	}
	revision, ok := read("revision")
	if !ok {
		return nil, false
	}
	compose, ok := read("compose")
	if !ok || !revisionRE.MatchString(revision) || !composeRE.MatchString(compose) || !revisionExists(project, revision, compose) {
		return nil, false
	}
	lines, err := os.ReadFile(filepath.Join(path, "images.yml"))
	if err != nil {
		return nil, false
	}
	parts := strings.Split(strings.TrimSuffix(string(lines), "\n"), "\n")
	if len(parts) != 1+2*len(current) || parts[0] != "services:" {
		return nil, false
	}
	images := map[string][2]string{}
	for i := 1; i < len(parts); i += 2 {
		m := regexp.MustCompile(`^  ([a-z0-9_.-]+):$`).FindStringSubmatch(parts[i])
		n := regexp.MustCompile(`^    image: (\S+)$`).FindStringSubmatch(parts[i+1])
		if len(m) != 2 || len(n) != 2 {
			return nil, false
		}
		service, ref := m[1], n[1]
		c, ok := current[service]
		if !ok || images[service][0] != "" {
			return nil, false
		}
		prefix := "site-rollback/" + strings.TrimPrefix(c.Name, "/") + ":"
		if !strings.HasPrefix(ref, prefix) {
			return nil, false
		}
		expected := "sha256:" + strings.TrimPrefix(ref, prefix)
		if !shaRE.MatchString(expected) {
			return nil, false
		}
		image, e := r.docker.Image(ref)
		if e != nil || image == nil {
			return nil, false
		}
		got, e := manifest(image)
		if e != nil || got != expected {
			return nil, false
		}
		images[service] = [2]string{ref, expected}
	}
	return images, true
}
func different(images map[string][2]string, current map[string]Container) bool {
	for service, img := range images {
		if img[1] != current[service].ImageManifestDescriptor.Digest {
			return true
		}
	}
	return false
}
func (r Retention) register(project string, names []string, state string) error {
	current, err := r.current(project, names)
	if err != nil {
		return err
	}
	repos := map[string]bool{}
	for _, c := range current {
		m := registryRE.FindStringSubmatch(c.Config.Labels["com.docker.compose.image"])
		if len(m) == 0 {
			m = registryRE.FindStringSubmatch(c.Config.Image)
		}
		if len(m) == 0 || !c.State.Running {
			return errors.New("Expected a running GHCR container")
		}
		repos[m[1]] = true
	}
	old, _ := r.config(project)
	if old != nil {
		if list, ok := old["repositories"].([]any); ok {
			for _, v := range list {
				repos[v.(string)] = true
			}
		}
	}
	previous := ""
	if state != "" {
		images, ok := r.state(project, state, current)
		if !ok {
			return errors.New("New rollback state is incomplete")
		}
		if different(images, current) {
			previous = filepath.Base(state)
		}
	}
	if previous == "" && old != nil {
		if p, ok := old["previous"].(string); ok && p != "" {
			images, valid := r.state(project, filepath.Join(r.root, project, p), current)
			if !valid {
				return errors.New("Saved rollback state is unavailable")
			}
			if different(images, current) {
				previous = p
			}
		}
	}
	if previous == "" {
		dir, _ := r.directory(project)
		entries, _ := os.ReadDir(dir)
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() > entries[j].Name() })
		for _, e := range entries {
			if !stateRE.MatchString(e.Name()) {
				continue
			}
			images, valid := r.state(project, filepath.Join(dir, e.Name()), current)
			if valid && different(images, current) {
				previous = e.Name()
				break
			}
		}
	}
	repoList := []string{}
	for v := range repos {
		repoList = append(repoList, v)
	}
	sort.Strings(repoList)
	containerList := append([]string{}, names...)
	sort.Strings(containerList)
	return r.writeConfig(project, map[string]any{"version": 1, "containers": containerList, "repositories": repoList, "previous": func() any {
		if previous == "" {
			return nil
		}
		return previous
	}()})
}
func (r Retention) cleanup(projects []string, dry bool) error {
	containers, err := r.docker.Containers()
	if err != nil {
		return err
	}
	protected := map[string]bool{}
	protectedRepos := map[string]bool{}
	for _, c := range containers {
		protected[c.Image] = true
		protected[c.Config.Image] = true
		protected[c.ImageManifestDescriptor.Digest] = true
	}
	configs := map[string]map[string]any{}
	entries, _ := os.ReadDir(r.root)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		project := entry.Name()
		cfg, err := r.config(project)
		if err != nil {
			return err
		}
		if cfg == nil {
			continue
		}
		list := []string{}
		for _, v := range cfg["containers"].([]any) {
			list = append(list, v.(string))
		}
		current, err := r.current(project, list)
		if err != nil {
			for _, v := range cfg["repositories"].([]any) {
				protectedRepos[v.(string)] = true
			}
			for _, n := range list {
				protectedRepos["site-rollback/"+n] = true
			}
			fmt.Printf("Keeping unavailable project %s: %v\n", project, err)
			continue
		}
		if p, ok := cfg["previous"].(string); ok && p != "" {
			images, valid := r.state(project, filepath.Join(r.root, project, p), current)
			if !valid {
				return fmt.Errorf("Saved rollback state is unavailable for %s", project)
			}
			for _, img := range images {
				protected[img[0]] = true
				protected[img[1]] = true
			}
		}
		configs[project] = cfg
	}
	selected := map[string]bool{}
	if len(projects) == 0 {
		for p := range configs {
			selected[p] = true
		}
	} else {
		for _, p := range projects {
			selected[p] = true
			if configs[p] == nil {
				return errors.New("Project is not registered for image retention")
			}
		}
	}
	repos := map[string]bool{}
	for p := range selected {
		cfg := configs[p]
		for _, v := range cfg["repositories"].([]any) {
			repos[v.(string)] = true
		}
		for _, v := range cfg["containers"].([]any) {
			repos["site-rollback/"+v.(string)] = true
		}
	}
	refs, err := r.docker.References()
	if err != nil {
		return err
	}
	for _, ref := range refs {
		repository := ref
		if at := strings.LastIndex(repository, "@"); at >= 0 {
			repository = repository[:at]
		} else if colon := strings.LastIndex(repository, ":"); colon >= 0 {
			repository = repository[:colon]
		}
		if !repos[repository] || protectedRepos[repository] || protected[ref] {
			continue
		}
		image, err := r.docker.Image(ref)
		if err != nil || image == nil {
			continue
		}
		if protected[image.ID] || protected[image.Descriptor.Digest] {
			continue
		}
		if dry {
			fmt.Println("Would remove image " + ref)
		} else {
			fmt.Println("Removing image " + ref)
			if err := r.docker.Remove(ref); err != nil {
				return err
			}
		}
	}
	for p := range selected {
		cfg := configs[p]
		keep, _ := cfg["previous"].(string)
		dir := filepath.Join(r.root, p)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !stateRE.MatchString(e.Name()) || e.Name() == keep {
				continue
			}
			path := filepath.Join(dir, e.Name())
			info, err := os.Lstat(path)
			if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				continue
			}
			if dry {
				fmt.Println("Would remove state " + path)
			} else {
				fmt.Println("Removing state " + path)
				if err := os.RemoveAll(path); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
