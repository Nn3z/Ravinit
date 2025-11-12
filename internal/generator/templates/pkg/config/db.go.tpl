package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

var db *sql.DB

// ConnectDB establece la conexión a la base de datos.
func ConnectDB() {
	// Solo cargamos el .env si no estamos en un entorno Dockerizado o si falta la variable clave.
	// En Docker Compose, las variables ya son inyectadas por el 'env_file' en docker-compose.yml.
	if os.Getenv("IN_DOCKER") != "true" {
		if err := godotenv.Load(); err != nil {
			log.Println("Advertencia: No se pudo cargar .env. Asumiendo variables de entorno preexistentes.")
		}
	}

	// Usar la variable DB_URL del .env / entorno
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		// Si falla, significa que la inyección de Docker o el archivo .env fallaron
		log.Fatal("Error: La variable DB_URL no está configurada en el entorno.")
	}
	var err error

	db, err = sql.Open("postgres", dbURL)
	if err != nil {

		log.Fatalf("Error al abrir conexión con DB (%s): %v", dbURL, err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Error al hacer Ping a la DB. %v", err)
	}

	fmt.Println("✅ Conectado a la base de datos exitosamente.")
}

// RETORNA UNA FUNCION QUE DEVUELVE LA CONEXIÓN A LA BASE DE DATOS
func GetDB() *sql.DB {
	if db == nil {
		log.Fatal("Error: La conexión a la base de datos no ha sido establecida.")
	}
	return db
}
