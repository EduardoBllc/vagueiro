package banco_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
)

func abrir(t *testing.T, pasta string) *banco.Banco {
	t.Helper()
	aberto, err := banco.Abrir(t.Context(), pasta)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := aberto.Fechar(); err != nil {
			t.Error(err)
		}
	})
	return aberto
}

func criarBusca(ctx context.Context, q *consultas.Queries, inicio time.Time) error {
	return criarBuscaCom(ctx, q, consultas.SituacaoBuscaEmAndamento, inicio)
}

func criarBuscaCom(ctx context.Context, q *consultas.Queries, situacao consultas.SituacaoBusca, inicio time.Time) error {
	if _, err := q.CriarBusca(ctx, consultas.CriarBuscaParams{Situacao: situacao, IniciadaEm: inicio}); err != nil {
		return fmt.Errorf("criar a busca: %w", err)
	}
	return nil
}

func listar(t *testing.T, aberto *banco.Banco) []consultas.Busca {
	t.Helper()
	var buscas []consultas.Busca
	err := aberto.Transacao(t.Context(), func(q *consultas.Queries) error {
		encontradas, err := q.ListarBuscas(t.Context())
		if err != nil {
			return fmt.Errorf("listar as buscas: %w", err)
		}
		buscas = encontradas
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return buscas
}

// RNF21
func TestDadosContinuamAoReabrir(t *testing.T) {
	// O nome da pasta tem caracteres que precisam de escape no endereço do banco.
	pasta := filepath.Join(t.TempDir(), "dados?100%#")
	if err := os.Mkdir(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	primeiro, err := banco.Abrir(t.Context(), pasta)
	if err != nil {
		t.Fatal(err)
	}
	err = primeiro.Transacao(t.Context(), func(q *consultas.Queries) error {
		return criarBusca(t.Context(), q, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := primeiro.Fechar(); err != nil {
		t.Fatal(err)
	}

	if buscas := listar(t, abrir(t, pasta)); len(buscas) != 1 {
		t.Errorf("buscas depois de reabrir = %d, esperada 1", len(buscas))
	}
}

func TestErroNaTransacaoDesfazAEscrita(t *testing.T) {
	aberto := abrir(t, t.TempDir())
	falha := errors.New("falha depois da escrita")

	err := aberto.Transacao(t.Context(), func(q *consultas.Queries) error {
		if err := criarBusca(t.Context(), q, time.Now()); err != nil {
			return err
		}
		return falha
	})

	if !errors.Is(err, falha) {
		t.Fatalf("erro = %v, esperado %v", err, falha)
	}
	if buscas := listar(t, aberto); len(buscas) != 0 {
		t.Errorf("buscas gravadas = %d, esperada nenhuma", len(buscas))
	}
}

// RNF22
func TestDataEHoraSaoGravadasEmUTC(t *testing.T) {
	aberto := abrir(t, t.TempDir())
	brasilia := time.FixedZone("Brasília", -3*60*60)
	inicio := time.Date(2026, time.March, 1, 22, 30, 0, 0, brasilia)

	err := aberto.Transacao(t.Context(), func(q *consultas.Queries) error {
		return criarBusca(t.Context(), q, inicio)
	})
	if err != nil {
		t.Fatal(err)
	}

	buscas := listar(t, aberto)
	if len(buscas) != 1 {
		t.Fatalf("buscas = %d, esperada 1", len(buscas))
	}
	if obtido := buscas[0].IniciadaEm; !obtido.Equal(inicio) || obtido.Location() != time.UTC {
		t.Errorf("início = %v, esperado %v", obtido, inicio.UTC())
	}
}

// RNF07
func TestErroDoBancoNaoMostraOsParametros(t *testing.T) {
	aberto := abrir(t, t.TempDir())
	const privado = "conteudo-privado"

	err := aberto.Transacao(t.Context(), func(q *consultas.Queries) error {
		return criarBuscaCom(t.Context(), q, privado, time.Now())
	})

	if err == nil {
		t.Fatal("aceitou situação fora do conjunto")
	}
	if strings.Contains(err.Error(), privado) {
		t.Errorf("o erro mostra o parâmetro: %v", err)
	}
}
