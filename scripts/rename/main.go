// Command rename turns this template into a new project. Run once right after cloning:
//
//	go run ./scripts/rename <module-path>
//	go run ./scripts/rename github.com/acme/order-svc
//
// The Go module becomes <module-path>; every other "go-template-shrl" becomes the last path
// element (order-svc) and "go_template_shrl" becomes order_svc.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	oldName  = "go-template-shrl"
	oldSnake = "go_template_shrl"
)

var (
	validModule = regexp.MustCompile(`^[a-z0-9][a-z0-9._~/-]*[a-z0-9]$`)
	skipDirs    = map[string]bool{".git": true, "bin": true, "logs": true, "dist": true, "node_modules": true}
)

func main() {
	if len(os.Args) != 2 || !validModule.MatchString(os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/rename <module-path>  (lowercase, e.g. github.com/acme/order-svc)")
		os.Exit(2)
	}
	if err := run(".", os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "rename failed:", err)
		os.Exit(1)
	}
	fmt.Println("done. next: go mod tidy && go test ./...")
}

func run(root, module string) error {
	name := path.Base(module)
	snake := strings.ReplaceAll(name, "-", "_")

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] || filepath.ToSlash(p) == filepath.ToSlash(filepath.Join(root, "scripts", "rename")) {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 { // unreadable or binary
			return err
		}
		out := b
		switch {
		case d.Name() == "go.mod":
			out = bytes.Replace(out, []byte("module "+oldName), []byte("module "+module), 1)
		case strings.HasSuffix(p, ".go"):
			out = bytes.ReplaceAll(out, []byte(`"`+oldName+`/`), []byte(`"`+module+`/`))
		}
		out = bytes.ReplaceAll(out, []byte(oldName), []byte(name))
		out = bytes.ReplaceAll(out, []byte(oldSnake), []byte(snake))
		if bytes.Equal(out, b) {
			return nil
		}
		return os.WriteFile(p, out, 0o644)
	})
	if err != nil {
		return err
	}

	oldPostman := filepath.Join(root, "api", "postman", oldName+".postman_collection.json")
	if _, err := os.Stat(oldPostman); err == nil {
		return os.Rename(oldPostman, filepath.Join(root, "api", "postman", name+".postman_collection.json"))
	}
	return nil
}
