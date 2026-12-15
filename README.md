<p align="center">
  <img src="assets/demo.gif" width="820" alt="Arquivo de aço do ARA 660 arquivando os 8 documentos da demo: cada folha voa para a gaveta do seu tipo e a ambígua cai na gaveta de revisão amarela, que fica entreaberta">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Arquivo de aço cinza com gavetas rotuladas e a gaveta de revisão amarela entreaberta">
</p>

<h1 align="center">ARA 660 — Classificador de Documentos</h1>

<p align="center"><em>Notas, contratos e recibos separados sozinhos.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Gaveteiro de aço com as gavetas NOTAS FISCAIS 2, CONTRATOS 1, RECIBOS 1, BOLETOS 2, OUTROS 1 e REVISÃO 1, ao lado da ficha de classificação com a confiança de cada documento">
</p>

O **Classificador de Documentos** lê o texto dos seus documentos e os
separa em cinco gavetas — **nota fiscal, contrato, recibo, boleto e
outro** — usando **sinais explicáveis com pesos**: nada de caixa-preta,
cada classificação lista as frases encontradas (“linha digitável” +30,
“cláusula” +24, “recebi de” +26…) e a **confiança de 0 a 100**. Quando
o documento é ambíguo ou os sinais são fracos, ele não chuta: vai para
a **gaveta de revisão**, com o motivo escrito na ficha. De quebra, ele
extrai **valor em R$** e **data/vencimento** quando aparecem no texto,
e **mascara CPF, CNPJ e números longos** (••••1234) em todas as saídas.

É o agente **660** da família ARA **6xx de Automação & Integrações**:
Go só com a biblioteca padrão, rodando **na sua máquina**, sem nuvem,
sem conta, sem telemetria e sem rede externa. Seus documentos não
saem daqui — a interface web é um arquivo de aço de escritório, com
gavetas rotuladas que abrem ao clique, em `127.0.0.1:6600`.

## A demo conferida

`./bin/ara660 demo` classifica os 8 documentos fictícios de
[`exemplo/documentos.json`](exemplo/documentos.json) e imprime sempre
os mesmos valores, em qualquer máquina ou clone:

| Documento | Gaveta | Confiança | Extraído |
|---|---|---|---|
| nota-fiscal-papelaria.txt | Notas fiscais | **92%** | R$ 1.284,90 · 02/12/2026 · CNPJ ••••0190 |
| contrato-prestacao-servicos.txt | Contratos | **92%** | R$ 2.500,00 · 01/12/2026 · CPF ••••8909 |
| recibo-aluguel-dezembro.txt | Recibos | **89%** | R$ 1.800,00 · 05/12/2026 |
| boleto-condominio.txt | Boletos | **92%** | R$ 842,37 · vencimento 10/12/2026 |
| nota-servico-consultoria.txt | Notas fiscais | **88%** | R$ 3.200,00 · 03/12/2026 · CNPJ ••••0110 |
| boleto-energia.txt | Boletos | **90%** | R$ 213,48 · vencimento 15/12/2026 |
| convite-oficina.txt | Outros | **68%** | — |
| documento-escaneado-08.txt | **REVISÃO** (tentativo: Contratos) | **46%** | R$ 900,00 · 06/12/2026 |

**Placar: 8 documentos · 7 arquivados direto · 1 na fila de revisão.**
Por gaveta: Notas fiscais 2, Contratos 1 arquivado (de 2 com o tipo),
Recibos 1, Boletos 2, Outros 1, Revisão 1.

O documento escaneado é o caso interessante: ele mistura recibo e
contrato no mesmo texto. Os sinais somam **contrato 84 × recibo 82**
(cláusula +24, “contrato” +18, vigência +14, foro +12… contra
“recibo” +28, “recebi de” +26, “a importância de” +16…), margem de
só 2 pontos — então, em vez de arquivar no chute, o ARA 660 o manda
para a gaveta de revisão com o motivo: *confiança 46% abaixo de 60%;
margem de só 2 pontos sobre o segundo tipo*.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico gerado pelo próprio ARA 660: gaveteiro de aço com as contagens da demo e a ficha com a barra de confiança de cada documento, a do ambíguo em vermelho">
</p>

## Como ele decide

- Cada tipo tem uma lista de **frases-sinal com pesos** (a busca ignora
  acentos e maiúsculas; um sinal conta uma vez por documento, mesmo
  repetido). O nome do arquivo rende um sinal fraco (+8) quando
  contém a palavra do tipo.
