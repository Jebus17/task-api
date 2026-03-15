package main

import (
	"fmt"
	"log"

	"github.com/Jebus17/task-api/internal/config"
	"github.com/Jebus17/task-api/internal/models"
	"github.com/Jebus17/task-api/internal/repository"
)

func main() {
	// 1. Cargar configuración
	cfg := config.Load()

	// 2. Conectar a BD
	repo, err := repository.NewTaskRepository(cfg.GetDBConnString())
	if err != nil {
		log.Fatal("Error conectando a BD:", err)
	}
	defer repo.Close()

	fmt.Println("✅ Conectado a PostgreSQL exitosamente")

	// 3. Probar creación de tarea
	task := models.NewTask("Aprender Go con proyectos")
	err = repo.Create(task)
	if err != nil {
		log.Fatal("Error creando tarea:", err)
	}

	fmt.Printf("✅ Tarea creada con ID: %d\n", task.ID)

	// 4. Servidor (comentado por ahora)
	// fmt.Printf("Servidor escuchando en http://localhost%s\n", cfg.Port)
	// http.ListenAndServe(cfg.Port, nil)
}
