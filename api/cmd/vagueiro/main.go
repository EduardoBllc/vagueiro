// Comando vagueiro sobe o app.
package main

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/EduardoBllc/vagueiro/api/internal/config"
	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

const (
	arquivoDeConfiguracao = ".env"
	// Só a própria máquina alcança o app (RNF05).
	maquinaLocal = "127.0.0.1"
	// Sem limite, uma conexão que nunca termina os cabeçalhos ficaria aberta para sempre.
	limiteDosCabecalhos = 5 * time.Second
)

func main() {
	if err := rodar(); err != nil {
		fmt.Fprintf(os.Stderr, "o vagueiro não pode rodar:\n%v\n", err)
		os.Exit(1)
	}
}

func rodar() error {
	cfg, err := config.Carregar(arquivoDeConfiguracao)
	if err != nil {
		return fmt.Errorf("configuração inválida:\n%w", err)
	}

	saida := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.NivelLog})
	registro := slog.New(saida)
	endereco := net.JoinHostPort(maquinaLocal, strconv.Itoa(int(cfg.Porta)))
	app := &http.Server{
		Addr:              endereco,
		Handler:           servidor.Novo(registro),
		ReadHeaderTimeout: limiteDosCabecalhos,
		ErrorLog:          slog.NewLogLogger(saida, slog.LevelError),
	}

	registro.Info("vagueiro no ar", slog.String("endereco", "http://"+endereco))
	if err := app.ListenAndServe(); err != nil {
		return fmt.Errorf("servir em %s: %w", endereco, err)
	}
	return nil
}
