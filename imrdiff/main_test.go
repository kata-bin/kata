package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSampleAndRemoval(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size       int64
		difference int64 // -1 for identical content
		flag       string
		code       int
	}{
		{"empty", 0, -1, "--rmr", 0},
		{"full at threshold", 3 * window, window, "", 1},
		{"head", 6 * window, 0, "", 1},
		{"middle", 6 * window, 3 * window, "", 1},
		{"tail", 6 * window, 6*window - 1, "", 1},
		{"unsampled", 6 * window, window, "", 0},
		{"left gap before removal", 6 * window, window, "--rml", 1},
		{"right gap before removal", 3*window + 1, 2 * window, "--rmr", 1},
		{"remove left", 6 * window, -1, "--rml", 0},
		{"remove right", 6 * window, -1, "--rmr", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			left, right := filepath.Join(dir, "left"), filepath.Join(dir, "right")
			for _, path := range []string{left, right} {
				f, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := f.Truncate(tc.size); err != nil {
					t.Fatal(err)
				}
				if path == right && tc.difference >= 0 {
					if _, err := f.WriteAt([]byte{1}, tc.difference); err != nil {
						t.Fatal(err)
					}
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{left, right}
			if tc.flag != "" {
				args = append(args, tc.flag)
			}
			if code, err := run(args); err != nil || code != tc.code {
				t.Fatalf("run returned (%d, %v), want (%d, nil)", code, err, tc.code)
			}
			for flag, path := range map[string]string{"--rml": left, "--rmr": right} {
				_, err := os.Stat(path)
				wantRemoved := tc.code == 0 && tc.flag == flag
				if wantRemoved && !os.IsNotExist(err) || !wantRemoved && err != nil {
					t.Fatalf("stat %s: %v (want removed: %t)", path, err, wantRemoved)
				}
			}
		})
	}
}
