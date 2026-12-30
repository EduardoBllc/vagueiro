// Comando vagueiro sobe o app, faz o backup do banco e o restaura.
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
	// O comando e o arquivo.
	argumentosDaCopia = 2
)

type comando string

const (
	comandoSubir     comando = ""
	comandoBackup    comando = "backup"
	comandoRestaurar comando = "restaurar"
)

var errUso = errors.New(`uso:
  vagueiro                      sobe o app
  vagueiro backup <arquivo>     copia o banco para um arquivo novo, mesmo com o app rodando
  vagueiro restaurar <arquivo>  põe um backup no lugar do banco, com o app parado`)

func main() {
	if err := rodar(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "erro:\n%v\n", err)
		os.Exit(1)
	}
}

func rodar(argumentos []string) error {
	escolhido, arquivo, err := lerComando(argumentos)
	if err != nil {
		return err
	}
	cfg, err := config.Carregar(arquivoDeConfiguracao)
	if err != nil {
		return fmt.Errorf("configuração inválida:\n%w", err)
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	switch escolhido {
	case comandoBackup:
		return fazerBackup(ctx, cfg.PastaDados, arquivo)
	case comandoRestaurar:
		return restaurar(ctx, cfg.PastaDados, arquivo)
	case comandoSubir:
	}
	return subir(ctx, cfg)
}

func lerComando(argumentos []string) (escolhido comando, arquivo string, err error) {
	if len(argumentos) == 0 {
		return comandoSubir, "", nil
	}
	escolhido = comando(argumentos[0])
	if escolhido != comandoBackup && escolhido != comandoRestaurar {
		return "", "", errUso
	}
	if len(argumentos) != argumentosDaCopia || argumentos[1] == "" {
		return "", "", errUso
	}
	return escolhido, argumentos[1], nil
}

func fazerBackup(ctx context.Context, pastaDados, arquivo string) error {
	if err := banco.Copiar(ctx, pastaDados, arquivo); err != nil {
		return fmt.Errorf("fazer o backup: %w", err)
	}
	fmt.Println("Backup gravado em", arquivo)
	return nil
}

func restaurar(ctx context.Context, pastaDados, arquivo string) error {
	anterior, err := banco.Restaurar(ctx, pastaDados, arquivo)
	if anterior != "" {
		fmt.Println("Banco anterior guardado em", anterior)
	}
	if err != nil {
		return fmt.Errorf("restaurar o backup: %w", err)
	}
	fmt.Println("Backup restaurado de", arquivo)
	return nil
}

func subir(ctx context.Context, cfg config.Config) (err error) {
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
