package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// A demo classifica os 8 documentos fictícios de
// exemplo/documentos.json, embutidos no binário: mesmos valores em
// qualquer máquina, offline, sem relógio.

//go:embed exemplo/documentos.json
var documentosExemplo []byte

func demoResultado() *Resultado {
	res, err := classificarLote(documentosExemplo)
	if err != nil {
		panic("documentos de exemplo inválidos: " + err.Error())
	}
	return res
}

func rodarDemo() string {
	res := demoResultado()
	var b strings.Builder
	b.WriteString("ARA 660 — Classificador de Documentos · arquivo de aço\n")
	b.WriteString("Notas, contratos e recibos separados sozinhos (documentos fictícios da demo)\n\n")
	for _, d := range res.Documentos {
		destino := "gaveta " + d.Rotulo
		if d.Revisao {
			destino = "gaveta de REVISÃO (tentativo: " + d.Rotulo + ")"
		}
		fmt.Fprintf(&b, "%-34s → %-42s confiança %3d%%\n", d.Nome, destino, d.Confianca)
		detalhes := []string{}
		if d.Valor != "" {
			detalhes = append(detalhes, "valor "+d.Valor)
		}
		if d.Vencimento != "" {
			detalhes = append(detalhes, "vencimento "+d.Vencimento)
		} else if d.Data != "" {
			detalhes = append(detalhes, "data "+d.Data)
		}
		if len(d.IdentificadoresMascarados) > 0 {
			detalhes = append(detalhes, strings.Join(d.IdentificadoresMascarados, ", "))
		}
		if len(detalhes) > 0 {
			fmt.Fprintf(&b, "%-34s   %s\n", "", strings.Join(detalhes, " · "))
		}
		if d.Revisao {
			fmt.Fprintf(&b, "%-34s   motivo: %s\n", "", d.MotivoRevisao)
		}
	}
	b.WriteString("\nGavetas (arquivados / total com o tipo):\n")
	for _, c := range res.Contagens {
		fmt.Fprintf(&b, "  %-16s %d arquivado(s) de %d\n", c.Rotulo, c.Arquivados, c.Total)
	}
	fmt.Fprintf(&b, "  %-16s %d documento(s): %s\n", "REVISÃO",
		len(res.FilaRevisao), strings.Join(res.FilaRevisao, ", "))
	fmt.Fprintf(&b, "\nPlacar: %d documentos · %d arquivados direto · %d na fila de revisão\n",
		res.Total, res.Arquivados, len(res.FilaRevisao))
	b.WriteString("Sinais explicáveis: cada documento lista as frases encontradas e os pesos (veja a API ou classificar).\n")
	b.WriteString("CPF, CNPJ e números longos aparecem sempre mascarados (••••1234). Nada sai desta máquina.\n")
	return b.String()
}
