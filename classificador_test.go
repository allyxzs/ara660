package main

import (
	"strings"
	"testing"
)

func TestClassificaCadaTipo(t *testing.T) {
	casos := []struct{ nome, texto, tipo string }{
		{"doc1.txt", "NOTA FISCAL ELETRÔNICA. DANFE, emitente e destinatário, CFOP 5102, ICMS, chave de acesso. Valor total da nota: R$ 100,00.", "nota"},
		{"doc2.txt", "CONTRATO. Contratante e contratada, cláusula de vigência, rescisão e foro. As partes assinam com testemunhas.", "contrato"},
		{"doc3.txt", "RECIBO. Recebi de Ana a importância de R$ 50,00, referente ao pagamento. Dou plena quitação.", "recibo"},
		{"doc4.txt", "BOLETO. Beneficiário e pagador, linha digitável, código de barras, nosso número. Vencimento: 10/01/2027.", "boleto"},
		{"doc5.txt", "Prezada equipe, o piquenique de sábado mudou para o parque central, perto do lago. Tragam frutas, suco e uma toalha grande para sentar na grama.", "outro"},
	}
	for _, c := range casos {
		got := classificarUm(Documento{Nome: c.nome, Texto: c.texto})
		if got.Tipo != c.tipo {
			t.Fatalf("%s: tipo = %q, esperado %q (pontuações %+v)", c.nome, got.Tipo, c.tipo, got.Pontuacoes)
		}
		if got.Revisao || got.Gaveta != c.tipo {
			t.Fatalf("%s: deveria arquivar direto na gaveta %q, veio gaveta %q revisão %v (%s)",
				c.nome, c.tipo, got.Gaveta, got.Revisao, got.MotivoRevisao)
		}
	}
}

func TestAmbiguoVaiParaRevisao(t *testing.T) {
	got := classificarUm(Documento{
		Nome:  "documento-escaneado-08.txt",
		Texto: "RECIBO E CONTRATO. Recebi de Paulo Ribeiro a importância de R$ 900,00 referente ao pagamento da primeira parcela. As partes assinam este contrato, com cláusula de vigência de seis meses e foro da capital. Data: 06/12/2026.",
	})
	if !got.Revisao || got.Gaveta != "revisao" {
		t.Fatalf("ambíguo deveria ir para revisão: %+v", got)
	}
	if got.Tipo != "contrato" || got.Margem != 2 || got.Confianca != 46 {
		t.Fatalf("tentativo/margem/confiança = %q/%d/%d, esperado contrato/2/46",
			got.Tipo, got.Margem, got.Confianca)
	}
	if !strings.Contains(got.MotivoRevisao, "margem") {
		t.Fatalf("motivo deveria citar a margem: %q", got.MotivoRevisao)
	}
}

func TestSinaisExplicaveisSomamPontuacao(t *testing.T) {
	got := classificarUm(Documento{
		Nome:  "boleto-condominio.txt",
		Texto: "BOLETO BANCÁRIO. Beneficiário: Condomínio. Pagador: unidade 42. Linha digitável abaixo. Vencimento: 10/12/2026.",
	})
	soma := 0
	for i, s := range got.Sinais {
		soma += s.Peso
		if i > 0 && got.Sinais[i-1].Peso < s.Peso {
			t.Fatalf("sinais fora de ordem decrescente: %+v", got.Sinais)
		}
	}
	var pontosBoleto int
	for _, p := range got.Pontuacoes {
		if p.Tipo == "boleto" {
			pontosBoleto = p.Pontos
		}
	}
	if soma != pontosBoleto {
		t.Fatalf("soma dos sinais %d != pontuação do boleto %d", soma, pontosBoleto)
	}
	achouNome := false
	for _, s := range got.Sinais {
		if strings.Contains(s.Sinal, "nome do arquivo") && s.Peso == pesoNomeArquivo {
			achouNome = true
		}
	}
	if !achouNome {
		t.Fatalf("sinal do nome do arquivo ausente: %+v", got.Sinais)
	}
}

func TestSinalRepetidoContaUmaVez(t *testing.T) {
	got := classificarUm(Documento{Nome: "x.txt", Texto: "boleto boleto boleto boleto"})
	if len(got.Sinais) != 1 || got.Pontuacoes[3].Pontos != 26 {
		t.Fatalf("sinal repetido deveria contar uma vez: %+v / %+v", got.Sinais, got.Pontuacoes)
	}
}

func TestConfiancaFormulaDocumentada(t *testing.T) {
	// recibo 28 + recebi de 26 + importância de 16 = 70 pontos, segundo 0:
	// confiança = 100×70/(70+0+15) = 82.
	got := classificarUm(Documento{Nome: "x.txt",
		Texto: "RECIBO. Recebi de Ana a importância de R$ 10,00."})
	if got.Tipo != "recibo" || got.Confianca != 82 {
		t.Fatalf("tipo/confiança = %q/%d, esperado recibo/82", got.Tipo, got.Confianca)
	}
}

func TestOutroCurtoESinalFracoVaoParaRevisao(t *testing.T) {
	curto := classificarUm(Documento{Nome: "bilhete.txt", Texto: "Oi, tudo bem? Até logo."})
	if curto.Tipo != "outro" || !curto.Revisao || curto.Confianca != 35 {
		t.Fatalf("bilhete curto: %+v", curto)
	}
	fraco := classificarUm(Documento{Nome: "aviso.txt", Texto: "Vencimento amanhã, não esqueça de pagar."})
	if fraco.Tipo != "boleto" || !fraco.Revisao {
		t.Fatalf("sinal fraco deveria revisar: %+v", fraco)
	}
}

