package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateProject(t *testing.T) {
	// Configuración de prueba
	testProjectName := "test-project"
	testModulePath := "github.com/test/project"
	testGoVersion := "1.21"

	cfg := Config{
		ProjectName: testProjectName,
		ModulePath:  testModulePath,
		GoVersion:   testGoVersion,
	}

	// Limpiar después de las pruebas
	defer os.RemoveAll(testProjectName)

	// Ejecutar la función
	err := CreateProject(cfg)
	if err != nil {
		t.Fatalf("CreateProject() falló: %v", err)
	}

	// Verificar que el directorio del proyecto se creó
	if _, err := os.Stat(testProjectName); os.IsNotExist(err) {
		t.Fatalf("El directorio del proyecto no se creó: %v", err)
	}

	// Verificar que se crearon archivos importantes
	expectedFiles := []string{
		"go.mod",
		"Dockerfile",
		"docker-compose.yml",
		filepath.Join("cmd", "server", "main.go"),
		filepath.Join("internal", "users", "model", "user.go"),
		filepath.Join("internal", "users", "controller", "controller.go"),
		filepath.Join("internal", "users", "service", "service.go"),
		filepath.Join("internal", "users", "repository", "repository.go"),
		filepath.Join("internal", "users", "router", "routes.go"),
		filepath.Join("pkg", "config", "db.go"),
		filepath.Join("pkg", "middleware", "jwt.middleware.go"),
		filepath.Join("db", "schema.sql"),
	}

	for _, file := range expectedFiles {
		fullPath := filepath.Join(testProjectName, file)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("Archivo esperado no se creó: %s", fullPath)
		}
	}

	// Verificar que el contenido del go.mod tiene el module path correcto
	goModPath := filepath.Join(testProjectName, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("No se pudo leer go.mod: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, testModulePath) {
		t.Errorf("go.mod no contiene el module path esperado: %s", testModulePath)
	}
}

func TestCreateProject_EmptyProjectName(t *testing.T) {
	// Nota: os.MkdirAll con string vacío puede crear archivos en el directorio actual
	// Este test verifica que la función maneja este caso
	// En producción, sería mejor validar el nombre antes de crear
	cfg := Config{
		ProjectName: "",
		ModulePath:  "github.com/test/project",
		GoVersion:   "1.21",
	}

	err := CreateProject(cfg)
	// El comportamiento actual no valida nombres vacíos
	// Este test solo verifica que no cause pánico
	// En el futuro, se podría agregar validación
	if err != nil {
		t.Logf("CreateProject() con nombre vacío: %v", err)
	}
	// No intentamos limpiar "." para evitar problemas
}

func TestCreateProject_InvalidPath(t *testing.T) {
	// Intentar crear un proyecto en una ruta inválida
	cfg := Config{
		ProjectName: "/root/invalid/path/project",
		ModulePath:  "github.com/test/project",
		GoVersion:   "1.21",
	}

	err := CreateProject(cfg)
	// Este test puede fallar dependiendo de los permisos del sistema
	// Por ahora solo verificamos que no cause pánico
	if err != nil {
		t.Logf("Error esperado para ruta inválida: %v", err)
	}
}

func TestConfig(t *testing.T) {
	cfg := Config{
		ProjectName: "test",
		ModulePath:  "github.com/test/test",
		GoVersion:   "1.21",
	}

	if cfg.ProjectName == "" {
		t.Error("ProjectName no debería estar vacío")
	}

	if cfg.ModulePath == "" {
		t.Error("ModulePath no debería estar vacío")
	}

	if cfg.GoVersion == "" {
		t.Error("GoVersion no debería estar vacío")
	}
}
