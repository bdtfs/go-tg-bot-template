package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func root(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestEntrypointStaysThin(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root(t), "cmd", "bot", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(data), "\n") + 1; lines > 35 {
		t.Fatalf("cmd/bot/main.go has %d lines; move composition into internal/di", lines)
	}
	for _, forbidden := range []string{"internal/config", "internal/handler", "internal/pkg/clients", "log.Fatal"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("cmd/bot/main.go contains %q", forbidden)
		}
	}
}

func TestEveryHandlerHasTests(t *testing.T) {
	handlerRoot := filepath.Join(root(t), "internal", "handler")
	entries, err := os.ReadDir(handlerRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for _, name := range []string{"handler.go", "handler_test.go"} {
			if _, err := os.Stat(filepath.Join(handlerRoot, entry.Name(), name)); err != nil {
				t.Errorf("%s: missing %s", entry.Name(), name)
			}
		}
	}
}

func TestUseCasesDoNotImportTransport(t *testing.T) {
	useCases := filepath.Join(root(t), "internal", "pkg", "usecase")
	err := filepath.WalkDir(useCases, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			value := strings.Trim(spec.Path.Value, `"`)
			if value == "net/http" || strings.Contains(value, "telegram-bot-api") || strings.Contains(value, "/internal/handler") {
				t.Errorf("%s imports transport dependency %s", path, value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
