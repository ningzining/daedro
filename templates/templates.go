// Package templates 内嵌各类型项目的骨架模板，并按模板生成项目目录。
package templates

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

// 每种类型的模板目录与 kinds 中注册的类型一一对应，新增类型时同步添加 embed 模式。
// 模板内的 go 源码一律带 .tmpl 后缀，避免被 go 工具扫到。
//
//go:embed all:web
var templateFS embed.FS

// Options 描述一次项目生成操作。
type Options struct {
	Project  string // 项目名：生成目录名、go module 路径默认值、配置文件、compose 服务名
	Module   string // 模块名：cmd/internal 下目录名、二进制名、构建目标；为空时使用 Project
	GoModule string // Go module 路径；为空时使用 Project
	Dir      string // 生成项目的父目录；为空时使用当前目录
	NoTidy   bool   // 跳过 go mod tidy
}

// 模板文件路径中的占位符。
const (
	projectToken = "__PROJECT__"
	moduleToken  = "__MODULE__"
)

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

type templateData struct {
	Project  string
	Module   string
	GoModule string
}

// Create 在 Options.Dir 下按 kind 对应的模板生成名为 Options.Project 的项目目录，返回项目绝对路径。
func Create(kind string, opts Options) (string, error) {
	if _, ok := FindKind(kind); !ok {
		return "", fmt.Errorf("unknown project kind %q", kind)
	}
	if opts.Module == "" {
		opts.Module = opts.Project
	}
	if opts.GoModule == "" {
		opts.GoModule = opts.Project
	}
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if err := opts.validate(); err != nil {
		return "", err
	}

	target, err := filepath.Abs(filepath.Join(opts.Dir, opts.Project))
	if err != nil {
		return "", fmt.Errorf("resolve target dir: %w", err)
	}
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("target directory already exists: %s", target)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("stat target dir: %w", err)
	}

	data := templateData{Project: opts.Project, Module: opts.Module, GoModule: opts.GoModule}
	if err := render(kind, data, target); err != nil {
		return "", err
	}
	if !opts.NoTidy {
		if err := tidy(target); err != nil {
			return target, err
		}
	}
	return target, nil
}

func (o Options) validate() error {
	if err := checkName("project name", o.Project); err != nil {
		return err
	}
	if err := checkName("module name", o.Module); err != nil {
		return err
	}
	if strings.ContainsAny(o.GoModule, " \t\n") || strings.HasPrefix(o.GoModule, "/") || strings.HasSuffix(o.GoModule, "/") {
		return fmt.Errorf("invalid go module path %q", o.GoModule)
	}
	return nil
}

// checkName 校验项目名/模块名：会作为目录名、包名和 import 路径的一部分。
func checkName(label, name string) error {
	if name == "" {
		return fmt.Errorf("invalid %s: must not be empty", label)
	}
	if !nameRe.MatchString(name) {
		return fmt.Errorf("invalid %s %q: must match %s", label, name, nameRe)
	}
	if token.IsKeyword(name) || name == "main" {
		return fmt.Errorf("invalid %s %q: reserved Go identifier", label, name)
	}
	return nil
}

func render(kind string, data templateData, target string) error {
	tokens := strings.NewReplacer(projectToken, data.Project, moduleToken, data.Module)
	return fs.WalkDir(templateFS, kind, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(p, kind+"/")
		body, err := templateFS.ReadFile(p)
		if err != nil {
			return err
		}
		tmpl, err := template.New(rel).Option("missingkey=error").Parse(string(body))
		if err != nil {
			return fmt.Errorf("parse template %s: %w", rel, err)
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return fmt.Errorf("render %s: %w", rel, err)
		}
		out := buf.Bytes()
		// .tmpl 后缀仅用于避免模板内容被 go 工具识别，输出时去掉。
		outRel := strings.TrimSuffix(rel, ".tmpl")
		if strings.HasSuffix(outRel, ".go") {
			formatted, err := format.Source(out)
			if err != nil {
				return fmt.Errorf("format %s: %w", rel, err)
			}
			out = formatted
		}
		outPath := filepath.Join(target, tokens.Replace(outRel))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(outRel, ".sh") {
			mode = 0o755
		}
		return os.WriteFile(outPath, out, mode)
	})
}

func tidy(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod tidy in %s: %w\n%s", dir, err, out)
	}
	return nil
}
