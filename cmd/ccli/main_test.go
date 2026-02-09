package main

import (
	"testing"
)

func TestCheckVerboseFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"no flags", []string{"page", "list"}, false},
		{"short verbose", []string{"-v", "page", "list"}, true},
		{"long verbose", []string{"--verbose", "page", "list"}, true},
		{"verbose after command", []string{"page", "-v", "list"}, false},
		{"empty args", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkVerboseFlag(tt.args)
			if got != tt.want {
				t.Errorf("checkVerboseFlag(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

