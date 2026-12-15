package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha o gaveteiro da demo: arquivo de aço com as seis
// gavetas rotuladas (cinco tipos + revisão destacada) e, ao lado, a
// confiança de cada documento. Determinístico byte a byte.
func graficoSVG() string {
	res := demoResultado()
	const largura, altura = 960, 500

	// Contagem por gaveta (revisão separada dos tipos).
	porGaveta := map[string]int{}
	for _, d := range res.Documentos {
		porGaveta[d.Gaveta]++
	}
	gavetas := []struct{ id, rotulo string }{
		{"nota", "NOTAS FISCAIS"},
		{"contrato", "CONTRATOS"},
		{"recibo", "RECIBOS"},
		{"boleto", "BOLETOS"},
		{"outro", "OUTROS"},
		{"revisao", "REVISÃO"},
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Arquivo de aço do ARA 660 com as gavetas da demo">`+"\n",
		largura, altura, largura, altura)
	b.WriteString(`<rect width="960" height="500" fill="#d8dcd2"/>` + "\n")
	b.WriteString(`<rect y="452" width="960" height="48" fill="#b9b3a4"/>` + "\n")
	fmt.Fprintf(&b, `<text x="480" y="40" text-anchor="middle" font-family="Georgia,serif" font-size="25" fill="#2e3436">ARA 660 — Classificador de Documentos</text>`+"\n")
	fmt.Fprintf(&b, `<text x="480" y="64" text-anchor="middle" font-family="monospace" font-size="13" fill="#5a625f">demo: %d documentos · %d arquivados direto · %d na fila de revisão</text>`+"\n",
		res.Total, res.Arquivados, len(res.FilaRevisao))

	// Corpo do arquivo de aço.
	b.WriteString(`<rect x="56" y="84" width="360" height="372" rx="8" fill="#8b9299" stroke="#4c5257" stroke-width="3"/>` + "\n")
	for i, g := range gavetas {
		y := 96 + i*58
		frente, etiqueta, texto := "#a7adb3", "#f4efdd", "#2e3436"
		desloca := 0
		if g.id == "revisao" {
			frente, etiqueta, texto = "#b9a06a", "#f7d774", "#4a3200"
			desloca = 16 // gaveta de revisão entreaberta
			// Folha espiando por cima da gaveta aberta.
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="300" height="26" fill="#fdfcf6" stroke="#c9c2ab" transform="rotate(-2 240 %d)"/>`+"\n",
				86+desloca, y-14, y)
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="336" height="50" rx="5" fill="%s" stroke="#565d63" stroke-width="2"/>`+"\n",
			68+desloca, y, frente)
		// Rebites nos cantos.
		for _, rx := range []int{78 + desloca, 394 + desloca} {
			for _, ry := range []int{y + 9, y + 41} {
				fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="3" fill="#6b7278" stroke="#454b50"/>`+"\n", rx, ry)
			}
		}
		// Porta-etiqueta com o rótulo datilografado e a contagem.
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="196" height="24" fill="%s" stroke="#7a7f72" stroke-width="2"/>`+"\n",
			138+desloca, y+7, etiqueta)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="14" font-weight="bold" letter-spacing="2" fill="%s">%s · %d</text>`+"\n",
			236+desloca, y+24, texto, g.rotulo, porGaveta[g.id])
		// Puxador.
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="104" height="9" rx="4" fill="#5d646b" stroke="#3f454b" stroke-width="2"/>`+"\n",
			184+desloca, y+37)
	}
	// Rodinhas / pés.
	b.WriteString(`<rect x="76" y="456" width="26" height="14" fill="#4c5257"/><rect x="370" y="456" width="26" height="14" fill="#4c5257"/>` + "\n")

	// Ficha ao lado: confiança de cada documento.
	b.WriteString(`<rect x="452" y="84" width="452" height="372" rx="4" fill="#fdfcf6" stroke="#c9c2ab" stroke-width="2"/>` + "\n")
	b.WriteString(`<rect x="452" y="84" width="452" height="34" fill="#e8e2cc"/>` + "\n")
	b.WriteString(`<text x="472" y="107" font-family="monospace" font-size="14" font-weight="bold" letter-spacing="2" fill="#4a4433">FICHA DE CLASSIFICAÇÃO — CONFIANÇA</text>` + "\n")
	for i, d := range res.Documentos {
		y := 146 + i*38
		cor := "#5b7a52"
		if d.Revisao {
			cor = "#c0392b"
		}
		fmt.Fprintf(&b, `<text x="472" y="%d" font-family="monospace" font-size="12" fill="#2e3436">%s</text>`+"\n",
			y, html.EscapeString(d.Nome))
		fmt.Fprintf(&b, `<rect x="472" y="%d" width="300" height="10" fill="#e3ddc8"/>`+"\n", y+6)
		fmt.Fprintf(&b, `<rect x="472" y="%d" width="%d" height="10" fill="%s"/>`+"\n",
			y+6, d.Confianca*3, cor)
		fmt.Fprintf(&b, `<text x="782" y="%d" font-family="monospace" font-size="12" font-weight="bold" fill="%s">%s %d%%</text>`+"\n",
			y+15, cor, html.EscapeString(d.Tipo), d.Confianca)
	}
	b.WriteString(`<text x="472" y="442" font-family="monospace" font-size="11" fill="#7a7460">vermelho = fila de revisão · CPF/CNPJ sempre ••••1234</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
