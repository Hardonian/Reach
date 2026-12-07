package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDemoPreservesInstalledPack(t *testing.T) {
	root := t.TempDir()
	t.Setenv("REACH_DATA_DIR", root)
	path := filepath.Join(root, "packs", "arcadeSafe.demo.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	// Invalid bytes must be rejected, not silently deleted and replaced.
	original := []byte(`{"metadata":{"name":"installed-artifact"},"provenance":"must-be-preserved"}`)
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runDemoFlow(context.Background(), root, &out, &errOut); code == 0 {
		t.Fatal("invalid installed pack accepted")
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, original) {
		t.Fatalf("installed pack overwritten: %s", actual)
	}
}

func TestDemoUnsignedFallbackRemainsDenied(t *testing.T) {
	root := t.TempDir()
	t.Setenv("REACH_DATA_DIR", root)
	t.Setenv("CI", "1")
	t.Setenv("REACH_POLICY_MODE", "enforce")
	t.Setenv("REACH_ALLOW_LEGACY_UNSIGNED_PACKS", "0")
	var out, errOut bytes.Buffer
	if code := runDemoFlow(context.Background(), root, &out, &errOut); code == 0 {
		t.Fatal("unsigned fallback accepted")
	}
	if !strings.Contains(errOut.String(), "invalid_signature") {
		t.Fatalf("unexpected denial: %s", &errOut)
	}
}
