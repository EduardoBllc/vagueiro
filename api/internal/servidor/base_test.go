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
	privado       = "privado"
	motivoDaFalta = "não existe"
	motivoDoLink  = "endereço completo"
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
	rotaFormacoes    = "/api/formacoes"
	rotaCursos       = "/api/cursos"
	rotaIdiomas      = "/api/idiomas"
	rotaTecnologias  = "/api/tecnologias"
	rotaRessalvas    = "/api/ressalvas"

	experienciaMinima = `{"cargo": "Dev", "empresa": "Exemplo", "inicio": "2024-01"}`
	projetoMinimo     = `{"nome": "App", "descricao": "Um app"}`
	tecnologiaMinima  = `{"nome": "Go", "nivel": "basico", "uso": "estudo", "experiencias": [], "projetos": []}`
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

func (c cliente) remover(t *testing.T, rota string) {
	t.Helper()
	if resposta := c.chamar(t, http.MethodDelete, rota, ""); resposta.Code != http.StatusNoContent {
		t.Errorf("remover %s: status = %d, esperado %d", rota, resposta.Code, http.StatusNoContent)
	}
}

// RF02, RN02, RN18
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
		"formação": {
			rota: rotaFormacoes,
			item: rotaFormacoes + "/1",
			novo: `{"curso": "Computação", "instituicao": "Exemplo", "situacao": "em_andamento", "grau": "bacharelado",
				"inicio": "2024-02", "fim": "2027-12"}`,
			criado: `{"id": 1, "ativo": true, "curso": "Computação", "instituicao": "Exemplo", "situacao": "em_andamento",
				"grau": "bacharelado", "inicio": "2024-02", "fim": "2027-12"}`,
			edicao:  `"curso": "Computação", "instituicao": "Exemplo", "situacao": "interrompida", "inicio": "2024-02"`,
			gravado: `"id": 1, "curso": "Computação", "instituicao": "Exemplo", "situacao": "interrompida", "inicio": "2024-02"`,
		},
		"curso": {
			rota: rotaCursos,
			item: rotaCursos + "/1",
			novo: `{"nome": "SQL", "emissor": "Exemplo", "data": "2025-05", "cargaHoraria": 40, "link": "https://exemplo.com/c"}`,
			criado: `{"id": 1, "ativo": true, "nome": "SQL", "emissor": "Exemplo", "data": "2025-05", "cargaHoraria": 40,
				"link": "https://exemplo.com/c"}`,
			edicao:  `"nome": "SQL avançado", "emissor": "Exemplo"`,
			gravado: `"id": 1, "nome": "SQL avançado", "emissor": "Exemplo"`,
		},
		"idioma": {
			rota:    rotaIdiomas,
			item:    rotaIdiomas + "/1",
			novo:    `{"nome": "Inglês", "nivel": "avancado"}`,
			criado:  `{"id": 1, "ativo": true, "nome": "Inglês", "nivel": "avancado"}`,
			edicao:  `"nome": "Inglês", "nivel": "c1"`,
			gravado: `"id": 1, "nome": "Inglês", "nivel": "c1"`,
		},
		"tecnologia": {
			rota: rotaTecnologias,
			item: rotaTecnologias + "/1",
			novo: `{"nome": "Go", "nivel": "basico", "uso": "estudo", "experiencias": [1, 1], "projetos": [1]}`,
			criado: `{"id": 1, "ativo": true, "nome": "Go", "nivel": "basico", "uso": "estudo", "experiencias": [1],
				"projetos": [1]}`,
			edicao:  `"nome": "Go", "nivel": "avancado", "uso": "nao_declarar", "experiencias": [], "projetos": [1]`,
			gravado: `"id": 1, "nome": "Go", "nivel": "avancado", "uso": "nao_declarar", "experiencias": [], "projetos": [1]`,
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
				c.remover(t, rota)
			}
			conferirCorpo(t, c.chamar(t, http.MethodGet, caso.rota, ""), http.StatusOK, "[]")
		})
	}
}

// RF02, RNF26
func TestItemInexistenteResponde404(t *testing.T) {
	c := novoCliente(t)

	c.conferirRecusa(t, c.chamar(t, http.MethodPut, rotaProjetos+"/9", projetoMinimo), http.StatusNotFound, motivoDaFalta)
	c.conferirRecusa(t, c.chamar(t, http.MethodDelete, rotaProjetos+"/9", ""), http.StatusNotFound, motivoDaFalta)
}

