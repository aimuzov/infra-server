package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("infra-server-site-retention %s\n", version)
		return
	}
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
