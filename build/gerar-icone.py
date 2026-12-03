"""Gera build/appicon.png (1024x1024). Rodar: python3 build/gerar-icone.py [saida.png]

Uma etiqueta saindo da impressora térmica, sobre um quadrado de cantos contínuos.
Desenha em 4x e reduz no fim para as bordas saírem lisas.
"""
import math
import sys

from PIL import Image, ImageDraw, ImageFilter

S = 4                      # supersampling
W = 1024 * S
def p(v): return int(v * S)

def squircle(x0, y0, x1, y1, n=5.0, steps=720):
    cx, cy, rx, ry = (x0 + x1) / 2, (y0 + y1) / 2, (x1 - x0) / 2, (y1 - y0) / 2
    pts = []
    for i in range(steps):
        t = 2 * math.pi * i / steps
        c, s = math.cos(t), math.sin(t)
        pts.append((p(cx + rx * math.copysign(abs(c) ** (2 / n), c)),
                    p(cy + ry * math.copysign(abs(s) ** (2 / n), s))))
    return pts

def gradient(size, top, bottom, angle_deg=0):
    """Degradê linear entre duas cores (ângulo 0 = de cima para baixo)."""
    w, h = size
    g = Image.new("RGB", (256, 1))
    for i in range(256):
        t = i / 255
        g.putpixel((i, 0), tuple(round(top[k] + (bottom[k] - top[k]) * t) for k in range(3)))
    g = g.resize((w * 2, h * 2)).rotate(-90 + angle_deg, expand=False)
    return g.crop((w // 2, h // 2, w // 2 + w, h // 2 + h)).resize((w, h))

img = Image.new("RGBA", (W, W), (0, 0, 0, 0))

# Fundo: laranja → vermelho-rosado, na diagonal.
mask = Image.new("L", (W, W), 0)
ImageDraw.Draw(mask).polygon(squircle(100, 100, 924, 924), fill=255)
bg = gradient((W, W), (255, 138, 52), (226, 46, 86), angle_deg=-35).convert("RGBA")
img.paste(bg, (0, 0), mask)

# Brilho suave no alto.
hi = Image.new("L", (W, W), 0)
ImageDraw.Draw(hi).ellipse((p(40), p(-260), p(984), p(470)), fill=60)
hi = hi.filter(ImageFilter.GaussianBlur(p(60)))
hi = Image.composite(hi, Image.new("L", (W, W), 0), mask)
img = Image.alpha_composite(img, Image.merge("RGBA", (Image.new("L", (W, W), 255),) * 3 + (hi,)))

def layer():
    return Image.new("RGBA", (W, W), (0, 0, 0, 0))

def shadow(box, radius, blur, offset, alpha):
    sh = layer()
    x0, y0, x1, y1 = box
    ImageDraw.Draw(sh).rounded_rectangle((p(x0), p(y0 + offset), p(x1), p(y1 + offset)), p(radius), fill=(60, 0, 20, alpha))
    return sh.filter(ImageFilter.GaussianBlur(p(blur)))

# Impressora.
img = Image.alpha_composite(img, shadow((196, 236, 828, 404), 64, 22, 14, 120))
pr = layer(); d = ImageDraw.Draw(pr)
d.rounded_rectangle((p(196), p(232), p(828), p(400)), p(64), fill=(26, 28, 34, 255))
d.rounded_rectangle((p(196), p(232), p(828), p(300)), p(64), fill=(40, 43, 52, 255))  # topo mais claro
d.rectangle((p(196), p(268), p(828), p(300)), fill=(40, 43, 52, 255))
d.rectangle((p(196), p(300), p(828), p(340)), fill=(26, 28, 34, 255))
d.ellipse((p(744), p(276), p(776), p(308)), fill=(74, 222, 128, 255))              # luz verde
img = Image.alpha_composite(img, pr)

# Etiqueta saindo da fenda.
lx0, ly0, lx1, ly1 = 300, 368, 724, 812
img = Image.alpha_composite(img, shadow((lx0, ly0 + 40, lx1, ly1), 40, 26, 22, 110))
lb = layer(); d = ImageDraw.Draw(lb)
d.rounded_rectangle((p(lx0), p(ly0), p(lx1), p(ly1)), p(40), fill=(255, 255, 255, 255))
d.rectangle((p(lx0), p(ly0), p(lx1), p(ly0 + 60)), fill=(255, 255, 255, 255))         # topo reto (sai da fenda)
# código de barras
# barras e espaços alternados, escalados para caber exatamente entre x=350 e x=674
pattern = [14, 10, 28, 12, 10, 14, 34, 10, 14, 16, 26, 12, 10, 14, 30, 10, 14]
scale = (674 - 350) / sum(pattern)
x = 350.0
for i, w in enumerate(pattern):
    if i % 2 == 0:
        d.rectangle((p(x), p(430), p(x + w * scale), p(610)), fill=(24, 26, 31, 255))
    x += w * scale
d.rounded_rectangle((p(350), p(650), p(674), p(686)), p(18), fill=(24, 26, 31, 255))
d.rounded_rectangle((p(350), p(718), p(560), p(744)), p(13), fill=(255, 122, 60, 255))
img = Image.alpha_composite(img, lb)

# Fenda por cima do topo da etiqueta.
sl = layer(); d = ImageDraw.Draw(sl)
d.rounded_rectangle((p(262), p(356), p(762), p(378)), p(11), fill=(8, 9, 12, 255))
img = Image.alpha_composite(img, sl)

out = sys.argv[1] if len(sys.argv) > 1 else "build/appicon.png"
img.resize((1024, 1024), Image.LANCZOS).save(out)
