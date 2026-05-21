package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewProjectCreatesRESTStructure(t *testing.T) {
	root := t.TempDir()

	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		RootDir:  root,
	})
	if err != nil {
		t.Fatalf("NewProject() error = %v", err)
	}

	expectedDirs := []string{
		"cmd/auth-service",
		"internal/config",
		"internal/handler",
		"internal/service",
		"internal/repository",
		"pkg",
		"configs",
		"scripts",
		"test",
	}

	for _, dir := range expectedDirs {
		assertDir(t, filepath.Join(root, "auth-service", filepath.FromSlash(dir)))
	}

	expectedFiles := []string{
		"cmd/auth-service/main.go",
		".gitignore",
		"Dockerfile",
		"Taskfile.yml",
		"README.md",
		"go.mod",
	}

	for _, file := range expectedFiles {
		assertFile(t, filepath.Join(root, "auth-service", filepath.FromSlash(file)))
	}
}

func TestNewProjectAllowsExistingEmptyDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "auth-service"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		RootDir:  root,
	})
	if err != nil {
		t.Fatalf("NewProject() error = %v", err)
	}
}

func TestNewProjectRejectsExistingNonEmptyDirectoryWithoutForce(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "auth-service")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "README.md"), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		RootDir:  root,
	})
	if err == nil {
		t.Fatal("NewProject() error = nil, want error")
	}
}

func TestNewProjectForceAllowsExistingDirectory(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "auth-service")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "README.md"), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		Force:    true,
		RootDir:  root,
	})
	if err != nil {
		t.Fatalf("NewProject() error = %v", err)
	}

	assertFile(t, filepath.Join(projectDir, "cmd", "auth-service", "main.go"))
}

func TestNewProjectRejectsUnsupportedTemplate(t *testing.T) {
	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: "telegram",
		Layout:   LayoutClean,
		RootDir:  t.TempDir(),
	})
	if err == nil {
		t.Fatal("NewProject() error = nil, want error")
	}
}

func TestNewProjectCreatesSelectedFeatures(t *testing.T) {
	root := t.TempDir()

	err := NewProject(ProjectOptions{
		Name:     "my-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		Features: "docker,makefile,ci",
		RootDir:  root,
	})
	if err != nil {
		t.Fatalf("NewProject() error = %v", err)
	}

	projectDir := filepath.Join(root, "my-service")
	assertFile(t, filepath.Join(projectDir, "Dockerfile"))
	assertFile(t, filepath.Join(projectDir, "Taskfile.yml"))
	assertFile(t, filepath.Join(projectDir, ".github", "workflows", "ci.yml"))
}

func TestNewProjectRejectsUnsupportedLayout(t *testing.T) {
	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   "hexagonal",
		RootDir:  t.TempDir(),
	})
	if err == nil {
		t.Fatal("NewProject() error = nil, want error")
	}
}

func TestNewProjectRejectsUnsupportedFeature(t *testing.T) {
	err := NewProject(ProjectOptions{
		Name:     "auth-service",
		Template: TemplateREST,
		Layout:   LayoutClean,
		Features: "docker,k8s",
		RootDir:  t.TempDir(),
	})
	if err == nil {
		t.Fatal("NewProject() error = nil, want error")
	}
}

func TestAddComponentCreatesFiles(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "auth-service")
	if err := NewProject(ProjectOptions{
		Name:    "auth-service",
		RootDir: root,
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		kind string
		file string
	}{
		{kind: "handler", file: "internal/handler/user_handler.go"},
		{kind: "service", file: "internal/service/user_service.go"},
		{kind: "repository", file: "internal/repository/user_repository.go"},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			err := AddComponent(ComponentOptions{
				Kind:    tt.kind,
				Name:    "user",
				RootDir: projectDir,
			})
			if err != nil {
				t.Fatalf("AddComponent() error = %v", err)
			}

			assertFile(t, filepath.Join(projectDir, filepath.FromSlash(tt.file)))
		})
	}
}

func TestAddComponentRejectsExistingFileWithoutForce(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "auth-service")
	if err := NewProject(ProjectOptions{
		Name:    "auth-service",
		RootDir: root,
	}); err != nil {
		t.Fatal(err)
	}

	opts := ComponentOptions{
		Kind:    "handler",
		Name:    "user",
		RootDir: projectDir,
	}
	if err := AddComponent(opts); err != nil {
		t.Fatal(err)
	}
	if err := AddComponent(opts); err == nil {
		t.Fatal("AddComponent() error = nil, want error")
	}
}

func TestAddComponentForceOverwritesExistingFile(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "auth-service")
	if err := NewProject(ProjectOptions{
		Name:    "auth-service",
		RootDir: root,
	}); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(projectDir, "internal", "handler", "user_handler.go")
	if err := os.WriteFile(file, []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := AddComponent(ComponentOptions{
		Kind:    "handler",
		Name:    "user",
		RootDir: projectDir,
		Force:   true,
	})
	if err != nil {
		t.Fatalf("AddComponent() error = %v", err)
	}

	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) == "custom" {
		t.Fatal("expected file to be overwritten")
	}
}

func TestAddComponentRejectsInvalidEntityName(t *testing.T) {
	err := AddComponent(ComponentOptions{
		Kind:    "handler",
		Name:    "User",
		RootDir: t.TempDir(),
	})
	if err == nil {
		t.Fatal("AddComponent() error = nil, want error")
	}
}

func TestAddComponentRejectsMissingProjectRoot(t *testing.T) {
	err := AddComponent(ComponentOptions{
		Kind:    "handler",
		Name:    "user",
		RootDir: t.TempDir(),
	})
	if err == nil {
		t.Fatal("AddComponent() error = nil, want error")
	}
}

func assertDir(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected directory %s: %v", path, err)
	}
	if !info.IsDir() {
		t.Fatalf("expected %s to be directory", path)
	}
}

func assertFile(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected file %s: %v", path, err)
	}
	if info.IsDir() {
		t.Fatalf("expected %s to be file", path)
	}
}
