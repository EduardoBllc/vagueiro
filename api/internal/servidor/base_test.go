package servidor_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

const (
	rotaPerfil = "/api/perfil"
	// Texto que nenhuma mensagem de erro nem o log podem mostrar.
	privado      = "privado"
	motivoDoLink = "endereço completo"
)

// cliente chama a api com um banco novo e guarda o log dela.
type cliente struct {
	app http.Handler
	log *bytes.Buffer
}

func novoCliente(t *testing.T) cliente {
	t.Helper()
	var log bytes.Buffer
	registro := slog.New(slog.NewTextHandler(&log, nil))
	return cliente{servidor.Novo(registro, abrirBanco(t, t.TempDir()), fstest.MapFS{}), &log}
}

func (c cliente) chamar(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	resposta := httptest.NewRecorder()
	requisicao := httptest.NewRequestWithContext(t.Context(), metodo, enderecoDoApp+caminho, strings.NewReader(corpo))
	c.app.ServeHTTP(resposta, requisicao)
	return resposta
}

// conferirCorpo compara o JSON da resposta com o esperado, sem depender da ordem dos campos.
func conferirCorpo(t *testing.T, resposta *httptest.ResponseRecorder, status int, esperado string) {
	t.Helper()
	if resposta.Code != status {
		t.Fatalf("status = %d, esperado %d: %s", resposta.Code, status, resposta.Body)
	}
	if !reflect.DeepEqual(lerJSON(t, resposta.Body.String()), lerJSON(t, esperado)) {
		t.Errorf("corpo = %s, esperado %s", resposta.Body, esperado)
	}
}

func lerJSON(t *testing.T, texto string) any {
	t.Helper()
	var lido any
	if err := json.Unmarshal([]byte(texto), &lido); err != nil {
		t.Fatalf("%q não é JSON: %v", texto, err)
	}
	return lido
}

// conferirRecusa exige o motivo legível e que o conteúdo enviado não apareça na resposta nem no log.
func (c cliente) conferirRecusa(t *testing.T, resposta *httptest.ResponseRecorder, status int, motivo string) {
	t.Helper()
	conferirErro(t, resposta, status)
	if !strings.Contains(resposta.Body.String(), motivo) {
		t.Errorf("corpo = %s, sem %q", resposta.Body, motivo)
	}
	if strings.Contains(resposta.Body.String()+c.log.String(), privado) {
		t.Errorf("o conteúdo aparece na resposta %s ou no log %s", resposta.Body, c.log)
	}
}

// RF02
func TestPerfilGravadoSubstituiOAnterior(t *testing.T) {
	const esperado = `{"nome": "Ana Souza", "links": ["https://exemplo.com/b"]}`
	c := novoCliente(t)
	conferirErro(t, c.chamar(t, http.MethodGet, rotaPerfil, ""), http.StatusNotFound)
	completo := `{"nome": "Ana", "titulo": "Desenvolvedora", "resumo": "Resumo", "email": "ana@exemplo.com",
		"telefone": "11 5555-0000", "local": "São Paulo/SP", "links": ["https://exemplo.com/a", "http://exemplo.com/b"]}`
	conferirCorpo(t, c.chamar(t, http.MethodPut, rotaPerfil, completo), http.StatusOK, completo)
	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaPerfil, ""), http.StatusOK, completo)

	gravado := c.chamar(t, http.MethodPut, rotaPerfil, `{"nome": " Ana Souza ", "titulo": " ", "links": ["https://exemplo.com/b"]}`)

	conferirCorpo(t, gravado, http.StatusOK, esperado)
	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaPerfil, ""), http.StatusOK, esperado)
}

// RNF07, RNF26
func TestPerfilInvalidoERecusadoComOMotivo(t *testing.T) {
	casos := map[string]struct {
		perfil string
		motivo string
	}{
		"sem nome":                 {`{"nome": " ", "links": []}`, "nome"},
		"e-mail inválido":          {`{"nome": "Ana", "email": "privado", "links": []}`, "e-mail"},
		"link que executa código":  {`{"nome": "Ana", "links": ["javascript:privado()"]}`, motivoDoLink},
		"link sem http":            {`{"nome": "Ana", "links": ["https://exemplo.com", "exemplo.com/privado"]}`, "2º link"},
		"campo com o tipo trocado": {`{"nome": ["privado"], "links": []}`, "formato"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)

			resposta := c.chamar(t, http.MethodPut, rotaPerfil, caso.perfil)

			c.conferirRecusa(t, resposta, http.StatusBadRequest, caso.motivo)
		})
	}
}