// RN02, RNF07, RNF26
func TestItemInvalidoERecusadoComOMotivo(t *testing.T) {
	casos := map[string]struct {
		rota, item, motivo string
	}{
		"experiência sem cargo":                  {rotaExperiencias, `{"empresa": "privado", "inicio": "2024-01"}`, "cargo"},
		"experiência sem início":                 {rotaExperiencias, `{"cargo": "privado", "empresa": "privado"}`, "início"},
		"mês que não existe":                     {rotaExperiencias, `{"cargo": "privado", "empresa": "privado", "inicio": "2024-13"}`, "ano e mês"},
		"fim antes do início":                    {rotaExperiencias, `{"cargo": "privado", "empresa": "privado", "inicio": "2024-02", "fim": "2024-01"}`, "antes do início"},
		"contrato fora dos previstos":            {rotaExperiencias, `{"cargo": "a", "empresa": "b", "inicio": "2024-01", "contrato": "privado"}`, "contrato"},
		"modalidade fora das previstas":          {rotaExperiencias, `{"cargo": "a", "empresa": "b", "inicio": "2024-01", "modalidade": "privado"}`, "modalidade"},
		"projeto sem descrição":                  {rotaProjetos, `{"nome": "privado"}`, "descrição"},
		"projeto com link que executa código":    {rotaProjetos, `{"nome": "a", "descricao": "b", "link": "javascript:privado()"}`, motivoDoLink},
		"projeto de experiência inexistente":     {rotaProjetos, `{"nome": "privado", "descricao": "b", "experienciaId": 9}`, motivoDaFalta},
		"realização sem ligação":                 {rotaRealizacoes, `{"texto": "privado"}`, "Ligue"},
		"realização ligada aos dois":             {rotaRealizacoes, `{"texto": "privado", "experienciaId": 1, "projetoId": 1}`, "Ligue"},
		"realização de projeto inexistente":      {rotaRealizacoes, `{"texto": "privado", "projetoId": 9}`, motivoDaFalta},
		"formação sem situação":                  {rotaFormacoes, `{"curso": "privado", "instituicao": "b", "inicio": "2024-01"}`, "situação"},
		"grau fora dos previstos":                {rotaFormacoes, `{"curso": "a", "instituicao": "b", "inicio": "2024-01", "situacao": "concluida", "grau": "privado"}`, "grau"},
		"curso com data inválida":                {rotaCursos, `{"nome": "a", "emissor": "b", "data": "privado"}`, "A data"},
		"curso sem horas":                        {rotaCursos, `{"nome": "privado", "emissor": "b", "cargaHoraria": 0}`, "carga horária"},
		"curso com link sem http":                {rotaCursos, `{"nome": "a", "emissor": "b", "link": "privado"}`, motivoDoLink},
		"nível de idioma fora dos previstos":     {rotaIdiomas, `{"nome": "a", "nivel": "privado"}`, "nível"},
		"nível de tecnologia fora dos previstos": {rotaTecnologias, `{"nome": "a", "nivel": "fluente", "uso": "estudo"}`, "nível"},
		"uso fora dos previstos":                 {rotaTecnologias, `{"nome": "a", "nivel": "basico", "uso": "privado"}`, "uso"},
		"tecnologia de experiência inexistente":  {rotaTecnologias, `{"nome": "privado", "nivel": "basico", "uso": "estudo", "experiencias": [9]}`, motivoDaFalta},
		"ressalva sem texto":                     {rotaRessalvas, `{"texto": " "}`, "texto"},
		"ressalva de dois itens":                 {rotaRessalvas, `{"texto": "privado", "sobrePerfil": true, "cursoId": 1}`, "um item só"},
		"ressalva de item inexistente":           {rotaRessalvas, `{"texto": "privado", "cursoId": 9}`, motivoDaFalta},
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

// RF02, RNF07, RNF26
func TestNomeDeIdiomaEDeTecnologiaNaoSeRepete(t *testing.T) {
	casos := map[string]struct{ rota, primeiro, segundo, repetido string }{
		"nome de idioma": {
			rotaIdiomas, `{"nome": "Privado", "nivel": "a1"}`, `{"nome": "Outro", "nivel": "a1"}`, `{"nome": "privado", "nivel": "b1"}`,
		},
		"nome de tecnologia": {
			rotaTecnologias, `{"nome": "Privado", "nivel": "basico", "uso": "estudo"}`, tecnologiaMinima,
			`{"nome": "privado", "nivel": "avancado", "uso": "pessoal"}`,
		},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)
			c.criar(t, caso.rota, caso.primeiro)
			segundo := c.criar(t, caso.rota, caso.segundo)

			c.conferirRecusa(t, c.chamar(t, http.MethodPost, caso.rota, caso.repetido), http.StatusConflict, "este nome")
			c.conferirRecusa(t, c.chamar(t, http.MethodPut, segundo, caso.repetido), http.StatusConflict, "este nome")
		})
	}
}

