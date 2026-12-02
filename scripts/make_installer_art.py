#!/usr/bin/env python3
"""Draws the Windows installer's pictures and the macOS disk image's
background from the app icon, in the app's dark emerald.

  assets/installer-side.png     164x314  welcome and finish pages
  assets/installer-header.png   150x57   top right of the other pages
  assets/dmg-background.png     660x400  the disk image's window
  assets/dmg-background@2x.png  1320x800 the same for Retina
"""
from PIL import Image, ImageDraw, ImageFilter, ImageFont

TOP, BOTTOM = (16, 46, 35), (6, 14, 11)   # emerald, as in the icon's tile
TEXT, MUTED = (229, 238, 233), (131, 153, 142)
icon = Image.open("assets/icon.png").convert("RGBA")


def font(weight, size):
    return ImageFont.truetype(f"assets/fonts/Inter-{weight}.ttf", size)


def gradient(w, h, glow=None):
    """A vertical emerald gradient, with an optional soft glow (x, y, r)."""
    img = Image.new("RGB", (w, h))
    px = img.load()
    for y in range(h):
        t = y / max(1, h - 1)
        c = tuple(round(a + (b - a) * t) for a, b in zip(TOP, BOTTOM))
        for x in range(w):
            px[x, y] = c
    if glow:
        gx, gy, r = glow
        layer = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse((gx - r, gy - r, gx + r, gy + r), fill=(52, 211, 153, 60))
        layer = layer.filter(ImageFilter.GaussianBlur(r / 2))
        img = Image.alpha_composite(img.convert("RGBA"), layer).convert("RGB")
    return img


def place_icon(img, size, center):
    im = icon.resize((size, size), Image.LANCZOS)
    shadow = Image.new("RGBA", img.size, (0, 0, 0, 0))
    shadow.paste((0, 0, 0, 120), (center[0] - size // 2, center[1] - size // 2 + size // 16), im)
    shadow = shadow.filter(ImageFilter.GaussianBlur(size / 14))
    out = Image.alpha_composite(img.convert("RGBA"), shadow)
    out.alpha_composite(im, (center[0] - size // 2, center[1] - size // 2))
    return out


def centered(draw, y, text, f, fill, width):
    w = draw.textlength(text, font=f)
    draw.text(((width - w) / 2, y), text, font=f, fill=fill)


# Installer side picture.
side = place_icon(gradient(164, 314, glow=(82, 110, 90)), 104, (82, 110))
d = ImageDraw.Draw(side)
centered(d, 186, "Serverus", font("Bold", 22), TEXT, 164)
centered(d, 216, "Every server,", font("Regular", 12), MUTED, 164)
centered(d, 232, "one window.", font("Regular", 12), MUTED, 164)
side.convert("RGB").save("assets/installer-side.png")

# Installer header picture: the icon at the right, on the page's white.
header = Image.new("RGBA", (150, 57), (255, 255, 255, 255))
header = place_icon(header, 46, (150 - 30, 28))
header.convert("RGB").save("assets/installer-header.png")


def dmg(scale):
    w, h = 660 * scale, 400 * scale
    img = gradient(w, h, glow=(w // 2, h // 2, 260 * scale)).convert("RGBA")
    d = ImageDraw.Draw(img)
    centered(d, 44 * scale, "Serverus", font("Bold", 30 * scale), TEXT, w)
    centered(d, 88 * scale, "Drag the app onto Applications to install it", font("Regular", 14 * scale), MUTED, w)
    # An arrow from the app (165, 200) to Applications (495, 200).
    y, x0, x1 = 200 * scale, 250 * scale, 410 * scale
    d.line((x0, y, x1, y), fill=(52, 211, 153, 255), width=4 * scale)
    d.polygon([(x1 + 16 * scale, y), (x1 - 2 * scale, y - 11 * scale), (x1 - 2 * scale, y + 11 * scale)], fill=(52, 211, 153, 255))
    centered(d, 340 * scale, "No foolish typing. No silly commands.", font("Medium", 12 * scale), (52, 211, 153), w)
    return img.convert("RGB")


dmg(1).save("assets/dmg-background.png")
dmg(2).save("assets/dmg-background@2x.png")
