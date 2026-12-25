package templates

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindKind(t *testing.T) {
	if _, ok := FindKind("web"); !ok {
		t.Fatal("web kind not registered")
	}
	if _, ok := FindKind("cron"); ok {
		t.Fatal("cron kind should not be registered yet")
	}
}

func TestKindsHaveTemplates(t *testing.T) {
	for _, k := range Kinds() {
		info, err := fs.Stat(templateFS, k.Name)
		if err != nil || !info.IsDir() {
			t.Errorf("kind %q has no embedded template dir: %v", k.Name, err)
		}
	}
}

func TestCreateWeb(t *testing.T) {
	dir := t.TempDir()
	path, err := Create("web", Options{Project: "demo", Module: "account", GoModule: "example.com/demo", Dir: dir, NoTidy: true})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	want := filepath.Join(dir, "demo")
	if path != want {
		t.Fatalf("Create() path = %q, want %q", path, want)
	}

	files := []string{
		".dockerignore",
		".editorconfig",
		".gitignore",
		"Dockerfile",
		"docker-compose.yaml",
		"Makefile",
		"README.md",
		"go.mod",
		"api/docs/docs.go",
		"script/build-image.sh",
		"config/demo.yaml",
		"cmd/account/main.go",
		"internal/account/account.go",
		"internal/account/config/config.go",
		"internal/account/handler/.gitkeep",
		"internal/account/repo/repo.go",
		"internal/account/router/router.go",
		"internal/account/service/service.go",
		"internal/account/svc/servicecontext.go",
		"internal/pkg/middleware/header.go",
		"internal/pkg/middleware/logger.go",
		"internal/pkg/middleware/middleware.go",
		"internal/pkg/middleware/request_id.go",
		"internal/pkg/model/.gitkeep",
		"internal/pkg/response/response.go",
		"internal/pkg/xerr/code.go",
		"internal/pkg/xerr/error.go",
		"pkg/api/request/pagination.go",
		"pkg/api/account/v1/.gitkeep",
		"pkg/conf/conf.go",
		"pkg/db/db.go",
		"pkg/logger/logger.go",
	}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(want, f)); err != nil {
			t.Errorf("missing generated file %s: %v", f, err)
		}
	}

	walkErr := filepath.WalkDir(want, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, token := range []string{"{{", projectToken, moduleToken} {
			if strings.Contains(string(body), token) {
				t.Errorf("unresolved template placeholder %q in %s", token, p)
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}

	mod, err := os.ReadFile(filepath.Join(want, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mod), "module example.com/demo") {
		t.Errorf("go.mod missing module path: %s", mod)
	}

	mainSrc, err := os.ReadFile(filepath.Join(want, "cmd/account/main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSrc), `"example.com/demo/internal/account"`) {
		t.Errorf("main.go missing module import: %s", mainSrc)
	}

	cfg, err := os.ReadFile(filepath.Join(want, "config/demo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `name: "demo"`) || !strings.Contains(string(cfg), `dsn: "demo.db"`) {
		t.Errorf("config yaml should use project name: %s", cfg)
	}

	compose, err := os.ReadFile(filepath.Join(want, "docker-compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(compose), "demo:") || !strings.Contains(string(compose), "image: demo:1.0.0") {
		t.Errorf("compose should use project name: %s", compose)
	}

	mk, err := os.ReadFile(filepath.Join(want, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mk), "go build") || !strings.Contains(string(mk), "bin/$(MODULE) ./cmd/$(MODULE)") {
		t.Errorf("Makefile should build cmd/<module> into bin/<module>: %s", mk)
	}
	if !strings.Contains(string(mk), "MODULE := account") {
		t.Errorf("Makefile MODULE should be module name: %s", mk)
	}

	info, err := os.Stat(filepath.Join(want, "script/build-image.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf("script/build-image.sh is not executable: %v", info.Mode())
	}
}

func TestCreateDefaultModule(t *testing.T) {
	dir := t.TempDir()
	if _, err := Create("web", Options{Project: "demo", Dir: dir, NoTidy: true}); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	want := filepath.Join(dir, "demo")
	for _, f := range []string{"cmd/demo/main.go", "internal/demo/demo.go", "pkg/api/demo/v1/.gitkeep"} {
		if _, err := os.Stat(filepath.Join(want, f)); err != nil {
			t.Errorf("module name should default to project name, missing %s: %v", f, err)
		}
	}
	mod, err := os.ReadFile(filepath.Join(want, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mod), "module demo") {
		t.Errorf("go.mod missing default module path: %s", mod)
	}
}

func TestCreateRejectsInvalidName(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"", "Demo", "my-app", "1app", "my_app", "func", "main"} {
		if _, err := Create("web", Options{Project: name, Dir: dir, NoTidy: true}); err == nil {
			t.Errorf("Create(project=%q) expected error", name)
		}
		if name == "" {
			continue // 模块名为空表示用项目名，是合法输入
		}
		if _, err := Create("web", Options{Project: "demo", Module: name, Dir: dir, NoTidy: true}); err == nil {
			t.Errorf("Create(module=%q) expected error", name)
		}
	}
}

func TestCreateRejectsInvalidGoModule(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{"/demo", "demo/", "de mo", "demo\tx"} {
		if _, err := Create("web", Options{Project: "demo", GoModule: path, Dir: dir, NoTidy: true}); err == nil {
			t.Errorf("Create(go-module=%q) expected error", path)
		}
	}
}

func TestCreateRejectsUnknownKind(t *testing.T) {
	dir := t.TempDir()
	if _, err := Create("cron", Options{Project: "demo", Dir: dir, NoTidy: true}); err == nil {
		t.Fatal("expected error for unknown kind")
	}
}

func TestCreateRejectsExistingDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Create("web", Options{Project: "demo", Dir: dir, NoTidy: true}); err == nil {
		t.Fatal("expected error for existing target directory")
	}
}
