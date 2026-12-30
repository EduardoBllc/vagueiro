// Package config carrega e valida a configuração do app.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Chaves da configuração, iguais no ambiente e no arquivo.
const (
	ChavePorta      = "VAGUEIRO_PORTA"
	ChavePastaDados = "VAGUEIRO_PASTA_DADOS"
	ChaveNivelLog   = "VAGUEIRO_NIVEL_LOG"
)

const (
	permissaoDaPasta fs.FileMode = 0o700
	acessoDeOutros   fs.FileMode = 0o077
	baseDecimal                  = 10
	bitsDaPorta                  = 16
)

// Config é a configuração já validada.
type Config struct {
	PastaDados string
	NivelLog   slog.Level
	Porta      uint16
}

// Carregar lê o arquivo, se existir, e o ambiente, que tem precedência, e cria a pasta de dados.
func Carregar(arquivo string) (Config, error) {
	valores, err := lerArquivo(arquivo)
	if err != nil {
		return Config{}, err
	}
	for _, chave := range []string{ChavePorta, ChavePastaDados, ChaveNivelLog} {
		if valor, definida := os.LookupEnv(chave); definida {
			valores[chave] = valor
		}
	}

	porta, erroPorta := lerPorta(valores[ChavePorta])
	nivel, erroNivel := lerNivel(valores[ChaveNivelLog])
	pasta := valores[ChavePastaDados]
	var erroPasta error
	if pasta == "" {
		erroPasta = fmt.Errorf("%s: informe a pasta de dados", ChavePastaDados)
	}
	if err := errors.Join(erroPorta, erroPasta, erroNivel); err != nil {
		return Config{}, err
	}

	if err := prepararPasta(pasta); err != nil {
		return Config{}, fmt.Errorf("%s: %w", ChavePastaDados, err)
	}
	return Config{PastaDados: pasta, NivelLog: nivel, Porta: porta}, nil
}

func lerArquivo(arquivo string) (map[string]string, error) {
	info, err := os.Stat(arquivo)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler a configuração: %w", err)
	}
	err = exigirPrivado(arquivo, info)
	if err != nil {
		return nil, err
	}

	valores, err := godotenv.Read(arquivo)
	if err != nil {
		// O erro do godotenv cita o conteúdo do arquivo, que pode ter credenciais (RNF07).
		return nil, fmt.Errorf("%s: não foi possível ler; use uma linha CHAVE=valor por item", arquivo)
	}
	return valores, nil
}

func lerPorta(valor string) (uint16, error) {
	porta, err := strconv.ParseUint(valor, baseDecimal, bitsDaPorta)
	if err != nil || porta == 0 {
		return 0, fmt.Errorf("%s: %q não é uma porta; use um número de 1 a 65535", ChavePorta, valor)
	}
	return uint16(porta), nil
}

func lerNivel(valor string) (slog.Level, error) {
	var nivel slog.Level
	if err := nivel.UnmarshalText([]byte(valor)); err != nil {
		return 0, fmt.Errorf("%s: %q não é um nível; use DEBUG, INFO, WARN ou ERROR", ChaveNivelLog, valor)
	}
	return nivel, nil
}

func prepararPasta(pasta string) error {
	if err := os.MkdirAll(pasta, permissaoDaPasta); err != nil {
		return fmt.Errorf("criar a pasta: %w", err)
	}
	info, err := os.Stat(pasta)
	if err != nil {
		return fmt.Errorf("conferir a pasta: %w", err)
	}
	return exigirPrivado(pasta, info)
}

// exigirPrivado recusa o que outros usuários da máquina conseguem acessar (RNF06).
func exigirPrivado(caminho string, info fs.FileInfo) error {
	if info.Mode().Perm()&acessoDeOutros != 0 {
		return fmt.Errorf("%s está acessível a outros usuários; rode chmod go= %q", caminho, caminho)
	}
	return nil
}
