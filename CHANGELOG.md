# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 660 — Classificador de Documentos (Go, só
  biblioteca padrão), da família 6xx de Automação & Integrações.
- Classificação de documentos de texto em nota fiscal, contrato,
  recibo, boleto e outro por sinais explicáveis com pesos (frases por
  tipo, busca sem acento/caixa, sinal repetido conta uma vez, nome do
  arquivo como sinal fraco de +8).
- Confiança 0–100 documentada (`100 × vencedor / (vencedor + segundo +
  15)`) e fila de revisão quando a confiança fica abaixo de 60, a
  margem sobre o segundo tipo é menor que 15 ou o vencedor é fraco;
  documento em revisão guarda tipo tentativo e motivo.
- Extração de valor em R$ (rotulado ou o maior do texto), data
  principal e vencimento; CPF, CNPJ e números longos sempre
  mascarados (••••1234) em CLI, API, página e gráfico.
- Arquivo de aço web em `127.0.0.1:6600`: gaveteiro vertical cinza
  com gavetas rotuladas por tipo (porta-etiquetas, puxadores, rebites),
  gaveta de revisão destacada e entreaberta, ficha de classificação e
  mesa de triagem chamando `/api/classificar`; API com
  `/api/health` e `/api/demo`.
- CLI `demo` (8 documentos fictícios: 7 arquivados, 1 na revisão),
  `classificar`, `serve`, `grafico`, `versao` e `help`; gráfico SVG
  (gaveteiro + ficha de confiança) gerado pelo próprio código,
  determinístico byte a byte.
