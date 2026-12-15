#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 660.

Cena: arquivo de aço de escritório com seis gavetas rotuladas por tipo
(notas, contratos, recibos, boletos, outros e a gaveta de revisão
destacada em amarelo) e a ficha de classificação ao lado, com os 8
documentos reais da demo e suas confianças. O GIF arquiva os papéis um
a um: cada folha voa da mesa para a gaveta certa, e a última — a
ambígua — cai na gaveta de revisão, que fica entreaberta.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

PAREDE = (207, 212, 198)
CHAO = (185, 179, 164)
ACO_CORPO = (139, 146, 153)
ACO_FRENTE = (167, 173, 179)
ACO_BORDA = (76, 82, 87)
ACO_ESCURO = (93, 100, 107)
ETIQUETA = (244, 239, 221)
REVISAO_FRENTE = (185, 160, 106)
REVISAO_ETIQUETA = (247, 215, 116)
TINTA = (46, 52, 54)
PAPEL = (253, 252, 246)
FICHA_CABECA = (232, 226, 204)
VERDE = (91, 122, 82)
VERMELHO = (192, 57, 43)

# Gavetas na ordem do arquivo: (id, rótulo)
GAVETAS = [
    ("nota", "NOTAS FISCAIS"),
    ("contrato", "CONTRATOS"),
    ("recibo", "RECIBOS"),
    ("boleto", "BOLETOS"),
    ("outro", "OUTROS"),
    ("revisao", "REVISÃO"),
]
# Documentos reais da demo, na ordem de arquivamento:
# (nome curto na ficha, gaveta, confiança)
DOCUMENTOS = [
    ("nota-fiscal-papelaria", "nota", 92),
    ("contrato-prestacao-servicos", "contrato", 92),
    ("recibo-aluguel-dezembro", "recibo", 89),
    ("boleto-condominio", "boleto", 92),
    ("nota-servico-consultoria", "nota", 88),
    ("boleto-energia", "boleto", 90),
    ("convite-oficina", "outro", 68),
    ("documento-escaneado-08", "revisao", 46),
]

ARQ_X, ARQ_Y, ARQ_L = 36, 78, 348
GAV_A, GAV_GAP = 52, 6


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def gaveta_y(indice):
    return ARQ_Y + 12 + indice * (GAV_A + GAV_GAP)


def desenhar_gaveta(d, indice, rotulo, contagem, aberta, revisao):
    y = gaveta_y(indice)
    x = ARQ_X + 12 + (20 if aberta else 0)
    larg = ARQ_L - 24
    if revisao and aberta:
        # Folha espiando por cima da gaveta de revisão entreaberta.
        d.rectangle([x + 34, y - 13, x + larg - 34, y + 4],
                    fill=PAPEL, outline=(201, 194, 171), width=2)
        d.line([x + 48, y - 6, x + larg - 90, y - 6], fill=(180, 174, 150), width=3)
    frente = REVISAO_FRENTE if revisao else ACO_FRENTE
    d.rounded_rectangle([x, y, x + larg, y + GAV_A], 5, fill=frente,
                        outline=(110, 92, 46) if revisao else (86, 93, 99), width=2)
    # Escovado vertical do aço.
    for sx in range(x + 8, x + larg - 6, 9):
        d.line([sx, y + 4, sx, y + GAV_A - 4], fill=(182, 188, 193), width=1)
    # Rebites nos cantos.
    for rx in (x + 11, x + larg - 11):
        for ry in (y + 10, y + GAV_A - 10):
            d.ellipse([rx - 4, ry - 4, rx + 4, ry + 4], fill=(107, 114, 120),
                      outline=(69, 75, 80), width=1)
    # Porta-etiqueta com rótulo datilografado e contagem.
    ex, ey, el, ea = x + 58, y + 7, 208, 22
    d.rectangle([ex - 3, ey - 3, ex + el + 3, ey + ea + 3], fill=ACO_ESCURO)
    d.rectangle([ex, ey, ex + el, ey + ea],
                fill=REVISAO_ETIQUETA if revisao else ETIQUETA)
    texto = f"{rotulo} · {contagem}"
    f = fonte(14, True)
    d.text((ex + (el - d.textlength(texto, font=f)) / 2, ey + 3), texto,
           font=f, fill=(74, 50, 0) if revisao else TINTA)
    # Puxador.
    px = x + larg // 2
    d.rounded_rectangle([px - 52, y + 38, px + 52, y + 47], 4,
                        fill=ACO_ESCURO, outline=(63, 69, 75), width=2)


