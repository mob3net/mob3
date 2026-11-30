package profile

import (
	"path/filepath"
	"testing"
)

func TestDefaultPath(t *testing.T) {
	tests := []struct {
		name     string
		goos     string
		home     string
		xdgState string
		want     string
		ok       bool
	}{
		{
			name: "linux default",
			goos: "linux", home: "/home/u",
			want: "/home/u/.local/state/mob3/profile.bin", ok: true,
		},
		{
			name: "linux xdg absolute",
			goos: "linux", home: "/home/u", xdgState: "/state",
			want: "/state/mob3/profile.bin", ok: true,
		},
		{
			name: "linux xdg relative is ignored",
			goos: "linux", home: "/home/u", xdgState: "state",
			want: "/home/u/.local/state/mob3/profile.bin", ok: true,
		},
		{
			name: "darwin ignores xdg",
			goos: "darwin", home: "/Users/u", xdgState: "/state",
			want: "/Users/u/Library/Application Support/mob3/profile.bin", ok: true,
		},
		{name: "no home", goos: "linux"},
		{name: "relative home", goos: "linux", home: "home"},
		{name: "unsupported os", goos: "windows", home: `C:\Users\u`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := DefaultPath(tt.goos, tt.home, tt.xdgState)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Fatalf("path = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultPathIsClean(t *testing.T) {
	home := t.TempDir()
	got, ok := DefaultPath("linux", home, filepath.Join(home, "state"))
	if !ok {
		t.Fatal("expected a path")
	}
	if filepath.Clean(got) != got {
		t.Fatalf("path is not clean: %q", got)
	}
}
