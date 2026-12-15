package main

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// paginaHTML monta o arquivo de aço: gaveteiro vertical de aço cinza
// com gavetas rotuladas por tipo (porta-etiquetas, puxadores, rebites),
// gaveta de revisão destacada e entreaberta, ficha de classificação ao
// lado e uma mesa para classificar um documento novo via
// /api/classificar. Dados reais da demo, renderizados no servidor;
// identificadores sempre mascarados.
func paginaHTML() string {
	res := demoResultado()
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
	var gavetasHTML strings.Builder
	for _, g := range gavetas {
		classe := "gaveta"
		if g.id == "revisao" {
			classe += " revisao aberta"
		}
		fmt.Fprintf(&gavetasHTML, `<button type="button" class="%s" data-gaveta="%s" aria-label="Abrir gaveta %s">
<span class="rebite tl"></span><span class="rebite tr"></span><span class="rebite bl"></span><span class="rebite br"></span>
<span class="folha" aria-hidden="true"></span>
<span class="porta-etiqueta"><span class="etiqueta">%s · %d</span></span>
<span class="puxador" aria-hidden="true"></span>
</button>`, classe, g.id, html.EscapeString(g.rotulo), html.EscapeString(g.rotulo), porGaveta[g.id])
	}
	dadosJSON, _ := json.Marshal(res)
	dadosSeguros := strings.ReplaceAll(string(dadosJSON), "<", `\u003c`)

	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 660 — Classificador de Documentos</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: "Segoe UI", system-ui, sans-serif; color:#2e3436;
    background: linear-gradient(#cfd4c6 0 78%, #b9b3a4 78% 100%); min-height:100vh; }
  header { text-align:center; padding:26px 16px 6px; }
  header h1 { font-family: Georgia, "Times New Roman", serif; margin:0; font-size:34px; letter-spacing:.5px; }
  header p { margin:6px 0 0; font-style:italic; color:#4c5548; }
  .placa { display:inline-block; margin-top:12px; padding:5px 18px; background:#f4efdd;
    border:2px solid #7a7f72; box-shadow: inset 0 0 0 2px #fdfcf6, 0 2px 4px rgba(0,0,0,.25);
    font-family: ui-monospace, Menlo, Consolas, monospace; font-size:13px; letter-spacing:2px; }
  main { display:flex; gap:34px; justify-content:center; align-items:flex-start;
    flex-wrap:wrap; padding:26px 20px 40px; max-width:1180px; margin:0 auto; }

  /* ===== O arquivo de aço ===== */
  .arquivo { width:400px; max-width:94vw; padding:16px 18px 10px; border-radius:8px;
    background: linear-gradient(90deg,#7e868d,#9aa1a7 12%,#878f96 50%,#9aa1a7 88%,#767e85);
    border:3px solid #4c5257; box-shadow: 14px 18px 28px rgba(30,34,30,.4), inset 0 1px 0 #c7ccd1; }
  .arquivo .topo { display:flex; justify-content:space-between; align-items:center;
    font-family: ui-monospace, Menlo, Consolas, monospace; font-size:12px; letter-spacing:2px;
    color:#33393e; padding:0 4px 12px; text-shadow:0 1px 0 #c7ccd1; }
  .gaveta { position:relative; display:block; width:100%; height:92px; margin:0 0 10px;
    cursor:pointer; border-radius:5px; border:2px solid #565d63; text-align:center;
    background:
      repeating-linear-gradient(90deg, rgba(255,255,255,.05) 0 2px, transparent 2px 5px),
      linear-gradient(#b4babf,#a2a9af 45%,#929aa1);
    box-shadow: inset 0 2px 3px rgba(255,255,255,.55), inset 0 -3px 5px rgba(0,0,0,.28), 0 2px 3px rgba(0,0,0,.3);
    transition: transform .35s ease, box-shadow .35s ease; font: inherit; }
  .gaveta:hover { filter:brightness(1.05); }
  .gaveta.aberta { transform: translateX(26px);
    box-shadow: inset 0 2px 3px rgba(255,255,255,.55), inset 0 -3px 5px rgba(0,0,0,.28), -16px 8px 18px rgba(0,0,0,.4); }
  .gaveta .folha { position:absolute; left:44px; right:44px; top:-13px; height:16px;
    background:#fdfcf6; border:1px solid #c9c2ab; transform:rotate(-1.2deg);
    opacity:0; transition:opacity .3s ease; box-shadow:0 -2px 4px rgba(0,0,0,.18); }
  .gaveta.aberta .folha { opacity:1; }
  .rebite { position:absolute; width:9px; height:9px; border-radius:50%;
    background: radial-gradient(circle at 35% 30%, #d7dce0, #6b7278 70%);
    border:1px solid #454b50; }
  .rebite.tl{top:8px;left:10px}.rebite.tr{top:8px;right:10px}
  .rebite.bl{bottom:8px;left:10px}.rebite.br{bottom:8px;right:10px}
  .porta-etiqueta { display:inline-block; margin-top:13px; padding:4px;
    background:linear-gradient(#6d747b,#596066); border:1px solid #3f454b; border-radius:3px;
    box-shadow: inset 0 1px 2px rgba(0,0,0,.5); }
  .etiqueta { display:block; min-width:220px; padding:5px 16px; background:#f4efdd;
    font-family: ui-monospace, Menlo, Consolas, monospace; font-weight:bold;
    letter-spacing:3px; font-size:16px; color:#2e3436; }
  .puxador { display:block; width:150px; height:13px; margin:13px auto 0; border-radius:7px;
    background:linear-gradient(#7c848c,#4e555c); border:2px solid #3a4046;
    box-shadow: 0 3px 4px rgba(0,0,0,.45), inset 0 1px 1px #cfd5da; }
  .gaveta.revisao { background:
      repeating-linear-gradient(90deg, rgba(255,255,255,.06) 0 2px, transparent 2px 5px),
      linear-gradient(#c3ab72,#b09a5e 45%,#9c8750);
    border-color:#6e5c2e; }
  .gaveta.revisao .etiqueta { background:#f7d774; color:#4a3200; }
  .pes { display:flex; justify-content:space-between; padding:2px 26px 0; }
  .pes span { width:30px; height:16px; background:#4c5257; border-radius:0 0 4px 4px; }

  /* ===== Ficha e mesa ===== */
  .coluna { width:560px; max-width:94vw; display:flex; flex-direction:column; gap:24px; }
  .ficha { background:
      linear-gradient(90deg, transparent 44px, rgba(192,57,43,.35) 44px, rgba(192,57,43,.35) 46px, transparent 46px),
      repeating-linear-gradient(#fdfcf6 0 27px, #e6e0cb 27px 28px);
    border:1px solid #c9c2ab; box-shadow: 6px 8px 18px rgba(30,34,30,.3); padding:0 22px 18px 60px; }
  .ficha h2, .mesa h2 { font-family: ui-monospace, Menlo, Consolas, monospace;
    letter-spacing:2px; font-size:15px; margin:0 -22px 12px -60px; padding:10px 22px 8px 60px;
    background:#e8e2cc; border-bottom:2px solid #c9c2ab; }
  .doc { padding:8px 0 10px; border-bottom:1px dashed #c9c2ab; }
  .doc:last-child { border-bottom:none; }
  .doc .nome { font-family: ui-monospace, Menlo, Consolas, monospace; font-weight:bold; font-size:14px; }
  .carimbo { display:inline-block; margin-left:8px; padding:1px 8px; transform:rotate(-2deg);
    border:2px solid #5b7a52; color:#46603f; border-radius:3px;
    font-family: ui-monospace, Menlo, Consolas, monospace; font-size:11px; letter-spacing:1px; }
  .carimbo.revisao { border-color:#c0392b; color:#a93226; }
  .doc .meta { font-size:13px; color:#5a625f; margin:3px 0; }
  .sinais { margin:5px 0 0; padding:0; list-style:none; display:flex; flex-wrap:wrap; gap:5px; }
  .sinais li { font-size:12px; background:#f4efdd; border:1px solid #c9c2ab;
    padding:1px 8px; border-radius:9px; font-family: ui-monospace, Menlo, Consolas, monospace; }
  .sinais li b { color:#7a5c00; }
  .trecho { font-size:12.5px; color:#6a7068; font-style:italic; margin:6px 0 0; }
  .vazia { color:#7a7460; font-style:italic; padding:8px 0; }
  .mesa { background:linear-gradient(#8a6a48,#77572f); border:3px solid #543d20;
    box-shadow: 6px 8px 18px rgba(30,34,30,.35); padding:0 22px 20px; color:#fdf6e3; }
  .mesa h2 { background:rgba(0,0,0,.22); border-bottom-color:rgba(0,0,0,.3); color:#f7ead0; margin-left:-22px; padding-left:22px; }
  .mesa label { display:block; font-size:13px; letter-spacing:1px; margin:12px 0 4px;
    font-family: ui-monospace, Menlo, Consolas, monospace; }
  .mesa input, .mesa textarea { width:100%; padding:9px 11px; border:1px solid #c9c2ab;
    background:#fdfcf6; color:#2e3436; font: inherit; font-size:14px; border-radius:2px; }
  .mesa textarea { min-height:104px; resize:vertical; }
  .mesa button { margin-top:14px; padding:10px 22px; cursor:pointer; border:2px solid #3a4046;
    background:linear-gradient(#b4babf,#929aa1); color:#23282c; font-weight:bold; letter-spacing:1px;
    border-radius:4px; box-shadow:0 3px 5px rgba(0,0,0,.4); font: inherit; }
  .mesa button:hover { filter:brightness(1.07); }
  #resultado { margin-top:14px; font-size:14px; }
  footer { text-align:center; padding:0 16px 30px; color:#4c5548; font-size:13px; }
  code { font-family: ui-monospace, Menlo, Consolas, monospace; }
</style>
</head>
<body>
<header>
  <h1>ARA 660 — Classificador de Documentos</h1>
  <p>Notas, contratos e recibos separados sozinhos.</p>
  <span class="placa">ARQUIVO DE AÇO · FAMÍLIA 6XX · SÓ NESTA MÁQUINA (127.0.0.1:6600)</span>
</header>
<main>
  <section class="arquivo" aria-label="Arquivo de aço com gavetas por tipo">
    <div class="topo"><span>MOD. 660</span><span>6 GAVETAS</span></div>
` + gavetasHTML.String() + `
    <div class="pes"><span></span><span></span></div>
  </section>
  <div class="coluna">
    <section class="ficha" aria-label="Ficha de classificação">
      <h2 id="ficha-titulo">FICHA — GAVETA DE REVISÃO</h2>
      <div id="ficha-corpo"></div>
    </section>
    <section class="mesa" aria-label="Classificar um documento novo">
      <h2>MESA DE TRIAGEM — DOCUMENTO NOVO</h2>
      <label for="nome">Nome do arquivo</label>
      <input id="nome" value="documento-novo.txt">
      <label for="texto">Texto do documento</label>
      <textarea id="texto">RECIBO. Recebi de Ana Prado a importância de R$ 450,00, referente ao pagamento da consultoria. Dou plena quitação. 07/12/2026.</textarea>
      <button type="button" id="classificar">Classificar e arquivar</button>
      <div id="resultado" aria-live="polite"></div>
    </section>
  </div>
</main>
<footer>
  Sinais explicáveis com pesos · confiança = 100 × vencedor / (vencedor + segundo + 15) ·
  CPF, CNPJ e números longos sempre mascarados (••••1234) · API: <code>GET /api/health</code>,
  <code>GET /api/demo</code>, <code>POST /api/classificar</code>
</footer>
<script type="application/json" id="dados-demo">` + dadosSeguros + `</script>
<script>
  var demo = JSON.parse(document.getElementById('dados-demo').textContent);
  var titulos = { nota:'NOTAS FISCAIS', contrato:'CONTRATOS', recibo:'RECIBOS',
    boleto:'BOLETOS', outro:'OUTROS', revisao:'REVISÃO' };
  function esc(s){ return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
  function docHTML(d){
    var meta = [];
    if (d.valor) meta.push('valor ' + esc(d.valor));
    if (d.vencimento) meta.push('vencimento ' + esc(d.vencimento));
    else if (d.data) meta.push('data ' + esc(d.data));
    (d.identificadores_mascarados || []).forEach(function(i){ meta.push(esc(i)); });
    var sinais = (d.sinais || []).map(function(s){
      return '<li>' + esc(s.sinal) + ' <b>+' + s.peso + '</b> (' + esc(s.tipo) + ')</li>';
    }).join('');
    if (!sinais) sinais = '<li>nenhum sinal forte — gaveta “outros”</li>';
    var carimbo = d.revisao
      ? '<span class="carimbo revisao">REVISÃO · ' + d.confianca + '%</span>'
      : '<span class="carimbo">ARQUIVADO · ' + d.confianca + '%</span>';
    return '<article class="doc"><span class="nome">' + esc(d.nome) + '</span>' + carimbo +
      '<p class="meta">tipo: <b>' + esc(d.tipo) + '</b>' +
      (meta.length ? ' · ' + meta.join(' · ') : '') + '</p>' +
      (d.motivo_revisao ? '<p class="meta">motivo da revisão: ' + esc(d.motivo_revisao) + '</p>' : '') +
      '<ul class="sinais">' + sinais + '</ul>' +
      '<p class="trecho">“' + esc(d.trecho_mascarado) + '”</p></article>';
  }
  function abrirGaveta(id){
    document.querySelectorAll('.gaveta').forEach(function(g){
      g.classList.toggle('aberta', g.dataset.gaveta === id);
    });
    document.getElementById('ficha-titulo').textContent = 'FICHA — GAVETA ' + titulos[id];
    var docs = demo.documentos.filter(function(d){ return d.gaveta === id; });
    document.getElementById('ficha-corpo').innerHTML = docs.length
      ? docs.map(docHTML).join('')
      : '<p class="vazia">Gaveta vazia na demo — nenhum documento caiu aqui.</p>';
  }
  document.querySelectorAll('.gaveta').forEach(function(g){
    g.addEventListener('click', function(){ abrirGaveta(g.dataset.gaveta); });
  });
  abrirGaveta('revisao');
  document.getElementById('classificar').addEventListener('click', function(){
    var nome = document.getElementById('nome').value.trim() || 'documento.txt';
    var texto = document.getElementById('texto').value;
    var saida = document.getElementById('resultado');
    saida.textContent = 'Lendo os sinais…';
    fetch('/api/classificar', { method:'POST', headers:{'Content-Type':'application/json'},
      body: JSON.stringify({ documentos:[{ nome:nome, texto:texto }] }) })
      .then(function(r){ return r.json().then(function(j){ return { ok:r.ok, j:j }; }); })
      .then(function(res){
        if (!res.ok) { saida.textContent = 'Não deu: ' + (res.j.erro || 'erro desconhecido'); return; }
        var d = res.j.documentos[0];
        document.querySelectorAll('.gaveta').forEach(function(g){
          g.classList.toggle('aberta', g.dataset.gaveta === d.gaveta);
        });
        saida.innerHTML = '<p>Arquivado na gaveta <b>' + titulos[d.gaveta] + '</b>:</p>' + docHTML(d);
      })
      .catch(function(){ saida.textContent = 'Falha ao falar com o arquivo local.'; });
  });
</script>
</body>
</html>
`
}
