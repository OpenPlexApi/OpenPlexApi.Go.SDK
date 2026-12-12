package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func sourceDigest(root string) (string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil { return err }
		if entry.IsDir() { return nil }
		relative, err := filepath.Rel(root, path)
		if err != nil { return err }
		if (strings.HasSuffix(relative, ".go") && !strings.HasSuffix(relative, "_test.go")) || relative == "go.mod" || relative == "go.sum" || relative == "README.md" {
			paths = append(paths, relative)
		}
		return nil
	})
	if err != nil { return "", err }
	if len(paths) == 0 { return "", fmt.Errorf("no Go source or module inputs in %s", root) }
	sort.Strings(paths)
	digest := sha256.New()
	for _, relative := range paths {
		contents, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil { return "", err }
		if strings.HasSuffix(relative, ".go") {
			fileSet := token.NewFileSet()
			file, err := parser.ParseFile(fileSet, relative, contents, 0)
			if err != nil { return "", err }
			if relative == "configuration.go" {
				ast.Inspect(file, func(node ast.Node) bool {
					pair, ok := node.(*ast.KeyValueExpr)
					if !ok { return true }
					key, ok := pair.Key.(*ast.Ident)
					if !ok || key.Name != "UserAgent" { return true }
					value, ok := pair.Value.(*ast.BasicLit)
					if !ok || value.Kind != token.STRING { return true }
					text, err := strconv.Unquote(value.Value)
					if err == nil && strings.HasPrefix(text, "OpenAPI-Generator/") && strings.HasSuffix(text, "/go") {
						value.Value = strconv.Quote("OpenAPI-Generator/<package-version>/go")
					}
					return true
				})
			}
			var canonical bytes.Buffer
			if err := format.Node(&canonical, fileSet, file); err != nil { return "", err }
			contents = canonical.Bytes()
		}
		fmt.Fprintf(digest, "%s\x00%d\x00", filepath.ToSlash(relative), len(contents))
		digest.Write(contents)
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

func main() {
	if len(os.Args) != 2 { fmt.Fprintln(os.Stderr, "usage: meaningful-source <generated-module-dir>"); os.Exit(2) }
	digest, err := sourceDigest(os.Args[1])
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(digest)
}
