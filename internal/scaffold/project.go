package scaffold

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	scaffoldtemplates "github.com/g0p43r/goscaf/internal/templates"
)

const fxProvideMarker = "// goscaf:provide"

const (
	TemplateREST    = "rest"
	LayoutClean     = "clean"
	DefaultFeatures = "docker,taskfile"
)

const (
	FeatureDocker   = "docker"
	FeatureTaskfile = "taskfile"
	FeatureMakefile = "makefile"
	FeatureCI       = "ci"
)

var (
	projectNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	entityNamePattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

type ProjectOptions struct {
	Name     string
	Template string
	Layout   string
	Features string
	Force    bool
	RootDir  string
}

type projectData struct {
	Name         string
	ModulePath   string
	EntityName   string
	EntityPascal string
}

type fileTemplate struct {
	TemplatePath string
	OutputPath   string
}

func NewProject(opts ProjectOptions) error {
	opts = withDefaults(opts)
	if err := validateProjectOptions(opts); err != nil {
		return err
	}

	projectDir := filepath.Join(opts.RootDir, opts.Name)
	if info, err := os.Stat(projectDir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("project path %q already exists and is not a directory", projectDir)
		}
		empty, err := isDirEmpty(projectDir)
		if err != nil {
			return fmt.Errorf("check project directory contents: %w", err)
		}
		if !empty && !opts.Force {
			return fmt.Errorf("project directory %q is not empty; use --force to write into it", projectDir)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check project directory: %w", err)
	}

	dirs := cleanLayoutDirs(opts.Name)

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(projectDir, dir), 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}

	data := projectData{
		Name:       opts.Name,
		ModulePath: opts.Name,
	}

	features, err := parseFeatures(opts.Features)
	if err != nil {
		return err
	}

	for _, file := range restProjectFiles(features) {
		if err := writeRenderedFile(scaffoldtemplates.FS, projectDir, file, data, opts.Force); err != nil {
			return err
		}
	}

	return nil
}

type ComponentOptions struct {
	Kind    string
	Name    string
	RootDir string
	Force   bool
}

func AddComponent(opts ComponentOptions) error {
	if err := validateComponentOptions(opts); err != nil {
		return err
	}
	if err := validateProjectRoot(opts.RootDir); err != nil {
		return err
	}

	data := projectData{
		EntityName:   opts.Name,
		EntityPascal: pascalCase(opts.Name),
	}

	file := componentFile(opts.Kind)
	if err := writeRenderedFile(scaffoldtemplates.FS, opts.RootDir, file, data, opts.Force); err != nil {
		return err
	}
	if err := addProviderToModule(opts.RootDir, opts.Kind, data.EntityPascal); err != nil {
		return err
	}

	return nil
}

func withDefaults(opts ProjectOptions) ProjectOptions {
	if opts.Template == "" {
		opts.Template = TemplateREST
	}
	if opts.Layout == "" {
		opts.Layout = LayoutClean
	}
	if opts.Features == "" {
		opts.Features = DefaultFeatures
	}
	return opts
}

func cleanLayoutDirs(projectName string) []string {
	return []string{
		filepath.Join("cmd", projectName),
		filepath.Join("internal", "handler"),
		filepath.Join("internal", "service"),
		filepath.Join("internal", "repository"),
		"config",
		"pkg",
	}
}

func validateProjectOptions(opts ProjectOptions) error {
	if opts.Name == "" {
		return errors.New("project name is required")
	}
	if !projectNamePattern.MatchString(opts.Name) {
		return fmt.Errorf("invalid project name %q: use lowercase letters, digits and hyphens", opts.Name)
	}
	if opts.RootDir == "" {
		return errors.New("root directory is required")
	}
	if opts.Template != TemplateREST {
		return fmt.Errorf("unsupported template %q", opts.Template)
	}
	if opts.Layout != LayoutClean {
		return fmt.Errorf("unsupported layout %q", opts.Layout)
	}
	return nil
}

func validateComponentOptions(opts ComponentOptions) error {
	switch opts.Kind {
	case "handler", "service", "repository":
	default:
		return fmt.Errorf("unsupported component %q", opts.Kind)
	}
	if opts.Name == "" {
		return errors.New("entity name is required")
	}
	if !entityNamePattern.MatchString(opts.Name) {
		return fmt.Errorf("invalid entity name %q: use lowercase letters, digits and underscores", opts.Name)
	}
	if opts.RootDir == "" {
		return errors.New("root directory is required")
	}
	return nil
}

