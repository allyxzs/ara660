package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Classificador de documentos de texto por sinais explicáveis.
//
// Cada tipo (nota, contrato, recibo, boleto) tem uma lista de frases-
// sinal com pesos. Um sinal conta uma única vez por documento, mesmo
// que a frase se repita. A pontuação de um tipo é a soma dos pesos dos
// sinais encontrados; o nome do arquivo também rende um sinal fraco
// (peso 8) quando contém a palavra do tipo.
//
// Confiança (0–100), documentada e determinística:
//
//	confiança = 100 × vencedor / (vencedor + segundo + 15)
//
// ou seja: cresce com a força do vencedor e cai quando o segundo
// colocado encosta. Sem nenhum sinal forte (vencedor < 15) o documento
// é "outro": confiança 68 se o texto tem corpo (15+ palavras — a
// ausência de sinais num texto de verdade é evidência), ou 35 se é um
// bilhete curto demais para concluir qualquer coisa.
//
// Fila de revisão: confiança < 60, margem (vencedor − segundo) < 15 ou
// vencedor fraco (< 25). Documento em revisão guarda o tipo tentativo,
// mas vai para a gaveta de revisão, não para a gaveta do tipo.

type Documento struct {
	Nome  string `json:"nome"`
	Texto string `json:"texto"`
}

type Entrada struct {
	Documentos []Documento `json:"documentos"`
}

type Sinal struct {
	Tipo  string `json:"tipo"`
	Sinal string `json:"sinal"`
	Peso  int    `json:"peso"`
}

type Pontuacao struct {
	Tipo   string `json:"tipo"`
	Pontos int    `json:"pontos"`
}

type Classificacao struct {
	Nome                      string      `json:"nome"`
	Tipo                      string      `json:"tipo"`
	Rotulo                    string      `json:"rotulo"`
	Gaveta                    string      `json:"gaveta"`
	Confianca                 int         `json:"confianca"`
	Margem                    int         `json:"margem"`
	Pontuacoes                []Pontuacao `json:"pontuacoes"`
	Sinais                    []Sinal     `json:"sinais"`
	Valor                     string      `json:"valor,omitempty"`
	Data                      string      `json:"data,omitempty"`
	Vencimento                string      `json:"vencimento,omitempty"`
	IdentificadoresMascarados []string    `json:"identificadores_mascarados"`
	TrechoMascarado           string      `json:"trecho_mascarado"`
	Revisao                   bool        `json:"revisao"`
	MotivoRevisao             string      `json:"motivo_revisao,omitempty"`
}

type Contagem struct {
	Tipo       string `json:"tipo"`
	Rotulo     string `json:"rotulo"`
	Arquivados int    `json:"arquivados"`
	Total      int    `json:"total"`
}

type Resultado struct {
	Total       int             `json:"total"`
	Arquivados  int             `json:"arquivados"`
	Contagens   []Contagem      `json:"contagens"`
	Documentos  []Classificacao `json:"documentos"`
	FilaRevisao []string        `json:"fila_revisao"`
	Explicacao  string          `json:"explicacao"`
}

var tipos = []struct{ id, rotulo string }{
	{"nota", "Notas fiscais"},
	{"contrato", "Contratos"},
	{"recibo", "Recibos"},
	{"boleto", "Boletos"},
	{"outro", "Outros"},
}

func rotuloTipo(id string) string {
	for _, t := range tipos {
		if t.id == id {
			return t.rotulo
		}
	}
	return id
}

// regra: frase já normalizada (sem acento, minúsculas), peso e o
// rótulo legível que aparece na explicação.
type regra struct {
	frase  string
	peso   int
	rotulo string
}