- A **pontuação** de um tipo é a soma dos pesos encontrados. A
  **confiança** é `100 × vencedor / (vencedor + segundo + 15)`: cresce
  com a força do vencedor e cai quando o segundo colocado encosta.
- **Fila de revisão** quando a confiança fica abaixo de 60, a margem
  sobre o segundo tipo é menor que 15 pontos, ou o vencedor é fraco
  (menos de 25 pontos). O documento guarda o tipo tentativo e o motivo.
- Sem nenhum sinal forte (vencedor com menos de 15 pontos), o documento
  é **outro**: confiança 68 se o texto tem corpo (15+ palavras — a
  ausência de sinais num texto de verdade é evidência), ou 35 e revisão
  se é um bilhete curto demais para concluir qualquer coisa.
- **Extração**: valor em R$ rotulado (“valor total da nota”, “valor do
  documento”, “a importância de”…) ou, na falta, o maior valor do
  texto; data de emissão/data principal e vencimento em `dd/mm/aaaa`
  (datas ISO também são aceitas).
- **Máscara**: CPF, CNPJ, linha digitável, chave de acesso e qualquer
  sequência longa de dígitos aparecem só como `••••` + últimos 4
  dígitos — na CLI, na API, na página e no gráfico. Datas e valores
  não são mascarados.

## O formato de entrada

```json
{
  "documentos": [
    { "nome": "boleto.txt", "texto": "BOLETO ... linha digitável ... vencimento: 10/12/2026. Valor do documento: R$ 842,37." },
    { "nome": "recibo.txt", "texto": "RECIBO. Recebi de Ana a importância de R$ 450,00. Dou plena quitação." }
  ]
}
```

Até 200 documentos por lote, cada um com `nome` e `texto` (o texto já
extraído do PDF/OCR pela sua ferramenta favorita — o ARA 660 classifica
texto, não faz OCR).

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara660 demo                              # os 8 documentos fictícios, placar conferido
./bin/ara660 classificar exemplo/documentos.json   # classifica um lote seu (JSON completo)
./bin/ara660 serve                             # arquivo de aço em http://127.0.0.1:6600
./bin/ara660 grafico                           # regenera assets/grafico.svg
./bin/ara660 --help                            # ajuda completa
./bin/ara660 --version                         # ARA 660 Classificador de Documentos 1.0.0
make check                                     # vet + testes + gráfico (diff) + demo + exemplo
```

Na página, clique numa gaveta para abrir e ver a ficha dos documentos
dela (sinais, pesos, confiança, trecho mascarado), ou cole um
documento novo na **mesa de triagem** e veja em qual gaveta ele cai.

## API local

| Rota | O que faz |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara660","porta":6600,...}` |
| `GET /api/demo` | resultado completo da demo (contagens, documentos, fila de revisão) |
| `POST /api/classificar` | corpo `{"documentos":[{"nome":"...","texto":"..."}]}` → mesmo resultado completo |

Cada documento do resultado traz `tipo`, `gaveta` (o tipo, ou
`revisao`), `confianca`, `margem`, `pontuacoes` por tipo, `sinais`
com pesos, `valor`, `data`, `vencimento`,
`identificadores_mascarados`, `trecho_mascarado`, `revisao` e
`motivo_revisao`. O servidor escuta só em `127.0.0.1`, limita o corpo
a 1 MiB e responde com `Cache-Control: no-store`.

## Testes

```sh
make test    # go vet + go test ./... -count=1
```

15 testes cobrindo: classificação de cada um dos 5 tipos, ambíguo
caindo na revisão (margem 2, confiança 46), sinais somando a
pontuação e em ordem, sinal repetido contando uma vez, a fórmula da
confiança, bilhete curto e sinal fraco revisando, máscara de
CPF/CNPJ/linha digitável preservando data e valor, extração de
valor/data/vencimento, validação do lote, placar e determinismo da
demo, gráfico determinístico e o servidor via `httptest`
(página, health, demo, POST e erros).

## Privacidade

Tudo local e privado: nenhum documento é enviado para fora, nada é
gravado em disco pelo servidor, não há telemetria nem CDN (a página é
HTML/CSS/JS embutido no binário). Identificadores aparecem sempre
mascarados. A classificação é por sinais de texto — uma ajuda de
triagem, não uma decisão contábil ou jurídica: quem fecha a gaveta de
revisão é você.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
