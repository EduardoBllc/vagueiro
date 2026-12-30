package banco

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

const (
	soDono           fs.FileMode = 0o600
	nomeEmRestauro               = "vagueiro.db.restaurando"
	formatoNoArquivo             = "20060102-150405.000"
	existeMigracao               = "SELECT count(*) FROM sqlite_schema WHERE name = 'goose_db_version'"
)

// ErrEmUso diz que o app está com o banco aberto.
var ErrEmUso = errors.New("o banco está em uso; pare o vagueiro e tente de novo")

// errNaoEBanco diz que o arquivo é um SQLite válido, mas não do vagueiro.
var errNaoEBanco = errors.New("o arquivo não é um backup do vagueiro")

// Copiar grava em destino, que não pode existir, uma cópia consistente do banco, mesmo com o app gravando.
func Copiar(ctx context.Context, pastaDados, destino string) error {
	return copiarArquivo(ctx, filepath.Join(pastaDados, nomeDoArquivo), destino)
}

// Restaurar põe o backup no lugar do banco e devolve onde guardou o anterior, vazio se não havia.
func Restaurar(ctx context.Context, pastaDados, backup string) (anterior string, err error) {
	atual := filepath.Join(pastaDados, nomeDoArquivo)
	novo := filepath.Join(pastaDados, nomeEmRestauro)
	// Sobra de uma restauração interrompida.
	err = os.Remove(novo)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("limpar a restauração anterior: %w", err)
	}
	err = copiarArquivo(ctx, backup, novo)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(novo)
		}
	}()

	anterior, err = guardarAnterior(ctx, atual)
	if err != nil {
		return "", err
	}
	erroDaTroca := os.Rename(novo, atual)
	if erroDaTroca == nil {
		return anterior, nil
	}
	erroDaTroca = fmt.Errorf("pôr o backup no lugar do banco: %w", erroDaTroca)
	// Sem o banco no lugar, o app criaria um vazio ao subir.
	if err := moverBanco(anterior, atual); err != nil {
		return anterior, errors.Join(erroDaTroca, err)
	}
	return "", erroDaTroca
}

func copiarArquivo(ctx context.Context, origem, destino string) (err error) {
	// Criado antes para nascer com a permissão certa (RNF06) e nunca sobrescrever outro arquivo.
	arquivo, err := os.OpenFile(filepath.Clean(destino), os.O_CREATE|os.O_EXCL|os.O_WRONLY, soDono)
	if err != nil {
		return fmt.Errorf("criar a cópia: %w", err)
	}
	defer func() {
		err = errors.Join(err, arquivo.Close())
		if err != nil {
			_ = os.Remove(destino)
		}
	}()

	conexao, err := driver.Open(comModo(origem, "ro"))
	if err != nil {
		return fmt.Errorf("abrir %s: %w", origem, err)
	}
	defer func() { err = errors.Join(err, conexao.Close()) }()

	var migracoes int
	if err := conexao.QueryRowContext(ctx, existeMigracao).Scan(&migracoes); err != nil {
		return fmt.Errorf("ler %s: %w", origem, err)
	}
	if migracoes == 0 {
		return fmt.Errorf("%s: %w", origem, errNaoEBanco)
	}
	if _, err := conexao.ExecContext(ctx, "VACUUM INTO ?", destino); err != nil {
		return fmt.Errorf("copiar %s: %w", origem, err)
	}
	if err := arquivo.Sync(); err != nil {
		return fmt.Errorf("gravar a cópia: %w", err)
	}
	return nil
}

// guardarAnterior renomeia o banco atual, com os arquivos do WAL: um WAL órfão seria aplicado ao banco novo.
func guardarAnterior(ctx context.Context, atual string) (string, error) {
	anterior := atual + ".anterior-" + time.Now().Format(formatoNoArquivo)
	if _, err := os.Stat(atual); errors.Is(err, fs.ErrNotExist) {
		// O WAL pode ter sobrado mesmo sem o banco.
		return "", moverBanco(atual, anterior)
	}
	if err := exigirSemUso(ctx, atual); err != nil {
		return "", err
	}
	if err := moverBanco(atual, anterior); err != nil {
		return "", err
	}
	return anterior, nil
}

// moverBanco renomeia o banco e os arquivos do WAL, todos ou nenhum. Sem origem, não faz nada.
func moverBanco(origem, destino string) error {
	if origem == "" {
		return nil
	}
	var movidos []string
	for _, sufixo := range []string{"-wal", "-shm", ""} {
		err := os.Rename(origem+sufixo, destino+sufixo)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			err = fmt.Errorf("mover o banco: %w", err)
			for _, movido := range movidos {
				err = errors.Join(err, os.Rename(destino+movido, origem+movido))
			}
			return err
		}
		movidos = append(movidos, sufixo)
	}
	return nil
}

// exigirSemUso tenta sair do modo WAL, o que o SQLite só permite sem outra conexão aberta.
func exigirSemUso(ctx context.Context, atual string) (err error) {
	conexao, err := driver.Open(comModo(atual, "rw") + "&_pragma=busy_timeout(1000)")
	if err != nil {
		return fmt.Errorf("abrir o banco atual: %w", err)
	}
	defer func() { err = errors.Join(err, conexao.Close()) }()

	var modo string
	erroDoModo := conexao.QueryRowContext(ctx, "PRAGMA journal_mode = delete").Scan(&modo)
	if errors.Is(erroDoModo, sqlite3.BUSY) {
		return ErrEmUso
	}
	// Outro erro é de banco danificado, um dos motivos para restaurar: ele é guardado como está.
	return nil
}

func comModo(arquivo, modo string) string {
	caminho := url.URL{Path: arquivo}
	return "file:" + caminho.EscapedPath() + "?mode=" + modo
}
