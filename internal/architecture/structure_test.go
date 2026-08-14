package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/bdtfs/go-tg-bot-template"

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve architecture test path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestRequiredStructure(t *testing.T) {
	root := moduleRoot(t)
	for _, path := range []string{
		".github/workflows/ci.yml",
		".golangci.yml",
		"cmd/bot/main.go",
		"internal/config",
		"internal/deps",
		"internal/di",
		"internal/model",
		"internal/handler",
		"internal/pkg/clients/telegram",
		"internal/pkg/usecase",
		"internal/runtime/telegram",
		"tests/integration",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Errorf("required path %s: %v", path, err)
		}
	}
	for _, forbidden := range []string{"internal/app", "internal/pkg/usecase/memory"} {
		if _, err := os.Stat(filepath.Join(root, forbidden)); err == nil {
			t.Errorf("forbidden compatibility path exists: %s", forbidden)
		}
	}
	files, err := filepath.Glob(filepath.Join(root, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("root-level Go files are forbidden: %v", files)
	}
}

func TestEntrypointStaysThin(t *testing.T) {
	path := filepath.Join(moduleRoot(t), "cmd", "bot", "main.go")
	file := parseFile(t, path)
	imports := importsOf(file)
	for _, imported := range imports {
		if strings.HasPrefix(imported, modulePath) && imported != modulePath+"/internal/di" {
			t.Errorf("cmd/bot may import only internal/di, got %s", imported)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(data), "\n") + 1; lines > 30 {
		t.Fatalf("cmd/bot/main.go has %d lines; keep signal handling and di.Run only", lines)
	}
	for _, forbidden := range []string{"slog.New", "slog.SetDefault", "internal/config", "internal/handler", "internal/pkg", "internal/runtime", "log.Fatal"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("cmd/bot/main.go contains %q", forbidden)
		}
	}
}

func TestDIContainsNoOperationFacade(t *testing.T) {
	diRoot := filepath.Join(moduleRoot(t), "internal", "di")
	walkGoFiles(t, diRoot, func(path string, file *ast.File) {
		for _, declaration := range file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !fn.Name.IsExported() {
				continue
			}
			t.Errorf("DI must compose only; exported method %s in %s is a compatibility facade", fn.Name.Name, path)
		}
	})
}

func TestTelegramSDKIsIsolatedInClient(t *testing.T) {
	root := moduleRoot(t)
	walkGoFiles(t, root, func(path string, file *ast.File) {
		if strings.Contains(path, string(filepath.Separator)+"internal"+string(filepath.Separator)+"pkg"+string(filepath.Separator)+"clients"+string(filepath.Separator)+"telegram"+string(filepath.Separator)) {
			return
		}
		for _, imported := range importsOf(file) {
			if strings.Contains(imported, "telegram-bot-api") {
				t.Errorf("Telegram SDK escaped client boundary: %s imports %s", path, imported)
			}
		}
	})
}

func TestTelegramClientDoesNotExposeSDK(t *testing.T) {
	clientRoot := filepath.Join(moduleRoot(t), "internal", "pkg", "clients", "telegram")
	walkGoFiles(t, clientRoot, func(path string, file *ast.File) {
		aliases := map[string]bool{}
		for _, spec := range file.Imports {
			if strings.Contains(strings.Trim(spec.Path.Value, `"`), "telegram-bot-api") {
				name := "tgbotapi"
				if spec.Name != nil {
					name = spec.Name.Name
				}
				aliases[name] = true
			}
		}
		for _, declaration := range file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			ast.Inspect(fn.Type, func(node ast.Node) bool {
				selector, ok := node.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				identifier, ok := selector.X.(*ast.Ident)
				if ok && aliases[identifier.Name] {
					t.Errorf("exported client function %s leaks Telegram SDK type in %s", fn.Name.Name, path)
				}
				return true
			})
		}
	})
}

