package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContains(t *testing.T) {
	args := []string{"--install-deps", "--skip-checks"}
	if !contains(args, "--install-deps") {
		t.Fatalf("contains should return true for existing flag")
	}
	if contains(args, "--only-config") {
		t.Fatalf("contains should return false for missing flag")
	}
}

func TestNvimConfigDirUsesLocalAppData(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\Temp\LocalAppData`)
	t.Setenv("USERPROFILE", `C:\Users\Fallback`)

	got := nvimConfigDir()
	want := filepath.Join(`C:\Temp\LocalAppData`, "nvim")
	if got != want {
		t.Fatalf("unexpected config dir: got %q want %q", got, want)
	}
}

func TestNvimConfigDirFallsBackToUserProfile(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("USERPROFILE", `C:\Users\Ricardo`)

	got := nvimConfigDir()
	want := filepath.Join(`C:\Users\Ricardo`, "AppData", "Local", "nvim")
	if got != want {
		t.Fatalf("unexpected fallback config dir: got %q want %q", got, want)
	}
}

func TestWriteFileCreatesParentDirectory(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "lua", "config", "init.lua")
	content := "return {}"

	if err := writeFile(target, content); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed to read generated file: %v", err)
	}

	if string(data) != content {
		t.Fatalf("file content mismatch: got %q want %q", string(data), content)
	}
}

func TestCanWriteToDir(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "nested", "nvim")

	if err := canWriteToDir(target); err != nil {
		t.Fatalf("canWriteToDir returned error: %v", err)
	}
}