var regras = map[string][]regra{
	"nota": {
		{"nota fiscal", 35, "“nota fiscal”"},
		{"danfe", 30, "DANFE"},
		{"nf e", 30, "NF-e"},
		{"chave de acesso", 18, "chave de acesso"},
		{"cfop", 16, "CFOP"},
		{"natureza da operacao", 14, "natureza da operação"},
		{"icms", 14, "ICMS"},
		{"discriminacao dos servicos", 14, "discriminação dos serviços"},
		{"valor total da nota", 20, "valor total da nota"},
		{"emitente", 12, "emitente"},
		{"destinatario", 12, "destinatário"},
		{"iss retido", 12, "ISS retido"},
		{"inscricao estadual", 10, "inscrição estadual"},
		{"tomador", 10, "tomador (de serviços)"},
		{"prestador", 8, "prestador"},
	},
	"contrato": {
		{"clausula", 24, "cláusula"},
		{"contratante", 20, "contratante"},
		{"contratada", 20, "contratada"},
		{"objeto do contrato", 20, "objeto do contrato"},
		{"contrato", 18, "“contrato”"},
		{"vigencia", 14, "vigência"},
		{"rescisao", 14, "rescisão"},
		{"foro", 12, "foro"},
		{"testemunhas", 12, "testemunhas"},
		{"assinam", 10, "as partes assinam"},
		{"multa contratual", 12, "multa contratual"},
		{"partes", 6, "“as partes”"},
	},
	"recibo": {
		{"recibo", 28, "“recibo”"},
		{"recebi de", 26, "“recebi de”"},
		{"recebemos de", 26, "“recebemos de”"},
		{"quitacao", 18, "quitação"},
		{"importancia de", 16, "“a importância de”"},
		{"referente ao pagamento", 12, "referente ao pagamento"},
		{"valor recebido", 12, "valor recebido"},
		{"por extenso", 8, "valor por extenso"},
	},
	"boleto": {
		{"linha digitavel", 30, "linha digitável"},
		{"boleto", 26, "“boleto”"},
		{"codigo de barras", 20, "código de barras"},
		{"nosso numero", 18, "nosso número"},
		{"vencimento", 16, "vencimento"},
		{"beneficiario", 16, "beneficiário"},
		{"pagador", 14, "pagador"},
		{"multa apos", 10, "multa após o vencimento"},
		{"juros de mora", 10, "juros de mora"},
		{"valor do documento", 10, "valor do documento"},
	},
}

const pesoNomeArquivo = 8

// normalizar: minúsculas, sem acentos, só letras/dígitos/espaço.
func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		r = semAcento(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func semAcento(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	}
	return r
}

func contemFrase(textoNorm, frase string) bool {
	return strings.Contains(" "+textoNorm+" ", " "+frase+" ")
}

// classificarUm é o núcleo: um documento → tipo, confiança, sinais,
// valor/data extraídos e decisão de revisão.
func classificarUm(doc Documento) Classificacao {
	textoNorm := normalizar(doc.Texto)
	nomeNorm := normalizar(doc.Nome)

	pontos := map[string]int{}
	sinais := []Sinal{}
	for _, t := range tipos[:4] { // "outro" não tem sinais: é a ausência deles
		for _, r := range regras[t.id] {
			if contemFrase(textoNorm, r.frase) {
				pontos[t.id] += r.peso
				sinais = append(sinais, Sinal{Tipo: t.id, Sinal: r.rotulo, Peso: r.peso})
			}
		}
		if contemFrase(nomeNorm, t.id) {
			pontos[t.id] += pesoNomeArquivo
			sinais = append(sinais, Sinal{Tipo: t.id,
				Sinal: "nome do arquivo contém “" + t.id + "”", Peso: pesoNomeArquivo})
		}
	}
	sort.Slice(sinais, func(i, j int) bool {
		if sinais[i].Peso != sinais[j].Peso {
			return sinais[i].Peso > sinais[j].Peso
		}
		if sinais[i].Tipo != sinais[j].Tipo {
			return sinais[i].Tipo < sinais[j].Tipo
		}
		return sinais[i].Sinal < sinais[j].Sinal
	})

	// Vencedor e segundo colocado (empate: ordem fixa dos tipos).
	vencedor, segundo := "", 0
	for _, t := range tipos[:4] {
		if vencedor == "" || pontos[t.id] > pontos[vencedor] {
			segundo = 0
			if vencedor != "" {
				segundo = pontos[vencedor]
			}
			vencedor = t.id
		} else if pontos[t.id] > segundo {
			segundo = pontos[t.id]
		}
	}
	melhor := pontos[vencedor]
	margem := melhor - segundo
	palavras := len(strings.Fields(textoNorm))

	c := Classificacao{
		Nome:                      mascarar(doc.Nome),
		Sinais:                    sinais,
		IdentificadoresMascarados: identificadoresMascarados(doc.Texto),
		TrechoMascarado:           trechoMascarado(doc.Texto),
	}
	for _, t := range tipos {
		c.Pontuacoes = append(c.Pontuacoes, Pontuacao{Tipo: t.id, Pontos: pontos[t.id]})
	}
	c.Valor, c.Data, c.Vencimento = extrair(doc.Texto)

	switch {
	case melhor < 15:
		// Nenhum sinal forte: gaveta "outros" (ou revisão, se curto).
		c.Tipo = "outro"
		c.Margem = margem
		if palavras >= 15 {
			c.Confianca = 68
		} else {
			c.Confianca = 35
			c.Revisao = true
			c.MotivoRevisao = "texto curto demais e sem sinais: não dá para concluir o tipo"
		}
	default:
		c.Tipo = vencedor
		c.Margem = margem
		c.Confianca = int(100*float64(melhor)/float64(melhor+segundo+15) + 0.5)
		var motivos []string
		if c.Confianca < 60 {
			motivos = append(motivos, fmt.Sprintf("confiança %d%% abaixo de 60%%", c.Confianca))
		}
		if margem < 15 {
			motivos = append(motivos, fmt.Sprintf("margem de só %d pontos sobre o segundo tipo", margem))
		}
		if melhor < 25 {
			motivos = append(motivos, fmt.Sprintf("sinais fracos (vencedor com %d pontos)", melhor))
		}
		if len(motivos) > 0 {
			c.Revisao = true
			c.MotivoRevisao = strings.Join(motivos, "; ")
		}
	}
	c.Rotulo = rotuloTipo(c.Tipo)
	if c.Revisao {
		c.Gaveta = "revisao"
	} else {
		c.Gaveta = c.Tipo
	}
	if c.Sinais == nil {
		c.Sinais = []Sinal{}
	}
	if c.IdentificadoresMascarados == nil {
		c.IdentificadoresMascarados = []string{}
	}
	return c
}

