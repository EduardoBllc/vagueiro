package config_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EduardoBllc/vagueiro/api/internal/config"
)

const (
	soDono          = 0o600
	leituraDeOutros = 0o044
)

// semAmbiente impede que uma variável exportada no shell leve o teste à pasta de produção (RNF03).
func semAmbiente(t *testing.T) {
	t.Helper()
	for _, chave := range []string{config.ChavePorta, config.ChavePastaDados, config.ChaveNivelLog} {
		// O Setenv faz o teste restaurar o valor original ao terminar.
		t.Setenv(chave, "")
		if err := os.Unsetenv(chave); err != nil {
			t.Fatal(err)
		}
	}
}

func escrever(t *testing.T, conteudo string) string {
	t.Helper()
	arquivo := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(arquivo, []byte(conteudo), soDono); err != nil {
		t.Fatal(err)
	}
	return arquivo
}

func abrirParaOutros(t *testing.T, caminho string) {
	t.Helper()
	info, err := os.Stat(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(caminho, info.Mode().Perm()|leituraDeOutros); err != nil {
		t.Fatal(err)
	}
}

func conteudoValido(pasta string) string {
	return config.ChavePorta + "=7071\n" +
		config.ChavePastaDados + "=" + pasta + "\n" +
		config.ChaveNivelLog + "=WARN\n"
}

// RNF06, RNF24
func TestAmbienteVenceOArquivo(t *testing.T) {
	semAmbiente(t)
	pasta := filepath.Join(t.TempDir(), "dados")
	arquivo := escrever(t, conteudoValido(pasta))
	t.Setenv(config.ChavePorta, "7072")

	obtida, err := config.Carregar(arquivo)
	if err != nil {
		t.Fatal(err)
	}

	esperada := config.Config{PastaDados: pasta, NivelLog: slog.LevelWarn, Porta: 7072}
	if obtida != esperada {
		t.Errorf("config = %+v, esperada %+v", obtida, esperada)
	}
	info, err := os.Stat(pasta)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("permissão da pasta de dados = %o, esperada 700", info.Mode().Perm())
	}
}

// RNF24
func TestSemArquivoUsaSoOAmbiente(t *testing.T) {
	semAmbiente(t)
	t.Setenv(config.ChavePorta, "7071")
	t.Setenv(config.ChavePastaDados, filepath.Join(t.TempDir(), "dados"))
	t.Setenv(config.ChaveNivelLog, "INFO")

	if _, err := config.Carregar(filepath.Join(t.TempDir(), "inexistente")); err != nil {
		t.Fatal(err)
	}
}

// RNF24
func TestValorInvalidoCitaAChave(t *testing.T) {
	semAmbiente(t)
	casos := map[string]struct{ chave, valor string }{
		"porta vazia":         {config.ChavePorta, ""},
		"porta não numérica":  {config.ChavePorta, "abc"},
		"porta zero":          {config.ChavePorta, "0"},
		"porta alta demais":   {config.ChavePorta, "65536"},
		"pasta vazia":         {config.ChavePastaDados, ""},
		"pasta não é criável": {config.ChavePastaDados, "/dev/null/dados"},
		"nível vazio":         {config.ChaveNivelLog, ""},
		"nível desconhecido":  {config.ChaveNivelLog, "tudo"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			arquivo := escrever(t, conteudoValido(filepath.Join(t.TempDir(), "dados")))
			t.Setenv(caso.chave, caso.valor)

			_, err := config.Carregar(arquivo)
			if err == nil || !strings.Contains(err.Error(), caso.chave) {
				t.Errorf("erro = %v, esperado um que cite %s", err, caso.chave)
			}
		})
	}
}

// RNF06
func TestRecusaArquivoAcessivelAOutros(t *testing.T) {
	semAmbiente(t)
	arquivo := escrever(t, conteudoValido(filepath.Join(t.TempDir(), "dados")))
	abrirParaOutros(t, arquivo)
	if _, err := config.Carregar(arquivo); err == nil {
		t.Error("aceitou configuração legível por outros usuários")
	}
}

// RNF06
func TestRecusaPastaAcessivelAOutros(t *testing.T) {
	semAmbiente(t)
	pasta := t.TempDir()
	abrirParaOutros(t, pasta)
	if _, err := config.Carregar(escrever(t, conteudoValido(pasta))); err == nil {
		t.Error("aceitou pasta de dados acessível a outros usuários")
	}
}

// RNF07
func TestErroDeFormatoNaoMostraOConteudo(t *testing.T) {
	semAmbiente(t)
	const segredo = "senha-secreta"
	valido := conteudoValido(filepath.Join(t.TempDir(), "dados"))
	_, err := config.Carregar(escrever(t, valido+"chave invalida "+segredo+"\n"))
	if err == nil {
		t.Fatal("aceitou arquivo fora do formato")
	}
	if strings.Contains(err.Error(), segredo) {
		t.Errorf("o erro mostra o conteúdo do arquivo: %v", err)
	}
}
