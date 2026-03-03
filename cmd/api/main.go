package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Jebus17/task-api/internal/config"
)

func main() {
	cfg := config.Load()

	fmt.Printf("Servidor escuchando en http://localhost%s\n", cfg.Port)

	if err := http.ListenAndServe(cfg.Port, nil); err != nil {
		log.Fatal("Error al iniciar servidor: ", err)
	}
}
