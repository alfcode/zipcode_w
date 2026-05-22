package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type SendRequest struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

func StartAPI() {
	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Solo POST permitido", http.StatusMethodNotAllowed)
			return
		}

		var req SendRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		fmt.Printf("Solicitud API: Enviando a %s: %s\n", req.To, req.Message)
		SendMessage(req.To, req.Message)
		
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Mensaje encolado"))
	})

	fmt.Println("API REST escuchando en puerto 8080...")
	http.ListenAndServe(":8080", nil)
}