// classificarLote valida a entrada e classifica todos os documentos,
// na ordem recebida (determinístico).
func classificarLote(dados []byte) (*Resultado, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var entrada Entrada
	if err := dec.Decode(&entrada); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if len(entrada.Documentos) == 0 {
		return nil, fmt.Errorf("informe ao menos um documento em \"documentos\"")
	}
	if len(entrada.Documentos) > 200 {
		return nil, fmt.Errorf("máximo de 200 documentos por lote (vieram %d)", len(entrada.Documentos))
	}
	res := &Resultado{
		Total:       len(entrada.Documentos),
		FilaRevisao: []string{},
		Explicacao:  "confiança = 100 × vencedor / (vencedor + segundo + 15); revisão quando confiança < 60, margem < 15 ou vencedor < 25 pontos; sem sinal forte (vencedor < 15) o documento é “outro”",
	}
	contagem := map[string]*Contagem{}
	for _, t := range tipos {
		res.Contagens = append(res.Contagens, Contagem{Tipo: t.id, Rotulo: t.rotulo})
	}
	for i := range res.Contagens {
		contagem[res.Contagens[i].Tipo] = &res.Contagens[i]
	}
	for i, doc := range entrada.Documentos {
		if strings.TrimSpace(doc.Nome) == "" {
			return nil, fmt.Errorf("documento %d sem \"nome\"", i+1)
		}
		if strings.TrimSpace(doc.Texto) == "" {
			return nil, fmt.Errorf("documento %q sem \"texto\"", doc.Nome)
		}
		if len(doc.Texto) > 200000 {
			return nil, fmt.Errorf("documento %q com texto maior que 200 mil caracteres", doc.Nome)
		}
		c := classificarUm(doc)
		res.Documentos = append(res.Documentos, c)
		contagem[c.Tipo].Total++
		if c.Revisao {
			res.FilaRevisao = append(res.FilaRevisao, c.Nome)
		} else {
			contagem[c.Tipo].Arquivados++
			res.Arquivados++
		}
	}
	return res, nil
}

// --- Extração de valor e datas -------------------------------------------

var (
	reValorRotulado = regexp.MustCompile(`(?i)(valor total da nota|valor total|valor do documento|import[âa]ncia de|valor mensal|valor)\D{0,24}?R\$\s*([0-9]{1,3}(?:\.[0-9]{3})*,[0-9]{2}|[0-9]+,[0-9]{2})`)
	reValor         = regexp.MustCompile(`R\$\s*([0-9]{1,3}(?:\.[0-9]{3})*,[0-9]{2}|[0-9]+,[0-9]{2})`)
	reVencimento    = regexp.MustCompile(`(?i)vencimento\D{0,24}?([0-9]{2}/[0-9]{2}/[0-9]{4})`)
	reDataRotulada  = regexp.MustCompile(`(?i)(emiss[ãa]o|data)\D{0,24}?([0-9]{2}/[0-9]{2}/[0-9]{4})`)
	reData          = regexp.MustCompile(`\b([0-9]{2}/[0-9]{2}/[0-9]{4})\b`)
	reDataISO       = regexp.MustCompile(`\b([0-9]{4})-([0-9]{2})-([0-9]{2})\b`)
)

// extrair devolve valor (R$ rotulado, senão o maior), data principal e
// vencimento, quando existirem no texto.
func extrair(texto string) (valor, data, vencimento string) {
	if m := reValorRotulado.FindStringSubmatch(texto); m != nil {
		valor = "R$ " + m[2]
	} else {
		maior := -1
		for _, m := range reValor.FindAllStringSubmatch(texto, -1) {
			if centavos := paraCentavos(m[1]); centavos > maior {
				maior, valor = centavos, "R$ "+m[1]
			}
		}
	}
	if m := reVencimento.FindStringSubmatch(texto); m != nil && dataValida(m[1]) {
		vencimento = m[1]
	}
	if m := reDataRotulada.FindStringSubmatch(texto); m != nil && dataValida(m[2]) {
		data = m[2]
	} else {
		for _, m := range reData.FindAllStringSubmatch(texto, -1) {
			if dataValida(m[1]) {
				data = m[1]
				break
			}
		}
		if data == "" {
			if m := reDataISO.FindStringSubmatch(texto); m != nil {
				candidata := m[3] + "/" + m[2] + "/" + m[1]
				if dataValida(candidata) {
					data = candidata
				}
			}
		}
	}
	return valor, data, vencimento
}

