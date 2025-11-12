package generator

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed all:templates
var templatesFS embed.FS

type Config struct {
	ProjectName string
	ModulePath  string
	GoVersion   string
}

func CreateProject(cfg Config) error {
	if err := os.MkdirAll(cfg.ProjectName, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	return fs.WalkDir(templatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel("templates", path)

		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		destPath := strings.TrimSuffix(relPath, ".tpl")

		fullDestPath := filepath.Join(cfg.ProjectName, destPath)

		if d.IsDir() {
			return os.MkdirAll(fullDestPath, os.ModePerm)
		}

		tplContent, err := templatesFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", path, err)
		}

		destFile, err := os.Create(fullDestPath)
		if err != nil {
			return fmt.Errorf("failed to create dest file %s: %w", fullDestPath, err)
		}
		defer destFile.Close()

		tpl, err := template.New(path).Parse(string(tplContent))
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", path, err)
		}

		if err := tpl.Execute(destFile, cfg); err != nil {
			return fmt.Errorf("failed to execute template %s: %w", path, err)
		}

		return nil
	})
}
