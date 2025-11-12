# Guía Rápida de Testing

## Ejecutar Tests

```bash
# Todos los tests
make test

# Con cobertura
make test-coverage

# Modo verbose
make test-verbose

# Con race detector
make test-verbose  # Ya incluye -race
```

## Estructura de Tests

- `cmd/cmd_test.go` - Tests para los comandos CLI
- `internal/generator/generator_test.go` - Tests para el generador de proyectos

## Tests Disponibles

### Tests de Comandos
- `TestNewCmd` - Verifica que el comando new existe
- `TestNewCmd_Flags` - Verifica los flags del comando
- `TestNewCmd_Args` - Verifica la validación de argumentos
- `TestRootCmd` - Verifica el comando raíz
- `TestCommandStructure` - Verifica la estructura de comandos

### Tests del Generador
- `TestCreateProject` - Test principal de creación de proyecto
- `TestCreateProject_EmptyProjectName` - Manejo de nombres vacíos
- `TestCreateProject_InvalidPath` - Manejo de rutas inválidas
- `TestConfig` - Validación de configuración

## Agregar Nuevos Tests

1. Crea un archivo `*_test.go` en el mismo paquete
2. Usa la convención `TestNombreFuncion`
3. Ejecuta `make test` para verificar

## Cobertura de Código

```bash
make test-coverage
```

Esto genera:
- `coverage.out` - Archivo de cobertura en formato texto
- `coverage.html` - Reporte HTML visual (abre en el navegador)

## Ejemplo de Test

```go
func TestMiFuncion(t *testing.T) {
    // Arrange
    input := "test"
    
    // Act
    result := MiFuncion(input)
    
    // Assert
    if result != "expected" {
        t.Errorf("Esperaba %s, obtuve %s", "expected", result)
    }
}
```

