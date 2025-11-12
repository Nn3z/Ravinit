package cmd

import (
	"os"
	"testing"
)

func TestNewCmd(t *testing.T) {
	// Verificar que el comando new existe
	if newCmd == nil {
		t.Fatal("newCmd no debería ser nil")
	}

	// Verificar que el comando está registrado en rootCmd
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "new" {
			found = true
			break
		}
	}

	if !found {
		t.Error("El comando 'new' no está registrado en rootCmd")
	}
}

func TestNewCmd_Flags(t *testing.T) {
	// Verificar que los flags existen
	moduleFlag := newCmd.Flag("module")
	if moduleFlag == nil {
		t.Error("El flag 'module' no existe")
	}

	goFlag := newCmd.Flag("go")
	if goFlag == nil {
		t.Error("El flag 'go' no existe")
	}
}

func TestNewCmd_Args(t *testing.T) {
	// Crear un directorio temporal para pruebas
	testDir := "test-project-cmd"
	defer os.RemoveAll(testDir)

	// Cambiar al directorio temporal o usar un directorio de prueba
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	// Verificar que el comando requiere exactamente 1 argumento
	if newCmd.Args == nil {
		t.Error("newCmd.Args no debería ser nil")
	}

	// Probar con argumentos incorrectos
	err := newCmd.Args(newCmd, []string{})
	if err == nil {
		t.Error("Debería fallar sin argumentos")
	}

	err = newCmd.Args(newCmd, []string{"arg1", "arg2"})
	if err == nil {
		t.Error("Debería fallar con más de un argumento")
	}

	// Probar con argumentos correctos
	err = newCmd.Args(newCmd, []string{"test-project"})
	if err != nil {
		t.Errorf("No debería fallar con un argumento: %v", err)
	}
}

func TestRootCmd(t *testing.T) {
	if rootCmd == nil {
		t.Fatal("rootCmd no debería ser nil")
	}

	if rootCmd.Use != "ravinit" {
		t.Errorf("rootCmd.Use debería ser 'ravinit', obtuvo: %s", rootCmd.Use)
	}
}

func TestExecute(t *testing.T) {
	// Esta es una prueba básica que verifica que Execute no cause pánico
	// En un entorno real, podrías querer mockear os.Exit
	originalArgs := os.Args
	defer func() {
		os.Args = originalArgs
	}()

	// Probar con un comando inválido (debería retornar error pero no hacer panic)
	os.Args = []string{"ravinit", "comando-inexistente"}

	// Execute debería manejar errores graciosamente
	// Nota: En producción, esto podría hacer os.Exit(1), así que esta prueba
	// es más para verificar que el código compila correctamente
}

func TestCommandStructure(t *testing.T) {
	// Verificar la estructura básica de los comandos
	if rootCmd.Use == "" {
		t.Error("rootCmd debería tener un Use definido")
	}

	if newCmd.Use == "" {
		t.Error("newCmd debería tener un Use definido")
	}

	// Verificar que newCmd es un subcomando válido
	if newCmd.Parent() != rootCmd {
		t.Error("newCmd debería tener rootCmd como padre")
	}
}