func TestDependencyDirection(t *testing.T) {
	root := moduleRoot(t)
	checkImports(t, filepath.Join(root, "internal", "model"), []string{
		"net/http", "/internal/deps", "/internal/handler", "/internal/di", "/internal/pkg/", "/internal/runtime", "telegram-bot-api",
	})
	checkImports(t, filepath.Join(root, "internal", "pkg", "usecase"), []string{
		"net/http", "/internal/deps", "/internal/handler", "/internal/di", "/internal/pkg/clients", "/internal/runtime", "telegram-bot-api",
	})
	checkImports(t, filepath.Join(root, "internal", "pkg", "clients"), []string{
		"/internal/handler", "/internal/di", "/internal/pkg/usecase", "/internal/runtime",
	})
	checkImports(t, filepath.Join(root, "internal", "runtime"), []string{
		"net/http", "/internal/handler", "/internal/di", "/internal/pkg/clients", "/internal/pkg/usecase", "telegram-bot-api",
	})
}

func TestOnlyDIKnowsTheConcreteGraph(t *testing.T) {
	root := moduleRoot(t)
	diPath := string(filepath.Separator) + "internal" + string(filepath.Separator) + "di" + string(filepath.Separator)
	walkGoFiles(t, root, func(path string, file *ast.File) {
		if strings.Contains(path, diPath) {
			return
		}
		for _, imported := range importsOf(file) {
			for _, concrete := range []string{
				"/internal/handler/",
				"/internal/pkg/clients/",
				"/internal/pkg/usecase/",
				"/internal/runtime/",
			} {
				if strings.Contains(imported, concrete) {
					t.Errorf("only DI may know concrete graph packages: %s imports %s", path, imported)
				}
			}
		}
	})
}

func TestDomainHasNoTelegramPresentationSemantics(t *testing.T) {
	for _, root := range []string{
		filepath.Join(moduleRoot(t), "internal", "model"),
		filepath.Join(moduleRoot(t), "internal", "pkg", "usecase"),
	} {
		walkGoFiles(t, root, func(path string, file *ast.File) {
			ast.Inspect(file, func(node ast.Node) bool {
				switch value := node.(type) {
				case *ast.Ident:
					for _, forbidden := range []string{"ParseMode", "Acknowledgement", "Edit", "CallbackData"} {
						if value.Name == forbidden {
							t.Errorf("domain contains Telegram presentation identifier %s in %s", forbidden, path)
						}
					}
				case *ast.BasicLit:
					if value.Kind != token.STRING {
						return true
					}
					literal, err := strconv.Unquote(value.Value)
					if err != nil {
						return true
					}
					for _, forbidden := range []string{"<b>", "HTML", "cmd_", "callback_query"} {
						if strings.Contains(literal, forbidden) {
							t.Errorf("domain contains Telegram presentation literal %q in %s", forbidden, path)
						}
					}
				}
				return true
			})
		})
	}
}

func TestEveryHandlerOperationHasItsOwnTest(t *testing.T) {
	handlerRoot := filepath.Join(moduleRoot(t), "internal", "handler")
	entries, err := os.ReadDir(handlerRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			t.Errorf("handler root contains file %s; every operation needs a folder", entry.Name())
			continue
		}
		for _, name := range []string{"handler.go", "handler_test.go"} {
			if _, err := os.Stat(filepath.Join(handlerRoot, entry.Name(), name)); err != nil {
				t.Errorf("%s: missing %s", entry.Name(), name)
			}
		}
	}
}

func TestCriticalAdaptersHaveTests(t *testing.T) {
	root := moduleRoot(t)
	for _, path := range []string{
		"internal/config/config_test.go",
		"internal/di/run_test.go",
		"internal/pkg/clients/telegram/client_test.go",
		"internal/runtime/telegram/runtime_test.go",
		"tests/integration/telegram_int_test.go",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Errorf("required test %s: %v", path, err)
		}
	}
}

func checkImports(t *testing.T, root string, forbidden []string) {
	t.Helper()
	walkGoFiles(t, root, func(path string, file *ast.File) {
		for _, imported := range importsOf(file) {
			for _, denied := range forbidden {
				if imported == denied || strings.Contains(imported, denied) {
					t.Errorf("%s imports forbidden dependency %s", path, imported)
				}
			}
		}
	})
}

func walkGoFiles(t *testing.T, root string, visit func(string, *ast.File)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		visit(path, parseFile(t, path))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func parseFile(t *testing.T, path string) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func importsOf(file *ast.File) []string {
	imports := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		imports = append(imports, strings.Trim(spec.Path.Value, `"`))
	}
	return imports
}
