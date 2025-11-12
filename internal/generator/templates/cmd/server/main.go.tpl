package main

import (
	"fmt"
	"log"
	"os"
	"{{ .ModulePath }}/pkg/config"

	//RUTAS

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	config.ConnectDB()

	// CERRAR LA CONEXIÓN A LA DB AL SALIR
	defer func() {
		// db.Close() es bloqueante y no acepta contexto, por lo que simplificamos.
		if err := config.GetDB().Close(); err != nil {
			log.Printf("Error al cerrar la conexión a DB: %v", err)
		} else {
			fmt.Println("Conexión a DB cerrada.")
		}
	}()

	app := fiber.New()

	// RUTA DE SALUD
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "API de {{ .ProjectName }} en línea!",
			"status":  "ok",
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🌍 Servidor escuchando en el puerto: %s", port)
	log.Fatal(app.Listen(":" + port))
}
