package main

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		config map[string]any
		want   int
	}{
		{"valid", map[string]any{"services": map[string]any{"api": map[string]any{"mem_limit": "128M", "memswap_limit": "160M"}}}, 2},
		{"missing services", map[string]any{}, 1},
		{"unbounded", map[string]any{"services": map[string]any{"api": map[string]any{}}}, 2},
		{"swap below ram", map[string]any{"services": map[string]any{"api": map[string]any{"mem_limit": 1024.0, "memswap_limit": 512.0}}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := len(validate(tt.config)); got != tt.want {
				t.Fatalf("got %d errors, want %d", got, tt.want)
			}
		})
	}
}