const (
	rotaExperiencias = "/api/experiencias"
	rotaProjetos     = "/api/projetos"
	rotaRealizacoes  = "/api/realizacoes"

	experienciaMinima = `{"cargo": "Dev", "empresa": "Exemplo", "inicio": "2024-01"}`
	projetoMinimo     = `{"nome": "App", "descricao": "Um app"}`
)

// criar grava um item e devolve a rota dele. Num banco novo, o primeiro item de cada tipo tem o id 1.
func (c cliente) criar(t *testing.T, rota, corpo string) string {
	t.Helper()
	resposta := c.chamar(t, http.MethodPost, rota, corpo)
	if resposta.Code != http.StatusCreated {
		t.Fatalf("criar em %s: status = %d: %s", rota, resposta.Code, resposta.Body)
	}
	var criado struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &criado); err != nil {
		t.Fatal(err)
	}
	return rota + "/" + strconv.FormatInt(criado.ID, 10)
}

// RF02, RN18
func TestItemPodeSerCriadoEditadoInativadoEReativado(t *testing.T) {
	casos := map[string]struct {
		rota, item      string
		novo, criado    string
		edicao, gravado string
	}{
		"experiência": {
			rota: rotaExperiencias,
			item: rotaExperiencias + "/2",
			novo: `{"cargo": " Dev ", "empresa": "Exemplo", "inicio": "2024-01", "fim": "2024-01", "descricao": "Texto",
				"contrato": "pj", "modalidade": "remoto", "local": "Recife/PE"}`,
			criado: `{"id": 2, "ativo": true, "cargo": "Dev", "empresa": "Exemplo", "inicio": "2024-01", "fim": "2024-01",
				"descricao": "Texto", "contrato": "pj", "modalidade": "remoto", "local": "Recife/PE"}`,
			edicao:  `"cargo": "Dev", "empresa": "Outra", "inicio": "2023-12", "fim": " "`,
			gravado: `"id": 2, "cargo": "Dev", "empresa": "Outra", "inicio": "2023-12"`,
		},
		"projeto": {
			rota: rotaProjetos,
			item: rotaProjetos + "/2",
			novo: `{"nome": "Site", "descricao": "Um site", "link": "https://exemplo.com", "inicio": "2024-01",
				"fim": "2024-02", "experienciaId": 1}`,
			criado: `{"id": 2, "ativo": true, "nome": "Site", "descricao": "Um site", "link": "https://exemplo.com",
				"inicio": "2024-01", "fim": "2024-02", "experienciaId": 1}`,
			edicao:  `"nome": "Loja", "descricao": "Uma loja"`,
			gravado: `"id": 2, "nome": "Loja", "descricao": "Uma loja"`,
		},
		"realização": {
			rota:    rotaRealizacoes,
			item:    rotaRealizacoes + "/1",
			novo:    `{"texto": "Fiz algo", "experienciaId": 1}`,
			criado:  `{"id": 1, "ativo": true, "texto": "Fiz algo", "experienciaId": 1}`,
			edicao:  `"texto": "Fiz mais", "projetoId": 1`,
			gravado: `"id": 1, "texto": "Fiz mais", "projetoId": 1`,
		},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)
			c.criar(t, rotaExperiencias, experienciaMinima)
			c.criar(t, rotaProjetos, projetoMinimo)

			criado := c.chamar(t, http.MethodPost, caso.rota, caso.novo)
			conferirCorpo(t, criado, http.StatusCreated, caso.criado)

			passos := []struct{ pedido, ativo string }{
				{`, "ativo": false`, "false"},
				// Sem o campo, a edição não muda o estado.
				{"", "false"},
				{`, "ativo": true`, "true"},
			}
			for _, passo := range passos {
				editado := c.chamar(t, http.MethodPut, caso.item, "{"+caso.edicao+passo.pedido+"}")
				conferirCorpo(t, editado, http.StatusOK, "{"+caso.gravado+`, "ativo": `+passo.ativo+"}")
			}
		})
	}
}

// RF02, RN18
func TestListaTrazOsItensInativosEAsExperienciasMaisRecentesPrimeiro(t *testing.T) {
	c := novoCliente(t)
	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaExperiencias, ""), http.StatusOK, "[]")
	c.criar(t, rotaExperiencias, experienciaMinima)
	c.criar(t, rotaExperiencias, `{"cargo": "Líder", "empresa": "Exemplo", "inicio": "2025-01", "ativo": false}`)

	lista := c.chamar(t, http.MethodGet, rotaExperiencias, "")

	conferirCorpo(t, lista, http.StatusOK, `[
		{"id": 2, "ativo": false, "cargo": "Líder", "empresa": "Exemplo", "inicio": "2025-01"},
		{"id": 1, "ativo": true, "cargo": "Dev", "empresa": "Exemplo", "inicio": "2024-01"}
	]`)
}

