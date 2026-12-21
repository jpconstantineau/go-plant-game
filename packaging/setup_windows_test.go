package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstaller(t *testing.T) {
	dest := t.TempDir()
	src := t.TempDir()
	if err := install(src, dest, false, false); err == nil || !strings.Contains(err.Error(), "WebView2") {
		t.Fatal("no preflight")
	}
	file := filepath.Join(dest, "PlantFloor.exe")
	os.WriteFile(file, []byte("existing"), 0600)
	if install(src, dest, true, true) == nil || install(src, dest, false, true) == nil {
		t.Fatal("unowned directory")
	}
	if b, _ := os.ReadFile(file); string(b) != "existing" {
		t.Fatal("overwrote an unowned file")
	}
}
