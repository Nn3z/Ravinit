# ravinit

Un generador de proyectos CLI para crear aplicaciones backend en Go con Fiber, PostgreSQL, Docker y otras dependencias.

## 🚀 Características

- Genera estructura de proyecto completa para aplicaciones Go backend
- Incluye configuración de Docker y Docker Compose
- Estructura de capas (controller, service, repository)
- Configuración de base de datos PostgreSQL
- Middleware JWT incluido
- Plantillas listas para usar

## 📦 Instalación

### Desde el código fuente

```bash
# Clonar el repositorio
git clone https://github.com/tu-usuario/ravinit.git
cd ravinit

# Instalar
make install

# O manualmente
go install ./...
```

### Desde releases (cuando esté disponible)

```bash
# Descargar el binario para tu sistema desde GitHub Releases
# Ejemplo para Linux AMD64:
wget https://github.com/tu-usuario/ravinit/releases/latest/download/ravinit_Linux_x86_64.tar.gz
tar -xzf ravinit_Linux_x86_64.tar.gz
sudo mv ravinit /usr/local/bin/
```

## 🎯 Uso

```bash
# Crear un nuevo proyecto
ravinit new mi-proyecto

# Especificar el módule path
ravinit new mi-proyecto --module github.com/mi-usuario/mi-proyecto

# Especificar la versión de Go
ravinit new mi-proyecto --go 1.21

# Ver ayuda
ravinit --help
ravinit new --help
```

## 🧪 Pruebas (Testing)

### Ejecutar todos los tests

```bash
# Usando make
make test

# O directamente con go
go test ./...
```

### Ejecutar tests con cobertura

```bash
# Genera un reporte de cobertura HTML
make test-coverage

# Abre coverage.html en tu navegador para ver el reporte
```

### Ejecutar tests en modo verbose

```bash
make test-verbose
```

### Ejecutar benchmarks

```bash
make test-benchmark
```

### Ejecutar tests de un paquete específico

```bash
# Tests del generador
go test ./internal/generator/...

# Tests de los comandos
go test ./cmd/...
```

### Ejecutar tests con race detector

```bash
go test -race ./...
```

## 📋 Verificación de Código

### Ejecutar todas las verificaciones

```bash
make check
```

Este comando ejecuta:
- `go fmt` - Formatea el código
- `go vet` - Analiza el código
- Tests
- Linter (golangci-lint)

### Comandos individuales

```bash
# Formatear código
make format

# Ejecutar go vet
make vet

# Ejecutar linter
make lint
```

## 🔨 Desarrollo

### Compilar

```bash
# Compilar el binario
make build

# El binario se genera en ./bin/ravinit
```

### Ejecutar en modo desarrollo

```bash
# Si tienes air instalado (hot reload)
make dev

# O compilar y ejecutar manualmente
make run
```

### Gestión de dependencias

```bash
# Descargar dependencias
make deps

# Actualizar dependencias
make deps-update
```

## 📤 Compartir y Distribuir

### 1. Compartir el código fuente

#### Opción A: GitHub (Recomendado)

```bash
# Crear un repositorio en GitHub
# Luego:
git init
git add .
git commit -m "Initial commit"
git remote add origin https://github.com/tu-usuario/ravinit.git
git push -u origin main
```

#### Opción B: GitLab, Bitbucket, etc.

Similar a GitHub, solo cambia la URL del remote.

### 2. Crear releases con GoReleaser

#### Configuración inicial

1. **Instalar GoReleaser** (si no lo tienes):
```bash
go install github.com/goreleaser/goreleaser@latest
```

2. **Configurar GitHub Token**:
```bash
export GITHUB_TOKEN=tu_token_de_github
```

3. **Editar `.goreleaser.yml`**:
   - Cambiar `owner: tu-usuario` por tu usuario de GitHub
   - Cambiar `homepage`, `maintainer`, etc. con tu información

#### Crear un snapshot (para pruebas)

```bash
# Crear un snapshot local para probar
make release-snapshot

# Los binarios se generan en ./dist/
```

#### Crear un release oficial

1. **Crear un tag de Git**:
```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

2. **Crear el release**:
```bash
make release

# O manualmente
goreleaser release --clean
```

Esto creará:
- Binarios para Linux, macOS y Windows
- Archivos comprimidos (tar.gz, zip)
- Checksums
- Release en GitHub con todos los archivos

### 3. Instalación desde GitHub Releases

Los usuarios pueden instalar desde los releases:

```bash
# Descargar el release
wget https://github.com/tu-usuario/ravinit/releases/latest/download/ravinit_Linux_x86_64.tar.gz

# Extraer
tar -xzf ravinit_Linux_x86_64.tar.gz

# Mover a PATH
sudo mv ravinit /usr/local/bin/

# Verificar
ravinit --help
```

### 4. Distribución como paquete

GoReleaser también puede crear paquetes:

- **DEB** (Debian/Ubuntu): Se genera automáticamente con `.goreleaser.yml`
- **RPM** (Fedora/RHEL): Se genera automáticamente con `.goreleaser.yml`

Los usuarios pueden instalar:

```bash
# Debian/Ubuntu
sudo dpkg -i ravinit_1.0.0_linux_amd64.deb

# Fedora/RHEL
sudo rpm -i ravinit_1.0.0_linux_amd64.rpm
```

### 5. Compartir vía Homebrew (macOS/Linux)

Puedes crear una fórmula de Homebrew para facilitar la instalación:

1. Crear un tap de Homebrew
2. Agregar la fórmula que apunta a tus releases
3. Los usuarios pueden instalar con: `brew install tu-usuario/ravinit/ravinit`

### 6. Compartir vía AUR (Arch Linux)

Puedes crear un paquete PKGBUILD para Arch Linux y subirlo a AUR.

## 📝 Estructura del Proyecto

```
ravinit/
├── cmd/              # Comandos CLI
│   ├── root.go      # Comando raíz
│   └── new.go       # Comando new
├── internal/         # Código interno
│   └── generator/   # Generador de proyectos
│       └── templates/ # Plantillas
├── main.go          # Punto de entrada
├── Makefile         # Comandos de desarrollo
├── .goreleaser.yml  # Configuración de releases
└── README.md        # Este archivo
```

## 🤝 Contribuir

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## 📄 Licencia

Este proyecto está bajo la Licencia MIT - ver el archivo LICENSE para más detalles.

## 🐛 Reportar Issues

Si encuentras un bug o tienes una sugerencia, por favor abre un issue en GitHub.

## 📚 Recursos

- [Go Documentation](https://go.dev/doc/)
- [Cobra CLI Framework](https://github.com/spf13/cobra)
- [GoReleaser Documentation](https://goreleaser.com/)

## 🎉 Agradecimientos

- A todos los contribuidores
- A la comunidad de Go

---

**Nota**: Recuerda actualizar la información en `.goreleaser.yml` y este README con tus datos reales antes de compartir el proyecto.