// RN19
func TestItemComOutrosLigadosSoERemovidoDepoisDeles(t *testing.T) {
	casos := map[string]struct {
		rota, item         string
		rotaLigado, ligado string
	}{
		"experiência com projeto":    {rotaExperiencias, experienciaMinima, rotaProjetos, `{"nome": "App", "descricao": "Um app", "experienciaId": 1}`},
		"experiência com realização": {rotaExperiencias, experienciaMinima, rotaRealizacoes, `{"texto": "Fiz", "experienciaId": 1}`},
		"projeto com realização":     {rotaProjetos, projetoMinimo, rotaRealizacoes, `{"texto": "Fiz", "projetoId": 1}`},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)
			item := c.criar(t, caso.rota, caso.item)
			ligado := c.criar(t, caso.rotaLigado, caso.ligado)

			c.conferirRecusa(t, c.chamar(t, http.MethodDelete, item, ""), http.StatusConflict, "ligados")

			for _, rota := range []string{ligado, item} {
				if resposta := c.chamar(t, http.MethodDelete, rota, ""); resposta.Code != http.StatusNoContent {
					t.Errorf("remover %s: status = %d, esperado %d", rota, resposta.Code, http.StatusNoContent)
				}
			}
			conferirCorpo(t, c.chamar(t, http.MethodGet, caso.rota, ""), http.StatusOK, "[]")
		})
	}
}

// RF02, RNF26
func TestItemInexistenteResponde404(t *testing.T) {
	c := novoCliente(t)

	c.conferirRecusa(t, c.chamar(t, http.MethodPut, rotaProjetos+"/9", projetoMinimo), http.StatusNotFound, "não existe")
	c.conferirRecusa(t, c.chamar(t, http.MethodDelete, rotaProjetos+"/9", ""), http.StatusNotFound, "não existe")
}

// RNF07, RNF26
func TestItemInvalidoERecusadoComOMotivo(t *testing.T) {
	casos := map[string]struct {
		rota, item, motivo string
	}{
		"experiência sem cargo":               {rotaExperiencias, `{"empresa": "privado", "inicio": "2024-01"}`, "cargo"},
		"experiência sem início":              {rotaExperiencias, `{"cargo": "privado", "empresa": "privado"}`, "início"},
		"mês que não existe":                  {rotaExperiencias, `{"cargo": "privado", "empresa": "privado", "inicio": "2024-13"}`, "ano e mês"},
		"fim antes do início":                 {rotaExperiencias, `{"cargo": "privado", "empresa": "privado", "inicio": "2024-02", "fim": "2024-01"}`, "antes do início"},
		"contrato fora dos previstos":         {rotaExperiencias, `{"cargo": "a", "empresa": "b", "inicio": "2024-01", "contrato": "privado"}`, "contrato"},
		"modalidade fora das previstas":       {rotaExperiencias, `{"cargo": "a", "empresa": "b", "inicio": "2024-01", "modalidade": "privado"}`, "modalidade"},
		"projeto sem descrição":               {rotaProjetos, `{"nome": "privado"}`, "descrição"},
		"projeto com link que executa código": {rotaProjetos, `{"nome": "a", "descricao": "b", "link": "javascript:privado()"}`, motivoDoLink},
		"projeto de experiência inexistente":  {rotaProjetos, `{"nome": "privado", "descricao": "b", "experienciaId": 9}`, "não existe"},
		"realização sem ligação":              {rotaRealizacoes, `{"texto": "privado"}`, "Ligue"},
		"realização ligada aos dois":          {rotaRealizacoes, `{"texto": "privado", "experienciaId": 1, "projetoId": 1}`, "Ligue"},
		"realização de projeto inexistente":   {rotaRealizacoes, `{"texto": "privado", "projetoId": 9}`, "não existe"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)

			resposta := c.chamar(t, http.MethodPost, caso.rota, caso.item)

			c.conferirRecusa(t, resposta, http.StatusBadRequest, caso.motivo)
			conferirCorpo(t, c.chamar(t, http.MethodGet, caso.rota, ""), http.StatusOK, "[]")
		})
	}
}
