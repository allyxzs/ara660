package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 660 — Classificador de Documentos
Notas, contratos e recibos separados sozinhos, num arquivo de aço com
gavetas rotuladas por tipo — e uma gaveta de revisão para os ambíguos.

Uso:
  ara660 demo                          classifica os 8 documentos fictícios da demo
  ara660 classificar <arquivo.json>    classifica os seus documentos (JSON)
  ara660 serve [porta]                 arquivo de aço web em http://127.0.0.1:6600
  ara660 grafico [arquivo]             gaveteiro SVG da demo
                                       (padrão: assets/grafico.svg)
  ara660 versao                        mostra a versão
  ara660 help                          esta ajuda

Formato do JSON de entrada:
  {"documentos": [{"nome": "boleto.txt", "texto": "BOLETO ... vencimento ..."}]}

Tipos: nota, contrato, recibo, boleto e outro. Cada classificação lista
os sinais encontrados com pesos; a confiança (0–100) é
100 × vencedor / (vencedor + segundo + 15). Confiança abaixo de 60,
margem abaixo de 15 ou sinais fracos mandam o documento para a fila de
revisão. CPF, CNPJ e números longos saem sempre mascarados (••••1234).
Tudo roda nesta máquina: sem nuvem, sem telemetria, sem rede externa.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 660 Classificador de Documentos %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "classificar":
		if err := comandoClassificar(args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6600
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func comandoClassificar(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("informe o arquivo JSON (ex.: exemplo/documentos.json)")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	res, err := classificarLote(dados)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
