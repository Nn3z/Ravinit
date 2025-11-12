# Guía de Distribución

## Compartir el Proyecto

### 1. Compartir Código Fuente (GitHub)

```bash
# Inicializar git (si no está inicializado)
git init
git add .
git commit -m "Initial commit"

# Agregar remote
git remote add origin https://github.com/tu-usuario/ravinit.git
git push -u origin main
```

### 2. Crear Releases con GoReleaser

#### Prerrequisitos

1. Instalar GoReleaser:
```bash
go install github.com/goreleaser/goreleaser@latest
```

2. Configurar GitHub Token:
```bash
export GITHUB_TOKEN=tu_token_de_github
```

3. Editar `.goreleaser.yml`:
   - Cambiar `owner: tu-usuario` por tu usuario
   - Actualizar `homepage`, `maintainer`, etc.

#### Crear Snapshot (Pruebas)

```bash
make release-snapshot
```

Los binarios se generan en `./dist/` para pruebas locales.

#### Crear Release Oficial

1. Crear un tag:
```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

2. Crear el release:
```bash
make release
```

Esto crea:
- ✅ Binarios para Linux, macOS, Windows
- ✅ Archivos comprimidos (tar.gz, zip)
- ✅ Checksums
- ✅ Paquetes DEB y RPM
- ✅ Release en GitHub

### 3. Instalación para Usuarios

#### Desde GitHub Releases

```bash
# Descargar
wget https://github.com/tu-usuario/ravinit/releases/latest/download/ravinit_Linux_x86_64.tar.gz

# Extraer
tar -xzf ravinit_Linux_x86_64.tar.gz

# Instalar
sudo mv ravinit /usr/local/bin/
```

#### Desde Paquetes

```bash
# Debian/Ubuntu
sudo dpkg -i ravinit_1.0.0_linux_amd64.deb

# Fedora/RHEL
sudo rpm -i ravinit_1.0.0_linux_amd64.rpm
```

### 4. Opciones Adicionales

#### Homebrew (macOS/Linux)

Crear una fórmula de Homebrew para instalación fácil:
```bash
brew install tu-usuario/ravinit/ravinit
```

#### AUR (Arch Linux)

Crear un PKGBUILD para Arch Linux y subirlo a AUR.

#### Docker

GoReleaser puede crear imágenes Docker automáticamente si configuras la sección `dockers` en `.goreleaser.yml`.

## Verificación Pre-Release

Antes de crear un release, ejecuta:

```bash
make check
```

Esto ejecuta:
- ✅ Formateo de código
- ✅ go vet
- ✅ Tests
- ✅ Linter

## Versión y Tags

### Versión Semántica

Usa [Semantic Versioning](https://semver.org/):
- `v1.0.0` - Primera versión estable
- `v1.0.1` - Parches
- `v1.1.0` - Nuevas características
- `v2.0.0` - Cambios incompatibles

### Crear Tag

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

## Notas

- Los binarios se generan automáticamente para múltiples plataformas
- Los checksums se generan para verificación de integridad
- Los paquetes DEB/RPM facilitan la instalación en Linux
- El release en GitHub incluye todas las versiones y notas de cambios

## Troubleshooting

### Error: GITHUB_TOKEN no configurado
```bash
export GITHUB_TOKEN=tu_token
```

### Error: GoReleaser no encontrado
```bash
go install github.com/goreleaser/goreleaser@latest
```

### Error: Tag no existe
```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

