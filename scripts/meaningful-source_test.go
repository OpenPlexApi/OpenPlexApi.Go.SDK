package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionStampsDoNotChangeSemanticDigest(t *testing.T) {
	root := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil { t.Fatal(err) }
	}
	read := func() string {
		t.Helper()
		value, err := sourceDigest(root)
		if err != nil { t.Fatal(err) }
		return value
	}
	write("go.mod", "module example.test/sdk\ngo 1.24\n")
	write("configuration.go", "package sdk\n// API version: 0.3.0\nvar config = Config{UserAgent: \"OpenAPI-Generator/0.1.0/go\"}\n")
	write("client.go", "package sdk\nfunc Value() int { return 1 }\n")
	before := read()
	original, _ := os.ReadFile(filepath.Join(root, "configuration.go"))
	write("configuration.go", "package sdk\n// API version: 0.4.0\nvar config = Config{UserAgent: \"OpenAPI-Generator/0.2.0/go\"}\n")
	if got := read(); got != before { t.Fatalf("version-only change affected digest: %s != %s", got, before) }
	contents, _ := os.ReadFile(filepath.Join(root, "configuration.go"))
	if string(contents) == string(original) { t.Fatal("fixture did not change artifact source") }
	if string(contents) != "package sdk\n// API version: 0.4.0\nvar config = Config{UserAgent: \"OpenAPI-Generator/0.2.0/go\"}\n" { t.Fatal("fingerprinting rewrote generated source") }
	write("README.md", "release documentation version 99\n")
	if read() == before { t.Fatal("README change was lost from lifecycle fingerprint") }
	write("client.go", "package sdk\nfunc Value() int { return 2 }\n")
	if read() == before { t.Fatal("runtime change was lost") }
	write("client.go", "package sdk\nfunc Value() int { return 1 }\n")
	write("go.mod", "module example.test/sdk\ngo 1.25\n")
	if read() == before { t.Fatal("runtime requirement change was lost") }
	write("go.mod", "module example.test/sdk\ngo 1.24\n")
	write("configuration.go", "package sdk\nvar config = Config{UserAgent: \"Custom-Agent/0.2.0/go\"}\n")
	if read() == before { t.Fatal("custom user-agent change was lost") }
}

func TestInvalidSourceFailsClosed(t *testing.T) {
	root := t.TempDir()
	if _, err := sourceDigest(root); err == nil { t.Fatal("empty input accepted") }
	if err := os.WriteFile(filepath.Join(root, "broken.go"), []byte("not valid Go"), 0600); err != nil { t.Fatal(err) }
	if _, err := sourceDigest(root); err == nil { t.Fatal("invalid source accepted") }
}