def desenhar(arquivados, voando=None):
    """arquivados: quantos documentos já estão nas gavetas.
    voando: (índice do documento, progresso 0..1) da folha em voo."""
    img = Image.new("RGB", (LARG, ALT), PAREDE)
    d = ImageDraw.Draw(img)
    d.rectangle([0, ALT - 34, LARG, ALT], fill=CHAO)
    d.text((36, 16), "ARA 660 — Classificador de Documentos", font=fonte(25, True), fill=TINTA)
    d.text((36, 48), "notas, contratos e recibos separados sozinhos · 8 documentos da demo",
           font=fonte(13), fill=(76, 85, 72))
    na_revisao = sum(1 for _, g, _ in DOCUMENTOS[:arquivados] if g == "revisao")
    placar = f"{arquivados - na_revisao} arquivados · {na_revisao} revisão"
    d.text((LARG - 36 - d.textlength(placar, font=fonte(13, True)), 48),
           placar, font=fonte(13, True), fill=(122, 92, 0))

    contagens = {g: 0 for g, _ in GAVETAS}
    for _, gaveta, _ in DOCUMENTOS[:arquivados]:
        contagens[gaveta] += 1
    gaveta_aberta = None
    if voando is not None:
        gaveta_aberta = DOCUMENTOS[voando[0]][1]
    elif arquivados >= len(DOCUMENTOS):
        gaveta_aberta = "revisao"

    # Corpo do arquivo de aço + pés.
    altura_arq = 12 + len(GAVETAS) * (GAV_A + GAV_GAP) + 6
    d.rounded_rectangle([ARQ_X, ARQ_Y, ARQ_X + ARQ_L, ARQ_Y + altura_arq], 8,
                        fill=ACO_CORPO, outline=ACO_BORDA, width=3)
    for i, (gid, rotulo) in enumerate(GAVETAS):
        desenhar_gaveta(d, i, rotulo, contagens[gid],
                        aberta=(gid == gaveta_aberta), revisao=(gid == "revisao"))
    for px in (ARQ_X + 22, ARQ_X + ARQ_L - 48):
        d.rectangle([px, ARQ_Y + altura_arq, px + 26, ARQ_Y + altura_arq + 13], fill=ACO_BORDA)

    # Ficha de classificação.
    fx, fy, fl = 424, ARQ_Y, LARG - 424 - 30
    d.rectangle([fx, fy, fx + fl, fy + altura_arq], fill=PAPEL, outline=(201, 194, 171), width=2)
    d.rectangle([fx, fy, fx + fl, fy + 32], fill=FICHA_CABECA)
    d.text((fx + 16, fy + 8), "FICHA DE CLASSIFICAÇÃO", font=fonte(14, True), fill=(74, 68, 51))
    d.line([fx + 34, fy + 32, fx + 34, fy + altura_arq], fill=(220, 160, 150), width=2)
    for i, (nome, gaveta, confianca) in enumerate(DOCUMENTOS):
        y = fy + 46 + i * 39
        feito = i < arquivados
        cor = TINTA if feito else (190, 184, 162)
        d.text((fx + 46, y), nome, font=fonte(12.5), fill=cor)
        if feito:
            barra_cor = VERMELHO if gaveta == "revisao" else VERDE
            d.rectangle([fx + 46, y + 18, fx + 246, y + 27], fill=(227, 221, 200))
            d.rectangle([fx + 46, y + 18, fx + 46 + confianca * 2, y + 27], fill=barra_cor)
            rotulo = "REVISÃO" if gaveta == "revisao" else gaveta
            d.text((fx + 256, y + 13), f"{rotulo} {confianca}%", font=fonte(12, True), fill=barra_cor)

    # Folha voando da mesa para a gaveta.
    if voando is not None:
        indice, t = voando
        gaveta = DOCUMENTOS[indice][1]
        gi = [g for g, _ in GAVETAS].index(gaveta)
        x0, y0 = 690, 96
        x1, y1 = ARQ_X + ARQ_L // 2, gaveta_y(gi) + GAV_A // 2
        # Arco quadrático com ponto de controle alto.
        cx, cy = (x0 + x1) / 2, min(y0, y1) - 70
        x = (1 - t) ** 2 * x0 + 2 * (1 - t) * t * cx + t ** 2 * x1
        y = (1 - t) ** 2 * y0 + 2 * (1 - t) * t * cy + t ** 2 * y1
        larg_f, alt_f = 54, 68
        sombra = Image.new("RGBA", (larg_f, alt_f), (40, 44, 40, 90))
        sombra = sombra.rotate(14 - 28 * t, expand=True, resample=Image.BICUBIC)
        img.paste(sombra, (int(x - sombra.width / 2) + 5, int(y - sombra.height / 2) + 6), sombra)
        folha = Image.new("RGBA", (larg_f, alt_f), (0, 0, 0, 0))
        fd = ImageDraw.Draw(folha)
        fd.rectangle([0, 0, larg_f - 1, alt_f - 1], fill=PAPEL + (255,),
                     outline=(170, 164, 140, 255), width=2)
        fd.polygon([(larg_f - 14, 0), (larg_f - 1, 13), (larg_f - 14, 13)],
                   fill=(226, 220, 196, 255), outline=(170, 164, 140, 255))
        for ly in range(16, alt_f - 8, 9):
            fd.line([7, ly, larg_f - 10, ly], fill=(170, 176, 168, 255), width=2)
        folha = folha.rotate(14 - 28 * t, expand=True, resample=Image.BICUBIC)
        img.paste(folha, (int(x - folha.width / 2), int(y - folha.height / 2)), folha)
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    desenhar(len(DOCUMENTOS)).save(os.path.join(assets, "print.png"))
    quadros = [desenhar(0)]
    for i in range(len(DOCUMENTOS)):
        quadros.append(desenhar(i, voando=(i, 0.68)))
        quadros.append(desenhar(i + 1))
    quadros.append(desenhar(len(DOCUMENTOS)))
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print(f"assets/print.png e assets/demo.gif gerados (820x460, {len(quadros)} quadros)")


if __name__ == "__main__":
    main()
