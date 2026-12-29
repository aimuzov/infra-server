package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

var version = "dev"

func positiveBytes(v any) (int64, bool) {
	switch value := v.(type) {
	case float64:
		if value > 0 && value == float64(int64(value)) {
			return int64(value), true
		}
	case string:
		var n int64
		if value == "" {
			return 0, false
		}
		for _, r := range value {
			if r < '0' || r > '9' {
				return 0, false
			}
			n = n*10 + int64(r-'0')
		}
		if n > 0 {
			return n, true
		}
	}
	return 0, false
}

func validate(config map[string]any) []string {
	raw, ok := config["services"].(map[string]any)
	if !ok || len(raw) == 0 {
		return []string{"production Compose must contain services"}
	}
	errors := []string{}
	for name, value := range raw {
		service, ok := value.(map[string]any)
		if !ok {
			errors = append(errors, fmt.Sprintf("%s: invalid service", name))
			continue
		}
		memory, memoryOK := positiveBytes(service["mem_limit"])
		total, totalOK := positiveBytes(service["memswap_limit"])
		if !memoryOK {
			errors = append(errors, fmt.Sprintf("%s: explicit positive mem_limit is required", name))
		}
		if !totalOK {
			errors = append(errors, fmt.Sprintf("%s: explicit positive memswap_limit is required", name))
		} else if memoryOK && total < memory {
			errors = append(errors, fmt.Sprintf("%s: memswap_limit must include the RAM budget", name))
		}
	}
	return errors
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("infra-server-check-memory-limits %s\n", version)
		return
	}
	data, err := io.ReadAll(os.Stdin)
	var config map[string]any
	if err != nil || json.Unmarshal(data, &config) != nil {
		fmt.Fprintln(os.Stderr, "invalid Compose JSON")
		os.Exit(1)
	}
	errors := validate(config)
	for _, message := range errors {
		fmt.Fprintln(os.Stderr, message)
	}
	if len(errors) > 0 {
		os.Exit(1)
	}
}
