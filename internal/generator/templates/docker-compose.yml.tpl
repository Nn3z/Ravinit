services:
  # --- Servicio de la Base de Datos (PostgreSQL) ---
  db:
    image: postgres:16-alpine # Usar una imagen Alpine más ligera y versión más reciente
    container_name: {{ .ProjectName }}_db
    restart: always
    environment:
      # Lee las credenciales del .env para no hardcodearlas
      POSTGRES_USER: devuser
      POSTGRES_PASSWORD: devpassword
      POSTGRES_DB: myappdb
    ports:
      - "5432:5432"
    volumes:
      - ./db/data:/var/lib/postgresql/data
      - ./db/schema.sql:/docker-entrypoint-initdb.d/schema.sql

  # --- Servicio de la Aplicación Go (Backend) ---
  backend:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: {{ .ProjectName }}_backend
    restart: unless-stopped
    env_file:
      - .env # Carga el .env local
    ports:
      - "8080:8080"
    depends_on:
      - db
    # **Importante:** Usar el nombre del servicio (db) como host
    environment:
      DB_URL: postgresql://devuser:devpassword@db:5432/myappdb?sslmode=disable
      # Necesitas redefinir las vars para que Fiber las use, aunque ya estén en .env
      PORT: 8080
      # JWT_SECRET: supersecretkey # Si es necesario para pruebas
      # ⚠️ CLOUDINARY_URL se define aquí (descomentar y configurar según necesidad)
      # CLOUDINARY_URL: cloudinary://your_cloudinary_url_here
