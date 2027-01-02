// Package banco é o ponto único de acesso ao SQLite.
package banco

import (
	"context"
	"database/sql"
	"embed"
	"errors"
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
	semCriarArquivo = "&mode=rw"
)

//go:embed migracoes/*.sql
var migracoes embed.FS

var (
	// ErrVinculo diz que a escrita deixaria um item ligado a outro que não existe.
	ErrVinculo = errors.New("vínculo com um item que não existe")
	// ErrRepetido diz que já existe um item com o mesmo valor único.
	ErrRepetido = errors.New("valor único repetido")
)

// Banco guarda a conexão compartilhada pelo app.
type Banco struct {
	conexao *sql.DB
	arquivo string
}

// Abrir abre o banco na pasta de dados, criando o arquivo se preciso, e aplica as migrações pendentes.
func Abrir(ctx context.Context, pastaDados string) (*Banco, error) {
	arquivo := filepath.Join(pastaDados, nomeDoArquivo)
	conexao, err := driver.Open(endereco(arquivo))
	if err != nil {
		return nil, fmt.Errorf("abrir o banco: %w", err)
	}
	if err := migrar(ctx, conexao); err != nil {
		_ = conexao.Close()
		return nil, err
	}
	return &Banco{conexao: conexao, arquivo: arquivo}, nil
}

// Verificar devolve erro se o arquivo do banco não puder ser aberto para leitura e gravação. Usa uma
// conexão nova porque a já aberta continua respondendo depois que o arquivo é apagado ou movido.
func (b *Banco) Verificar(ctx context.Context) (err error) {
	conexao, err := driver.Open(endereco(b.arquivo) + semCriarArquivo)
	if err != nil {
		return fmt.Errorf("abrir o banco: %w", err)
	}
	defer func() { err = errors.Join(err, conexao.Close()) }()

	var tabelas int
	if err := conexao.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema").Scan(&tabelas); err != nil {
		return fmt.Errorf("ler o banco: %w", err)
	}
	return nil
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
		switch {
		case errors.Is(err, sqlite3.CONSTRAINT_FOREIGNKEY):
			return errors.Join(ErrVinculo, err)
		case errors.Is(err, sqlite3.CONSTRAINT_UNIQUE):
			return errors.Join(ErrRepetido, err)
		default:
			return err
		}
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
