// Comando vagueiro sobe o app.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/config"
	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
	"github.com/EduardoBllc/vagueiro/api/internal/web"
)

const (
	arquivoDeConfiguracao = ".env"
	// Só a própria máquina alcança o app (RNF05).
	maquinaLocal = "127.0.0.1"
	// Sem limite, uma conexão que nunca termina os cabeçalhos ficaria aberta para sempre.
	limiteDosCabecalhos = 5 * time.Second
	// Tempo para as requisições em andamento terminarem quando o app é encerrado.
	limiteDoEncerramento = 10 * time.Second
)

func main() {
	if err := rodar(); err != nil {
		fmt.Fprintf(os.Stderr, "o vagueiro não pode rodar:\n%v\n", err)
		os.Exit(1)
	}
}

func rodar() (err error) {
	cfg, err := config.Carregar(arquivoDeConfiguracao)
	if err != nil {
		return fmt.Errorf("configuração inválida:\n%w", err)
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	dados, err := banco.Abrir(ctx, cfg.PastaDados)
	if err != nil {
		return fmt.Errorf("preparar o banco: %w", err)
	}
	defer func() { err = errors.Join(err, dados.Fechar()) }()

	arquivos, err := web.Arquivos()
	if err != nil {
		return fmt.Errorf("preparar o web: %w", err)
	}

	saida := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.NivelLog})
	registro := slog.New(saida)
	endereco := net.JoinHostPort(maquinaLocal, strconv.Itoa(int(cfg.Porta)))
	app := &http.Server{
		Addr:              endereco,
		Handler:           servidor.Novo(registro, dados, arquivos),
		ReadHeaderTimeout: limiteDosCabecalhos,
		ErrorLog:          slog.NewLogLogger(saida, slog.LevelError),
	}

	registro.Info("vagueiro no ar", slog.String("endereco", "http://"+endereco))
	return servir(ctx, app)
}

// servir atende até ctx terminar e espera as requisições em andamento.
func servir(ctx context.Context, app *http.Server) error {
	falha := make(chan error, 1)
	go func() { falha <- app.ListenAndServe() }()

	select {
	case err := <-falha:
		return fmt.Errorf("servir em %s: %w", app.Addr, err)
	case <-ctx.Done():
	}

	prazo, cancelar := context.WithTimeout(context.WithoutCancel(ctx), limiteDoEncerramento)
	defer cancelar()
	if err := app.Shutdown(prazo); err != nil {
		return fmt.Errorf("encerrar o servidor: %w", err)
	}
	return nil
}
