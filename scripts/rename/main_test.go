package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module go-template-shrl\n")
	write("main.go", "import \"go-template-shrl/cmd\"\n")
	write(".env.example", "APP_NAME=go-template-shrl\nPOSTGRES_DB=go_template_shrl\n")
	write("api/postman/go-template-shrl.postman_collection.json", "{}")

	if err := run(root, "github.com/acme/order-svc"); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"go.mod":       "module github.com/acme/order-svc\n",
		"main.go":      "import \"github.com/acme/order-svc/cmd\"\n",
		".env.example": "APP_NAME=order-svc\nPOSTGRES_DB=order_svc\n",
		"api/postman/order-svc.postman_collection.json": "{}",
	}
	for rel, w := range want {
		got, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil || string(got) != w {
			t.Errorf("%s = %q (err %v), want %q", rel, got, err, w)
		}
	}
}
