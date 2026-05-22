package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
   //Inicializa la configuración (lee variables de entorno) $env:CSHARP_API_URL="https://localhost:7226/api/pub/whatsapp"; go run .
	InitConfig()

	// 1. Iniciar WhatsApp   
	InitWhatsApp()
	
	// 2. Iniciar API en una rutina separada (no bloquea)
	go StartAPI()

	// 3. Conexión
	if Client.Store.ID == nil {
		// (Aquí iría tu lógica de QR que ya tenías)
	} else {
		Client.Connect()
	}

	<-ReadyChan // Esperar a que WhatsApp esté listo
	fmt.Println("Sistema listo para operar.")

	// 4. Mantener vivo
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
}