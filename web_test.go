package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaArquivoDeAco(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{
		"ARA 660", "arquivo de aço", "gaveta", "NOTAS FISCAIS", "CONTRATOS",
		"RECIBOS", "BOLETOS", "OUTROS", "REVISÃO", "porta-etiqueta", "puxador",
		"rebite", "documento-escaneado-08.txt", "••••", "/api/classificar",
	} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	for _, cru := range []string{"123.456.789", "12.345.678", "23793.38128"} {
		if strings.Contains(corpo, cru) {
			t.Fatalf("página vazou identificador cru %q", cru)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("sem Cache-Control: no-store")
	}
}

func TestAPIHealthEDemo(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara660" || health["porta"] != float64(6600) {
		t.Fatalf("health inesperado: %v", health)
	}
	rec = requisitar(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo = %d", rec.Code)
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Total != 8 || res.Arquivados != 7 || len(res.FilaRevisao) != 1 {
		t.Fatalf("demo API: total %d arquivados %d fila %v", res.Total, res.Arquivados, res.FilaRevisao)
	}
}

func TestAPIClassificar(t *testing.T) {
	js := `{"documentos":[
		{"nome":"recibo.txt","texto":"RECIBO. Recebi de Ana a importância de R$ 450,00, referente ao pagamento. Dou plena quitação. CPF 123.456.789-09."},
		{"nome":"misto.txt","texto":"RECIBO E CONTRATO. Recebi de Paulo a importância de R$ 900,00 referente ao pagamento. As partes assinam este contrato, com cláusula de vigência e foro da capital."}]}`
	rec := requisitar(t, http.MethodPost, "/api/classificar", js)
	if rec.Code != http.StatusOK {
		t.Fatalf("classificar = %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "123.456.789") {
		t.Fatal("API vazou CPF cru")
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Documentos[0].Tipo != "recibo" || res.Documentos[0].Gaveta != "recibo" {
		t.Fatalf("primeiro documento: %+v", res.Documentos[0])
	}
	if !res.Documentos[1].Revisao || len(res.FilaRevisao) != 1 {
		t.Fatalf("ambíguo deveria ir para a fila: %+v fila %v", res.Documentos[1], res.FilaRevisao)
	}
	if len(res.Documentos[0].Sinais) == 0 {
		t.Fatal("classificação sem sinais explicáveis")
	}
}

func TestAPIErros(t *testing.T) {
	if rec := requisitar(t, http.MethodPost, "/api/classificar", `{"documentos":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("classificar vazio = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodPost, "/api/classificar", `{quebrado`); rec.Code != http.StatusBadRequest {
		t.Fatalf("classificar JSON quebrado = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodGet, "/api/classificar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET classificar = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodGet, "/rota-que-nao-existe", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodPost, "/", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / = %d", rec.Code)
	}
}