func validateProjectRoot(rootDir string) error {
	info, err := os.Stat(filepath.Join(rootDir, "go.mod"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("go.mod not found in %q; run add inside a Go project root", rootDir)
		}
		return fmt.Errorf("check go.mod: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("go.mod in %q is a directory", rootDir)
	}
	return nil
}

func isDirEmpty(path string) (bool, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

func parseFeatures(value string) (map[string]bool, error) {
	if value == "" {
		value = DefaultFeatures
	}

	features := make(map[string]bool)
	for _, rawFeature := range strings.Split(value, ",") {
		feature := strings.ToLower(strings.TrimSpace(rawFeature))
		if feature == "" {
			continue
		}
		switch feature {
		case FeatureDocker, FeatureTaskfile, FeatureMakefile, FeatureCI:
			features[feature] = true
		default:
			return nil, fmt.Errorf("unsupported feature %q", rawFeature)
		}
	}

	return features, nil
}

func writeRenderedFile(templatesFS embed.FS, projectDir string, file fileTemplate, data projectData, force bool) error {
	outputPath, err := renderString(file.OutputPath, data)
	if err != nil {
		return fmt.Errorf("render output path %s: %w", file.OutputPath, err)
	}

	content, err := templatesFS.ReadFile(file.TemplatePath)
	if err != nil {
		return fmt.Errorf("read template %s: %w", file.TemplatePath, err)
	}

	rendered, err := renderString(string(content), data)
	if err != nil {
		return fmt.Errorf("render template %s: %w", file.TemplatePath, err)
	}
	if filepath.Ext(outputPath) == ".go" {
		formatted, err := format.Source([]byte(rendered))
		if err != nil {
			return fmt.Errorf("format generated Go file %s: %w", outputPath, err)
		}
		rendered = string(formatted)
	}

	path := filepath.Join(projectDir, filepath.FromSlash(outputPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create parent directory for %s: %w", path, err)
	}
	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("file %q already exists; use --force to overwrite it", path)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check file %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(rendered), 0o644); err != nil {
		return fmt.Errorf("write file %s: %w", path, err)
	}

	return nil
}

func renderString(value string, data projectData) (string, error) {
	tpl, err := template.New("value").Parse(value)
	if err != nil {
		return "", err
	}

	var rendered bytes.Buffer
	if err := tpl.Execute(&rendered, data); err != nil {
		return "", err
	}

	return rendered.String(), nil
}

func pascalCase(value string) string {
	parts := strings.Split(value, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func addProviderToModule(rootDir string, kind string, entityPascal string) error {
	modulePath := filepath.Join(rootDir, "internal", kind, "fx.go")
	content, err := os.ReadFile(modulePath)
	if err != nil {
		return fmt.Errorf("read %s module: %w", kind, err)
	}

	provider := fmt.Sprintf("fx.Provide(New%s%s),", entityPascal, pascalCase(kind))
	if strings.Contains(string(content), provider) {
		return nil
	}
	if !strings.Contains(string(content), fxProvideMarker) {
		return fmt.Errorf("provider marker not found in %s", modulePath)
	}

	updated := strings.Replace(string(content), fxProvideMarker, provider+"\n\t\t"+fxProvideMarker, 1)
	formatted, err := format.Source([]byte(updated))
	if err != nil {
		return fmt.Errorf("format %s module: %w", kind, err)
	}
	if err := os.WriteFile(modulePath, formatted, 0o644); err != nil {
		return fmt.Errorf("write %s module: %w", kind, err)
	}

	return nil
}

func restProjectFiles(features map[string]bool) []fileTemplate {
	files := []fileTemplate{
		{
			TemplatePath: "rest/cmd/main.go.tmpl",
			OutputPath:   "cmd/{{ .Name }}/main.go",
		},
		{
			TemplatePath: "rest/go.mod.tmpl",
			OutputPath:   "go.mod",
		},
		{
			TemplatePath: "rest/gitignore.tmpl",
			OutputPath:   ".gitignore",
		},
		{
			TemplatePath: "rest/README.md.tmpl",
			OutputPath:   "README.md",
		},
		{
			TemplatePath: "rest/config/config.go.tmpl",
			OutputPath:   "config/config.go",
		},
		{
			TemplatePath: "rest/config/fx.go.tmpl",
			OutputPath:   "config/fx.go",
		},
		{
			TemplatePath: "rest/modules/handler/fx.go.tmpl",
			OutputPath:   "internal/handler/fx.go",
		},
		{
			TemplatePath: "rest/modules/service/fx.go.tmpl",
			OutputPath:   "internal/service/fx.go",
		},
		{
			TemplatePath: "rest/modules/repository/fx.go.tmpl",
			OutputPath:   "internal/repository/fx.go",
		},
	}

	if features[FeatureDocker] {
		files = append(files, fileTemplate{
			TemplatePath: "rest/features/Dockerfile.tmpl",
			OutputPath:   "Dockerfile",
		})
	}
	if features[FeatureTaskfile] {
		files = append(files, fileTemplate{
			TemplatePath: "rest/features/Taskfile.yml.tmpl",
			OutputPath:   "Taskfile.yml",
		})
	}
	if features[FeatureCI] {
		files = append(files, fileTemplate{
			TemplatePath: "rest/features/ci.yml.tmpl",
			OutputPath:   ".github/workflows/ci.yml",
		})
	}

	if features[FeatureMakefile] {
		files = append(files, fileTemplate{
			TemplatePath: "rest/features/Makefile.tmpl",
			OutputPath:   "Makefile",
		})
	}

	return files
}

func componentFile(kind string) fileTemplate {
	return fileTemplate{
		TemplatePath: fmt.Sprintf("rest/components/%s.go.tmpl", kind),
		OutputPath:   fmt.Sprintf("internal/%s/{{ .EntityName }}_%s.go", kind, kind),
	}
}
