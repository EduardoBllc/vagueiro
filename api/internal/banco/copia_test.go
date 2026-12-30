package banco_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
)

const (
	bancoDaPasta = "vagueiro.db"
	soDono       = 0o600
)

func gravarBusca(t *testing.T, aberto *banco.Banco) {
	t.Helper()
	err := aberto.Transacao(t.Context(), func(q *consultas.Queries) error {
		return criarBusca(t.Context(), q, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func pastaComBuscas(t *testing.T, quantas int) string {
	t.Helper()
	pasta := t.TempDir()
	aberto, err := banco.Abrir(t.Context(), pasta)
	if err != nil {
		t.Fatal(err)
	}
	for range quantas {
		gravarBusca(t, aberto)
	}
	if err := aberto.Fechar(); err != nil {
		t.Fatal(err)
	}
	return pasta
}

func fazerBackup(t *testing.T, pasta string) string {
	t.Helper()
	backup := filepath.Join(t.TempDir(), "copia?100%#.db")
	if err := banco.Copiar(t.Context(), pasta, backup); err != nil {
		t.Fatal(err)
	}
	return backup
}

func conferirBuscas(t *testing.T, pasta string, esperadas int) {
	t.Helper()
	if buscas := listar(t, abrir(t, pasta)); len(buscas) != esperadas {
		t.Errorf("buscas = %d, esperadas %d", len(buscas), esperadas)
	}
}

// RNF23
func TestBackupComOAppEmUsoVoltaEmOutraPasta(t *testing.T) {
	pasta := t.TempDir()
	emUso := abrir(t, pasta)
	gravarBusca(t, emUso)
	antes := listar(t, emUso)
	outraPasta := t.TempDir()

	var backup string
	err := emUso.Transacao(t.Context(), func(q *consultas.Queries) error {
		if err := criarBusca(t.Context(), q, time.Now()); err != nil {
			return err
		}
		backup = fazerBackup(t, pasta)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	anterior, err := banco.Restaurar(t.Context(), outraPasta, backup)
	if err != nil {
		t.Fatal(err)
	}

	if anterior != "" {
		t.Errorf("banco anterior = %q, esperado nenhum", anterior)
	}
	// A busca da transação ainda não estava gravada quando o backup foi feito.
	if restauradas := listar(t, abrir(t, outraPasta)); !slices.Equal(restauradas, antes) {
		t.Errorf("buscas restauradas = %+v, esperadas %+v", restauradas, antes)
	}
}

// RNF06, RNF23
func TestBackupSoODonoLeENaoSobrescreve(t *testing.T) {
	pasta := pastaComBuscas(t, 1)
	backup := fazerBackup(t, pasta)

	err := banco.Copiar(t.Context(), pasta, backup)

	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("erro = %v, esperado %v", err, fs.ErrExist)
	}
	info, err := os.Stat(backup)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != soDono || info.Size() == 0 {
		t.Errorf("backup com permissão %o e %d bytes, esperados 600 e o conteúdo", info.Mode().Perm(), info.Size())
	}
}

// RNF23
func TestRestaurarGuardaOBancoAnterior(t *testing.T) {
	backup := fazerBackup(t, pastaComBuscas(t, 1))
	pasta := pastaComBuscas(t, 2)

	anterior, err := banco.Restaurar(t.Context(), pasta, backup)
	if err != nil {
		t.Fatal(err)
	}

	conferirBuscas(t, pasta, 1)
	pastaDoAnterior := t.TempDir()
	if err := os.Rename(anterior, filepath.Join(pastaDoAnterior, bancoDaPasta)); err != nil {
		t.Fatal(err)
	}
	conferirBuscas(t, pastaDoAnterior, 2)
}

// RNF23
func TestRestaurarRecusaComOAppRodando(t *testing.T) {
	backup := fazerBackup(t, pastaComBuscas(t, 1))
	pasta := pastaComBuscas(t, 2)
	emUso := abrir(t, pasta)

	_, err := banco.Restaurar(t.Context(), pasta, backup)

	if !errors.Is(err, banco.ErrEmUso) {
		t.Errorf("erro = %v, esperado %v", err, banco.ErrEmUso)
	}
	if buscas := listar(t, emUso); len(buscas) != 2 {
		t.Errorf("buscas = %d, esperadas as 2 de antes", len(buscas))
	}
}

// RNF23
func TestRestaurarArquivoInvalidoNaoMexeNoBanco(t *testing.T) {
	casos := map[string][]byte{
		"vazio":       nil,
		"não é banco": []byte("isto não é um banco de dados, só um texto qualquer"),
	}
	for nome, conteudo := range casos {
		t.Run(nome, func(t *testing.T) {
			pasta := pastaComBuscas(t, 2)
			invalido := filepath.Join(t.TempDir(), "invalido.db")
			if err := os.WriteFile(invalido, conteudo, soDono); err != nil {
				t.Fatal(err)
			}

			_, err := banco.Restaurar(t.Context(), pasta, invalido)

			if err == nil {
				t.Error("aceitou um arquivo que não é backup")
			}
			conferirBuscas(t, pasta, 2)
		})
	}
}

// RNF23
func TestRestauraPorCimaDeBancoDanificado(t *testing.T) {
	backup := fazerBackup(t, pastaComBuscas(t, 1))
	pasta := t.TempDir()
	if err := os.WriteFile(filepath.Join(pasta, bancoDaPasta), []byte("arquivo danificado, sem cabeçalho"), soDono); err != nil {
		t.Fatal(err)
	}

	if _, err := banco.Restaurar(t.Context(), pasta, backup); err != nil {
		t.Fatal(err)
	}

	conferirBuscas(t, pasta, 1)
}

// RNF23
func TestRestaurarNaoAplicaWALQueSobrouSemOBanco(t *testing.T) {
	backup := fazerBackup(t, pastaComBuscas(t, 1))
	origem := t.TempDir()
	emUso := abrir(t, origem)
	gravarBusca(t, emUso)
	gravarBusca(t, emUso)
	pasta := t.TempDir()
	if err := os.CopyFS(pasta, os.DirFS(origem)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(pasta, bancoDaPasta)); err != nil {
		t.Fatal(err)
	}

	if _, err := banco.Restaurar(t.Context(), pasta, backup); err != nil {
		t.Fatal(err)
	}

	conferirBuscas(t, pasta, 1)
}
