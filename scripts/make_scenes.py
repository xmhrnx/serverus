#!/usr/bin/env python3
"""Draws the sprites of the wizarding scenes shown while the app waits:
Serverus (the icon's character, in black robes) walking and casting, an
old wizard with a server for a face, and a silver doe. Original
drawings in the icon's style; the scenes put them together in the app.

  assets/scenes/serverus-walk-1.png, -2.png  walking, robes swinging
  assets/scenes/serverus-cast.png            the wand raised
  assets/scenes/wizard.png                   the old wizard, pleading
  assets/scenes/doe.png                      a silver patronus doe
"""
import math

from PIL import Image, ImageDraw, ImageFilter

K = 4                      # supersampling
W, H = 300, 420            # sprite size
ROBE = (14, 14, 18, 255)
ROBE_EDGE = (40, 42, 52, 255)
SKIN = (222, 204, 186, 255)

fg = Image.open("assets/android-foreground.png").convert("RGBA")
HEAD = fg.crop(fg.getbbox())


def canvas():
    return Image.new("RGBA", (W * K, H * K), (0, 0, 0, 0))


def P(x, y):
    return (x * K, y * K)


def finish(img, name, shadow=True):
    img = img.resize((W, H), Image.LANCZOS)
    if shadow:
        s = Image.new("RGBA", img.size, (0, 0, 0, 0))
        ImageDraw.Draw(s).ellipse((W * 0.22, H - 22, W * 0.78, H - 6), fill=(0, 0, 0, 110))
        s = s.filter(ImageFilter.GaussianBlur(6))
        img = Image.alpha_composite(s, img)
    img.save(f"assets/scenes/{name}.png")


def head(img, cx, top, width, tilt=0):
    h = HEAD.resize((int(width * K), int(width * K * HEAD.height / HEAD.width)), Image.LANCZOS)
    if tilt:
        h = h.rotate(tilt, resample=Image.BICUBIC, expand=True)
    img.alpha_composite(h, (int(cx * K - h.width / 2), int(top * K)))


def robe(d, sway):
    """A long black robe from the shoulders to the floor; sway (-1..1)
    swings the hem."""
    hem = [P(40 + sway * 26, 404), P(90 + sway * 10, 414), P(150, 408),
           P(210 + sway * 10, 414), P(262 + sway * 26, 404)]
    d.polygon([P(96, 170), P(204, 170), P(236, 260)] + hem[::-1][:1] + hem[::-1][1:] + [P(64, 260)], fill=ROBE)
    # Folds.
    for x in (120, 150, 180):
        d.line([P(x, 200), P(x + sway * 12, 404)], fill=ROBE_EDGE, width=2 * K)
    # A high collar and buttons down the front.
    d.polygon([P(118, 164), P(182, 164), P(170, 188), P(130, 188)], fill=(24, 24, 30, 255))
    for y in range(196, 300, 16):
        d.ellipse([P(147, y), P(153, y + 6)], fill=(70, 72, 84, 255))


def hand(d, x, y):
    d.ellipse([P(x - 9, y - 9), P(x + 9, y + 9)], fill=SKIN)


def serverus(name, sway, arm):
    img = canvas()
    d = ImageDraw.Draw(img)
    robe(d, sway)
    if arm == "cast":
        # The wand arm raised forward, the wand pointing up and out.
        d.polygon([P(196, 186), P(214, 176), P(266, 104), P(252, 96)], fill=ROBE)
        hand(d, 262, 98)
        d.line([P(264, 96), P(292, 46)], fill=(92, 64, 40, 255), width=4 * K)
        d.ellipse([P(285, 34), P(299, 48)], fill=(140, 255, 170, 255))
        d.polygon([P(104, 186), P(86, 300), P(100, 304), P(120, 200)], fill=ROBE)
    else:
        # Arms at the sides, swinging against the walk.
        d.polygon([P(100, 182), P(80 - sway * 10, 300), P(96 - sway * 10, 304), P(120, 196)], fill=ROBE)
        d.polygon([P(200, 182), P(220 + sway * 10, 300), P(204 + sway * 10, 304), P(180, 196)], fill=ROBE)
        hand(d, 88 - sway * 10, 304)
        hand(d, 212 + sway * 10, 304)
    head(img, 150, 4, 168)
    finish(img, name)


