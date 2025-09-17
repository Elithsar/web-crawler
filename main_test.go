package main

import (
	"os/exec"
	"testing"
)

func TestMainCLI(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantOut  string
		wantCode int
	}{
		{"no args", []string{}, "no website provided", 1},
		{"too many args", []string{"a", "b"}, "too many arguments provided", 1},
		{"one arg", []string{"https://wagslane.dev"}, "starting crawl of: https://wagslane.dev", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("go", append([]string{"run", "."}, tt.args...)...)
			out, err := cmd.CombinedOutput()
			output := string(out)
			if tt.wantOut != "" && !containsLine(output, tt.wantOut) {
				t.Errorf("expected output to contain %q, got %q", tt.wantOut, output)
			}
			if exitErr, ok := err.(*exec.ExitError); ok {
				if exitErr.ExitCode() != tt.wantCode {
					t.Errorf("expected exit code %d, got %d", tt.wantCode, exitErr.ExitCode())
				}
			} else if tt.wantCode != 0 && err == nil {
				t.Errorf("expected non-zero exit code, got 0")
			}
		})
	}
}

func containsLine(output, line string) bool {
	for _, l := range splitLines(output) {
		if l == line {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i, c := range s {
		if c == '\n' || c == '\r' {
			if start < i {
				lines = append(lines, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