func TestMascaraIdentificadores(t *testing.T) {
	texto := "CPF 123.456.789-09, CNPJ 12.345.678/0001-90, linha digitável " +
		"23793.38128 60007.827136 95000.063305 9 10170000018000, nosso número 12345678-9. " +
		"Vencimento: 10/12/2026. Valor: R$ 842,37."
	mascarado := mascarar(texto)
	for _, cru := range []string{"123.456.789", "12.345.678", "23793", "12345678"} {
		if strings.Contains(mascarado, cru) {
			t.Fatalf("mascarar vazou %q em %q", cru, mascarado)
		}
	}
	for _, preservado := range []string{"10/12/2026", "R$ 842,37", "••••"} {
		if !strings.Contains(mascarado, preservado) {
			t.Fatalf("mascarar deveria preservar %q em %q", preservado, mascarado)
		}
	}
	ids := identificadoresMascarados(texto)
	joined := strings.Join(ids, " ")
	if !strings.Contains(joined, "CPF ••••8909") || !strings.Contains(joined, "CNPJ ••••0190") {
		t.Fatalf("identificadores mascarados inesperados: %v", ids)
	}
}

func TestExtraiValorDataEVencimento(t *testing.T) {
	valor, data, vencimento := extrair(
		"Itens de R$ 10,00 e R$ 25,50. Valor total da nota: R$ 35,50. Emissão: 02/12/2026.")
	if valor != "R$ 35,50" || data != "02/12/2026" || vencimento != "" {
		t.Fatalf("extrair nota = %q/%q/%q", valor, data, vencimento)
	}
	valor, _, vencimento = extrair("Boleto. Vencimento: 15/12/2026. Pague R$ 213,48 ou R$ 300,00 com multa.")
	if valor != "R$ 300,00" || vencimento != "15/12/2026" {
		t.Fatalf("extrair boleto (maior valor) = %q/%q", valor, vencimento)
	}
	_, data, _ = extrair("Documento gerado em 2026-12-03 pelo sistema.")
	if data != "03/12/2026" {
		t.Fatalf("data ISO deveria virar dd/mm/aaaa: %q", data)
	}
	valor, data, vencimento = extrair("Convite para a festa de sábado, tragam bolo.")
	if valor != "" || data != "" || vencimento != "" {
		t.Fatalf("sem valor/data deveria vir vazio: %q/%q/%q", valor, data, vencimento)
	}
}

func TestLoteValidacao(t *testing.T) {
	invalidos := []string{
		`{}`,
		`{"documentos":[]}`,
		`{"documentos":[{"nome":"","texto":"oi"}]}`,
		`{"documentos":[{"nome":"a.txt","texto":"  "}]}`,
		`{"documentos":[{"nome":"a.txt","texto":"oi","extra":1}]}`,
		`não é json`,
	}
	for _, js := range invalidos {
		if _, err := classificarLote([]byte(js)); err == nil {
			t.Fatalf("lote inválido aceito: %s", js)
		}
	}
	res, err := classificarLote([]byte(
		`{"documentos":[{"nome":"recibo.txt","texto":"RECIBO. Recebi de Ana a importância de R$ 10,00. Dou quitação."}]}`))
	if err != nil || res.Total != 1 || res.Arquivados != 1 || len(res.FilaRevisao) != 0 {
		t.Fatalf("lote válido: %+v err=%v", res, err)
	}
}

func TestDemoPlacarEDeterminismo(t *testing.T) {
	res := demoResultado()
	if res.Total != 8 || res.Arquivados != 7 || len(res.FilaRevisao) != 1 ||
		res.FilaRevisao[0] != "documento-escaneado-08.txt" {
		t.Fatalf("placar da demo: total %d arquivados %d fila %v",
			res.Total, res.Arquivados, res.FilaRevisao)
	}
	esperado := map[string][2]int{ // tipo → {arquivados, total}
		"nota": {2, 2}, "contrato": {1, 2}, "recibo": {1, 1},
		"boleto": {2, 2}, "outro": {1, 1},
	}
	for _, c := range res.Contagens {
		if [2]int{c.Arquivados, c.Total} != esperado[c.Tipo] {
			t.Fatalf("contagem %s = %d/%d, esperado %v", c.Tipo, c.Arquivados, c.Total, esperado[c.Tipo])
		}
	}
	// Todos os 5 tipos aparecem na demo.
	vistos := map[string]bool{}
	for _, d := range res.Documentos {
		vistos[d.Tipo] = true
	}
	if len(vistos) != 5 {
		t.Fatalf("demo deveria cobrir os 5 tipos: %v", vistos)
	}
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"8 documentos", "7 arquivados", "1 na fila de revisão", "••••"} {
		if !strings.Contains(rodarDemo(), trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Fatal("graficoSVG não é determinístico")
	}
	for _, trecho := range []string{"NOTAS FISCAIS · 2", "REVISÃO · 1", "documento-escaneado-08.txt", "contrato 46%"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("grafico sem %q", trecho)
		}
	}
	if strings.Contains(a, "123.456.789") {
		t.Fatal("grafico vazou CPF cru")
	}
}
