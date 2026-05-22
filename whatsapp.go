package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
    "os"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	googleProto "google.golang.org/protobuf/proto"

	_ "github.com/mattn/go-sqlite3"
)


var Client *whatsmeow.Client
var ReadyChan = make(chan bool)

var CsharpEndpoint string

func InitConfig() {
    // Busca la variable de entorno, si no existe, usa la de desarrollo por defecto
    CsharpEndpoint = os.Getenv("CSHARP_API_URL")
    if CsharpEndpoint == "" {
        CsharpEndpoint = "https://localhost:7226/api/pub/whatsapp"
        fmt.Println("Usando endpoint por defecto:", CsharpEndpoint)
    } else {
        fmt.Println("Usando endpoint configurado:", CsharpEndpoint)
    }
}

// Endpoint de tu API en C#
const CSHARP_ENDPOINT = "https://localhost:7226/api/pub/whatsapp"

func InitWhatsApp() {
	container, err := sqlstore.New(context.Background(), "sqlite3", "file:session.db?_foreign_keys=on", nil)
	if err != nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		panic(err)
	}

	Client = whatsmeow.NewClient(deviceStore, nil)

	Client.AddEventHandler(func(evt interface{}) {
		switch v := evt.(type) {
		case *events.Connected:
			fmt.Println("¡Conectado a WhatsApp!")
			ReadyChan <- true
		case *events.Message:
			handleIncomingMessage(v)
		}
	})
}

func handleIncomingMessage(v *events.Message) {
	senderJID := v.Info.Sender
	contact, _ := Client.Store.Contacts.GetContact(context.Background(), senderJID)
	incomingMessage := v.Message.GetConversation()

	fmt.Printf("Mensaje de: %s (PushName: %s): %s\n", senderJID, contact.PushName, incomingMessage)

	// NOTIFICAMOS A C# MEDIANTE WEBHOOK
	sendToCSharp(senderJID.String(), incomingMessage)
}

// sendToCSharp envía el mensaje recibido a tu backend de C#
func sendToCSharp(sender string, message string) {
	// IMPORTANTE: Asegúrate de que estos nombres ("sender", "message") 
	// coincidan exactamente con las propiedades de tu clase AiParameter en C#
	payload := map[string]string{
		"sender":  sender,
		"message": message,
	}
	jsonData, _ := json.Marshal(payload)

	// DEBUG: Imprime esto en la consola de Go
	fmt.Printf("Enviando a C#: %s\n", string(jsonData))

	go func() {
		// Creamos la petición manualmente
		req, err := http.NewRequest("POST", CSHARP_ENDPOINT, bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Println("Error creando request:", err)
			return
		}
		
		// ESTO ES LO QUE LE FALTA A GO:
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Error enviando webhook a C#: %v\n", err)
			return
		}
		defer resp.Body.Close()
		fmt.Printf("Enviando a C#: %s\n", string(jsonData))
		// fmt.Printf("Webhook enviado1. Estado: %s\n", resp.Status)
	}()
}

func SendMessage(to string, text string) {
	message := &waE2E.Message{Conversation: googleProto.String(text)}
	// Usamos NewJID para asegurar el formato correcto antes de enviar
	jid := types.NewJID(to, types.DefaultUserServer)
	
	_, err := Client.SendMessage(context.Background(), jid, message)
	if err != nil {
		fmt.Printf("Error al enviar: %v\n", err)
	} else {
		fmt.Printf("Mensaje enviado exitosamente a %s\n", to)
	}
}