// RF02
func TestRemoverExperienciaOuProjetoSoDesfazOVinculoComATecnologia(t *testing.T) {
	c := novoCliente(t)
	experiencia := c.criar(t, rotaExperiencias, experienciaMinima)
	projeto := c.criar(t, rotaProjetos, projetoMinimo)
	c.criar(t, rotaProjetos, projetoMinimo)
	c.criar(t, rotaTecnologias, `{"nome": "SQL", "nivel": "basico", "uso": "estudo", "experiencias": [1], "projetos": [2, 1]}`)
	c.criar(t, rotaTecnologias, tecnologiaMinima)

	c.remover(t, experiencia)
	c.remover(t, projeto)

	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaTecnologias, ""), http.StatusOK, `[
		{"id": 2, "ativo": true, "nome": "Go", "nivel": "basico", "uso": "estudo", "experiencias": [], "projetos": []},
		{"id": 1, "ativo": true, "nome": "SQL", "nivel": "basico", "uso": "estudo", "experiencias": [], "projetos": [2]}
	]`)
}

// RF02
func TestRessalvaPodeSerCriadaEditadaERemovida(t *testing.T) {
	c := novoCliente(t)
	c.criar(t, rotaProjetos, projetoMinimo)

	passos := []struct {
		metodo, rota, pedido string
		status               int
		gravada              string
	}{
		{http.MethodPost, rotaRessalvas, `{"texto": "Nada de gerência"}`, http.StatusCreated, `{"id": 1, "texto": "Nada de gerência", "sobrePerfil": false}`},
		{http.MethodPut, rotaRessalvas + "/1", `{"texto": "Sem foto", "sobrePerfil": true}`, http.StatusOK, `{"id": 1, "texto": "Sem foto", "sobrePerfil": true}`},
		{http.MethodPut, rotaRessalvas + "/1", `{"texto": "Foi em grupo", "projetoId": 1}`, http.StatusOK, `{"id": 1, "texto": "Foi em grupo", "sobrePerfil": false, "projetoId": 1}`},
	}
	for _, passo := range passos {
		conferirCorpo(t, c.chamar(t, passo.metodo, passo.rota, passo.pedido), passo.status, passo.gravada)
		conferirCorpo(t, c.chamar(t, http.MethodGet, rotaRessalvas, ""), http.StatusOK, "["+passo.gravada+"]")
	}

	c.remover(t, rotaRessalvas+"/1")
	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaRessalvas, ""), http.StatusOK, "[]")
}

// RN19
func TestRemoverItemRemoveSoAsRessalvasDele(t *testing.T) {
	casos := map[string]struct{ rota, item, ligacao string }{
		"experiência": {rotaExperiencias, `{"cargo": "Dev", "empresa": "Exemplo", "inicio": "2024-01"}`, "experienciaId"},
		"projeto":     {rotaProjetos, projetoMinimo, "projetoId"},
		"realização":  {rotaRealizacoes, `{"texto": "Fiz", "experienciaId": 1}`, "realizacaoId"},
		"formação": {
			rotaFormacoes, `{"curso": "a", "instituicao": "b", "situacao": "concluida", "inicio": "2020-01"}`, "formacaoId",
		},
		"curso":      {rotaCursos, `{"nome": "a", "emissor": "b"}`, "cursoId"},
		"idioma":     {rotaIdiomas, `{"nome": "a", "nivel": "a1"}`, "idiomaId"},
		"tecnologia": {rotaTecnologias, tecnologiaMinima, "tecnologiaId"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCliente(t)
			c.criar(t, rotaExperiencias, experienciaMinima)
			item := c.criar(t, caso.rota, caso.item)
			id := item[strings.LastIndex(item, "/")+1:]
			c.criar(t, rotaRessalvas, `{"texto": "Da base"}`)
			c.criar(t, rotaRessalvas, `{"texto": "Do item", "`+caso.ligacao+`": `+id+`}`)

			c.remover(t, item)

			conferirCorpo(t, c.chamar(t, http.MethodGet, rotaRessalvas, ""), http.StatusOK,
				`[{"id": 1, "texto": "Da base", "sobrePerfil": false}]`)
		})
	}
}

// RN19
func TestRemocaoRecusadaMantemAsRessalvas(t *testing.T) {
	c := novoCliente(t)
	experiencia := c.criar(t, rotaExperiencias, experienciaMinima)
	c.criar(t, rotaRealizacoes, `{"texto": "Fiz", "experienciaId": 1}`)
	c.criar(t, rotaRessalvas, `{"texto": "Em grupo", "experienciaId": 1}`)

	c.conferirRecusa(t, c.chamar(t, http.MethodDelete, experiencia, ""), http.StatusConflict, "ligados")

	conferirCorpo(t, c.chamar(t, http.MethodGet, rotaRessalvas, ""), http.StatusOK,
		`[{"id": 1, "texto": "Em grupo", "sobrePerfil": false, "experienciaId": 1}]`)
}
