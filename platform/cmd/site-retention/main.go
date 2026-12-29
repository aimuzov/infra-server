package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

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
	docker Docker
}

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
func lock(inherited int) (func(), error) {
	lockFile, err := os.OpenFile("/tmp/sites-deploy.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	fd := lockFile.Fd()
	if inherited > 0 {
		a, _ := lockFile.Stat()
		b, err := os.NewFile(uintptr(inherited), "lock").Stat()
		ast, aok := a.Sys().(*syscall.Stat_t)
		bst, bok := b.Sys().(*syscall.Stat_t)
		if err != nil || !aok || !bok || ast.Dev != bst.Dev || ast.Ino != bst.Ino {
			return nil, errors.New("Inherited descriptor is not the deployment lock")
		}
		fd = uintptr(inherited)
	}
	if err := syscall.Flock(int(fd), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	return func() {
		if inherited == 0 {
			lockFile.Close()
		}
	}, nil
}
func main() {
	args := os.Args[1:]
	lockFD := 0
	if len(args) >= 2 && args[0] == "--lock-fd" {
		fmt.Sscanf(args[1], "%d", &lockFD)
		args = args[2:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: site-retention [--lock-fd N] record|adopt|cleanup")
		os.Exit(2)
	}
	unlock, err := lock(lockFD)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer unlock()
	r := Retention{"/var/lib/site-deploy", Docker{}}
	switch args[0] {
	case "record":
		if len(args) < 4 {
			os.Exit(2)
		}
		err = r.register(args[1], args[3:], args[2])
	case "adopt":
		if len(args) < 2 {
			os.Exit(2)
		}
		cs, e := r.docker.Containers()
		if e != nil {
			err = e
			break
		}
		for _, project := range args[1:] {
			names := []string{}
			for _, c := range cs {
				if c.Config.Labels["com.docker.compose.project"] == project && registryRE.MatchString(c.Config.Image) {
					names = append(names, strings.TrimPrefix(c.Name, "/"))
				}
			}
			if len(names) == 0 {
				err = fmt.Errorf("No migrated containers for %s", project)
				break
			}
			if err = r.register(project, names, ""); err == nil {
				fmt.Println("Registered " + project)
			}
		}
	case "cleanup":
		dry := len(args) > 1 && args[1] == "--dry-run"
		err = r.cleanup(nil, dry)
	default:
		err = errors.New("unknown command")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
