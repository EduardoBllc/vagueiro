// Package banco é o ponto único de acesso ao SQLite.
package banco

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/pressly/goose/v3"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
)

//go:generate go tool sqlc generate

const (
	nomeDoArquivo     = "vagueiro.db"
	pastaDasMigracoes = "migracoes"
	// O driver converte para UTC ao gravar neste formato (RNF22), que ordena como texto. Os formatos com
	// "T" não leem as datas do goose, que então tenta recriar a tabela de versões ao reabrir o banco.
	formatoDataHora = sqlite3.TimeFormat4
)

//go:embed migracoes/*.sql
var migracoes embed.FS

// Banco guarda a conexão compartilhada pelo app.
type Banco struct {
	conexao *sql.DB
}

// Abrir abre o banco na pasta de dados, criando o arquivo se preciso, e aplica as migrações pendentes.
func Abrir(ctx context.Context, pastaDados string) (*Banco, error) {
	conexao, err := driver.Open(endereco(filepath.Join(pastaDados, nomeDoArquivo)))
	if err != nil {
		return nil, fmt.Errorf("abrir o banco: %w", err)
	}
	if err := migrar(ctx, conexao); err != nil {
		_ = conexao.Close()
		return nil, err
	}
	return &Banco{conexao: conexao}, nil
}

// Fechar encerra a conexão, depois que as transações em andamento terminam.
func (b *Banco) Fechar() error {
	if err := b.conexao.Close(); err != nil {
		return fmt.Errorf("fechar o banco: %w", err)
	}
	return nil
}

// Transacao roda uma unidade de trabalho: grava tudo se ela der certo e nada se devolver erro ou entrar em pânico.
func (b *Banco) Transacao(ctx context.Context, trabalho func(*consultas.Queries) error) error {
	transacao, err := b.conexao.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar a transação: %w", err)
	}
	// Depois do commit, o rollback não faz nada.
	defer func() { _ = transacao.Rollback() }()

	if err := trabalho(consultas.New(transacao)); err != nil {
		return err
	}
	if err := transacao.Commit(); err != nil {
		return fmt.Errorf("gravar a transação: %w", err)
	}
	return nil
}

func endereco(arquivo string) string {
	parametros := url.Values{
		"_pragma":  {"foreign_keys(on)", "journal_mode(wal)"},
		"_timefmt": {string(formatoDataHora)},
	}
	caminho := url.URL{Path: arquivo}
	return "file:" + caminho.EscapedPath() + "?" + parametros.Encode()
}

func migrar(ctx context.Context, conexao *sql.DB) error {
	arquivos, err := fs.Sub(migracoes, pastaDasMigracoes)
	if err != nil {
		return fmt.Errorf("ler as migrações: %w", err)
	}
	migrador, err := goose.NewProvider(goose.DialectSQLite3, conexao, arquivos)
	if err != nil {
		return fmt.Errorf("preparar as migrações: %w", err)
	}
	if _, err := migrador.Up(ctx); err != nil {
		return fmt.Errorf("aplicar as migrações: %w", err)
	}
	return nil
}
