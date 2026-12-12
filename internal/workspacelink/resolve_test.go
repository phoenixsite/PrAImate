package workspacelink

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "workspace")
	outside := filepath.Join(parent, "workspace-other")
	for _, dir := range []string{root, outside} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(root, "a b.go")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		target string
		want   Destination
	}{
		{"a%20b.go:3:2", Destination{Path: file, Line: 3, Column: 2}},
		{file, Destination{Path: file}},
		{".", Destination{Path: root, Directory: true}},
	} {
		t.Run(tc.target, func(t *testing.T) {
			got, err := Resolve(root, tc.target)
			want, canonicalErr := filepath.EvalSymlinks(tc.want.Path)
			if canonicalErr != nil {
				t.Fatal(canonicalErr)
			}
			tc.want.Path = want
			if err != nil || got != tc.want {
				t.Fatalf("got %+v (%v), want %+v", got, err, tc.want)
			}
		})
	}
	for _, target := range []string{"missing", "../workspace-other", outside, "file:///etc/passwd", "%2f%2fother/share", "%00"} {
		if _, err := Resolve(root, target); err == nil {
			t.Errorf("accepted %q", target)
		}
	}
	if _, err := Resolve("", file); err == nil {
		t.Error("accepted a link without a workspace")
	}
	t.Run("symlink outside workspace", func(t *testing.T) {
		if err := os.Symlink(outside, filepath.Join(root, "outside")); err != nil {
			t.Skipf("symlinks are unavailable: %v", err)
		}
		if _, err := Resolve(root, "outside"); err == nil {
			t.Fatal("accepted a symlink outside the workspace")
		}
	})
}