def wizard():
    img = canvas()
    d = ImageDraw.Draw(img)
    purple, trim = (92, 52, 140, 255), (190, 160, 255, 255)
    d.polygon([P(98, 196), P(202, 196), P(246, 404), P(54, 404)], fill=purple)
    d.line([P(150, 200), P(150, 404)], fill=trim, width=3 * K)
    # Arms raised a little, pleading.
    d.polygon([P(100, 206), P(58, 266), P(72, 276), P(118, 222)], fill=purple)
    d.polygon([P(200, 206), P(242, 266), P(228, 276), P(182, 222)], fill=purple)
    hand(d, 62, 272)
    hand(d, 238, 272)
    # The face: a light server chassis with three rack units.
    d.rounded_rectangle([P(104, 88), P(196, 196)], radius=14 * K, fill=(196, 202, 210, 255), outline=(120, 126, 138, 255), width=2 * K)
    for i in range(3):
        y = 104 + i * 28
        d.rounded_rectangle([P(116, y), P(184, y + 20)], radius=4 * K, fill=(232, 236, 240, 255), outline=(150, 156, 168, 255), width=K)
        d.ellipse([P(170, y + 7), P(176, y + 13)], fill=(80, 200, 120, 255))
    # Half-moon glasses across the top unit.
    for x in (122, 154):
        d.chord([P(x, 104), P(x + 24, 128)], 0, 180, outline=(70, 60, 40, 255), width=2 * K)
    d.line([P(146, 112), P(154, 112)], fill=(70, 60, 40, 255), width=2 * K)
    # A long white beard, wavy at the end.
    beard = [P(108, 170), P(192, 170)]
    pts = [P(196, 178)]
    for i in range(9):
        t = i / 8
        pts.append(P(186 - t * 72 + math.sin(t * 9) * 6, 260 + math.sin(t * math.pi) * 70))
    pts.append(P(104, 178))
    d.polygon(beard + pts, fill=(240, 240, 246, 255))
    for x in (130, 150, 170):
        d.line([P(x, 190), P(x + 4, 300)], fill=(205, 205, 215, 255), width=2 * K)
    # A tall, bent hat with stars.
    d.polygon([P(86, 96), P(214, 96), P(176, 40), P(206, 2), P(150, 30), P(124, 40)], fill=purple)
    d.rectangle([P(86, 86), P(214, 100)], fill=(74, 40, 116, 255))
    for x, y in ((140, 64), (170, 54), (160, 80), (122, 78)):
        star(d, x, y, 6)
    finish(img, "wizard")


def star(d, x, y, r):
    pts = []
    for i in range(10):
        a = -math.pi / 2 + i * math.pi / 5
        rr = r if i % 2 == 0 else r * 0.45
        pts.append(P(x + math.cos(a) * rr, y + math.sin(a) * rr))
    d.polygon(pts, fill=(255, 230, 140, 255))


def doe():
    img = canvas()
    d = ImageDraw.Draw(img)
    silver = (214, 236, 255, 235)
    # Body, neck, head, ears and four slender legs.
    d.ellipse([P(70, 190), P(230, 270)], fill=silver)
    d.polygon([P(196, 214), P(214, 150), P(236, 144), P(226, 222)], fill=silver)
    d.ellipse([P(204, 120), P(256, 158)], fill=silver)
    d.polygon([P(246, 140), P(276, 150), P(250, 156)], fill=silver)
    d.polygon([P(214, 126), P(206, 96), P(224, 120)], fill=silver)
    d.polygon([P(228, 122), P(232, 92), P(240, 120)], fill=silver)
    for x, lean in ((96, -8), (120, 4), (190, -4), (212, 8)):
        d.polygon([P(x, 250), P(x + 12, 250), P(x + 6 + lean, 380), P(x + lean, 380)], fill=silver)
    d.polygon([P(72, 214), P(54, 200), P(68, 230)], fill=silver)
    glow = img.filter(ImageFilter.GaussianBlur(14 * K))
    img = Image.alpha_composite(glow, img)
    finish(img, "doe", shadow=False)


serverus("serverus-walk-1", -1, "walk")
serverus("serverus-walk-2", 1, "walk")
serverus("serverus-cast", 0, "cast")
wizard()
doe()