func paraCentavos(s string) int {
	s = strings.ReplaceAll(s, ".", "")
	partes := strings.Split(s, ",")
	reais, _ := strconv.Atoi(partes[0])
	centavos := 0
	if len(partes) == 2 {
		centavos, _ = strconv.Atoi(partes[1])
	}
	return reais*100 + centavos
}

func dataValida(s string) bool {
	p := strings.Split(s, "/")
	if len(p) != 3 {
		return false
	}
	dia, _ := strconv.Atoi(p[0])
	mes, _ := strconv.Atoi(p[1])
	ano, _ := strconv.Atoi(p[2])
	return ano >= 1900 && ano <= 2100 && mes >= 1 && mes <= 12 && dia >= 1 && dia <= 31
}

// --- Máscara de identificadores ------------------------------------------
//
// CPF, CNPJ e sequências longas de dígitos (linha digitável, chave de
// acesso, nosso número…) nunca saem crus: viram •••• + últimos 4
// dígitos. Datas (dd/mm/aaaa) e valores não são mascarados.

var (
	reCNPJ        = regexp.MustCompile(`\b[0-9]{2}\.[0-9]{3}\.[0-9]{3}/[0-9]{4}-[0-9]{2}\b`)
	reCPF         = regexp.MustCompile(`\b[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}\b`)
	reSequencia   = regexp.MustCompile(`[0-9][0-9 .\-/]{6,}[0-9]`)
	reLongo       = regexp.MustCompile(`\b[0-9]{8,}\b`)
	reDataFormato = regexp.MustCompile(`^[0-9]{2}/[0-9]{2}/[0-9]{4}$`)
)

func mascaraDigitos(s string) string {
	digitos := ""
	for _, r := range s {
		if unicode.IsDigit(r) {
			digitos += string(r)
		}
	}
	if len(digitos) <= 4 {
		return "••••"
	}
	return "••••" + digitos[len(digitos)-4:]
}

func mascarar(s string) string {
	s = reCNPJ.ReplaceAllStringFunc(s, mascaraDigitos)
	s = reCPF.ReplaceAllStringFunc(s, mascaraDigitos)
	s = reSequencia.ReplaceAllStringFunc(s, func(seq string) string {
		aparada := strings.TrimSpace(seq)
		if reDataFormato.MatchString(aparada) {
			return seq
		}
		n := 0
		for _, r := range seq {
			if unicode.IsDigit(r) {
				n++
			}
		}
		if n >= 9 {
			return mascaraDigitos(seq)
		}
		return seq
	})
	s = reLongo.ReplaceAllStringFunc(s, mascaraDigitos)
	return s
}

// identificadoresMascarados lista o que foi encontrado (só mascarado),
// na ordem de aparição, sem repetir.
func identificadoresMascarados(texto string) []string {
	type achado struct {
		pos  int
		item string
	}
	var achados []achado
	for _, m := range reCNPJ.FindAllStringIndex(texto, -1) {
		achados = append(achados, achado{m[0], "CNPJ " + mascaraDigitos(texto[m[0]:m[1]])})
	}
	for _, m := range reCPF.FindAllStringIndex(texto, -1) {
		achados = append(achados, achado{m[0], "CPF " + mascaraDigitos(texto[m[0]:m[1]])})
	}
	// Sequências longas fora de CPF/CNPJ (linha digitável, chave…).
	mascarado := mascarar(texto)
	for _, m := range regexp.MustCompile(`••••[0-9]{4}`).FindAllStringIndex(mascarado, -1) {
		item := "número " + mascarado[m[0]:m[1]]
		jaTem := false
		for _, a := range achados {
			if strings.HasSuffix(a.item, mascarado[m[0]:m[1]]) {
				jaTem = true
			}
		}
		if !jaTem {
			achados = append(achados, achado{m[0], item})
		}
	}
	sort.Slice(achados, func(i, j int) bool { return achados[i].pos < achados[j].pos })
	vistos := map[string]bool{}
	var saida []string
	for _, a := range achados {
		if !vistos[a.item] {
			vistos[a.item] = true
			saida = append(saida, a.item)
		}
	}
	return saida
}

func trechoMascarado(texto string) string {
	limpo := strings.Join(strings.Fields(mascarar(texto)), " ")
	runas := []rune(limpo)
	if len(runas) > 180 {
		return string(runas[:180]) + "…"
	}
	return limpo
}
