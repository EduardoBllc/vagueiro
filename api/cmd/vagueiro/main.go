// Comando vagueiro sobe o app.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

const (
	// Só a própria máquina alcança o app (RNF05).
	endereco = "127.0.0.1:7070"
	// Sem limite, uma conexão que nunca termina os cabeçalhos ficaria aberta para sempre.
	limiteDosCabecalhos = 5 * time.Second
)

func main() {
	app := &http.Server{
		Addr:              endereco,
		Handler:           servidor.Novo(),
		ReadHeaderTimeout: limiteDosCabecalhos,
	}

	log.Printf("vagueiro em http://%s", endereco)
	log.Fatal(app.ListenAndServe())
}
