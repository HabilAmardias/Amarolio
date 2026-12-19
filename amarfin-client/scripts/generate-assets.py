#!/usr/bin/env python3
"""Generate Amarfin brand raster assets (favicon PNGs, Apple touch icon, OG image).

Run from the amarfin-client directory:

    python3 scripts/generate-assets.py

Requires Pillow. This is a one-off design task, not part of the app build.
"""

from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parent.parent
STATIC = ROOT / "static"

BG = (243, 241, 236)
SURFACE = (250, 249, 245)
INK = (30, 42, 38)
SOFT = (76, 90, 84)
MUTED = (94, 108, 102)
PRIMARY = (47, 111, 94)
PRIMARY_SOFT = (220, 232, 225)
BORDER = (226, 221, 210)
CLAY = (161, 82, 46)

SERIF = "/System/Library/Fonts/Supplemental/Georgia.ttf"
SERIF_BOLD = "/System/Library/Fonts/Supplemental/Georgia Bold.ttf"
SERIF_ITALIC = "/System/Library/Fonts/Supplemental/Georgia Italic.ttf"
SANS = "/System/Library/Fonts/Avenir Next.ttc"


def font(path: str, size: int, index: int = 0) -> ImageFont.FreeTypeFont:
    return ImageFont.truetype(path, size, index=index)


def sans_regular(size: int) -> ImageFont.FreeTypeFont:
    # Avenir Next.ttc: usually 0 = Bold, 1 = Bold Italic, 2 = Italic, 3 = Medium,
    # 4 = Medium Italic, 5 = Regular. Pick the first face that reports Regular.
    for index in range(12):
        try:
            candidate = font(SANS, size, index)
        except OSError:
            break
        if candidate.getname()[1] == "Regular":
            return candidate
    return font(SANS, size, 0)


def sans_bold(size: int) -> ImageFont.FreeTypeFont:
    for index in range(12):
        try:
            candidate = font(SANS, size, index)
        except OSError:
            break
        if candidate.getname()[1] in {"Bold", "Demi Bold"}:
            return candidate
    return font(SANS, size, 0)


def rounded_mask(size: int, radius: int) -> Image.Image:
    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, size - 1, size - 1), radius=radius, fill=255)
    return mask


def draw_mark(draw: ImageDraw.ImageDraw, cx: int, cy: int, scale: float, ink=BG, disc=PRIMARY):
    radius = 20 * scale
    draw.ellipse((cx - radius, cy - radius, cx + radius, cy + radius), fill=disc)

    left = cx - 11 * scale
    right = cx + 11 * scale
    top = cy - 6.3 * scale
    bottom = cy + 15 * scale
    draw.arc(
        (left, top, right, bottom),
        start=180,
        end=360,
        fill=ink,
        width=max(2, round(4.5 * scale)),
    )
    dot = 2.8 * scale
    draw.ellipse((cx - dot, cy + 11 - dot, cx + dot, cy + 11 + dot), fill=ink)


def make_icon(size: int) -> Image.Image:
    image = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    radius = round(size * 0.22)
    draw.rounded_rectangle((0, 0, size, size), radius=radius, fill=BG)
    draw_mark(draw, size // 2, size // 2, size / 64)
    return image


def shadowed_rect(
    canvas: Image.Image,
    box: tuple[int, int, int, int],
    radius: int,
    fill,
    shadow_alpha: int = 38,
    offset: tuple[int, int] = (10, 14),
    blur: int = 18,
) -> None:
    shadow = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    ImageDraw.Draw(shadow).rounded_rectangle(
        (box[0] + offset[0], box[1] + offset[1], box[2] + offset[0], box[3] + offset[1]),
        radius=radius,
        fill=(35, 48, 42, shadow_alpha),
    )
    canvas.alpha_composite(shadow.filter(ImageFilter.GaussianBlur(blur)))
    ImageDraw.Draw(canvas).rounded_rectangle(box, radius=radius, fill=fill)


def build_og() -> Image.Image:
    width, height = 1200, 630
    canvas = Image.new("RGBA", (width, height), BG + (255,))

    # soft light pools
    light = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    glow = ImageDraw.Draw(light)
    glow.ellipse((-160, -260, 760, 420), fill=(255, 255, 255, 190))
    glow.ellipse((720, -220, 1380, 380), fill=PRIMARY_SOFT + (150,))
    glow.ellipse((260, 420, 1000, 900), fill=(234, 230, 221, 190))
    canvas.alpha_composite(light.filter(ImageFilter.GaussianBlur(90)))

    draw = ImageDraw.Draw(canvas)

    # main soft card
    shadowed_rect(canvas, (64, 56, 1136, 574), 40, SURFACE, shadow_alpha=42)
    draw = ImageDraw.Draw(canvas)
    draw.rounded_rectangle((64, 56, 1136, 574), radius=40, outline=BORDER, width=1)

    # brand
    draw_mark(draw, 132, 128, 1.15)
    draw.text((168, 108), "amarfin", font=font(SERIF_BOLD, 46), fill=INK)

    # headline
    draw.text((128, 196), "Your money,", font=font(SERIF_BOLD, 66), fill=INK)
    draw.text((128, 274), "calmly", font=font(SERIF_ITALIC, 66), fill=PRIMARY)
    calmly_width = draw.textlength("calmly", font=font(SERIF_ITALIC, 66))
    draw.text((128 + calmly_width + 16, 274), "in view.", font=font(SERIF_BOLD, 66), fill=INK)

    subtitle = "A calm personal finance tracker for income,\nspending, categories and monthly rhythm."
    draw.multiline_text((128, 382), subtitle, font=sans_regular(24), fill=SOFT, spacing=10)

    draw.text((128, 500), "fin.amarolio.id", font=sans_bold(22), fill=MUTED)
    draw.line((128, 512, 128 + 150, 512), fill=BORDER, width=1)

    # mock dashboard panel
    shadowed_rect(canvas, (696, 118, 1080, 512), 28, BG, shadow_alpha=30, offset=(8, 10), blur=14)
    draw = ImageDraw.Draw(canvas)
    draw.rounded_rectangle((696, 118, 1080, 512), radius=28, outline=BORDER, width=1)

    draw.text((728, 146), "THIS MONTH", font=sans_bold(15), fill=MUTED)
    draw.rounded_rectangle((964, 142, 1048, 172), radius=15, fill=SURFACE, outline=BORDER)
    draw.text((976, 148), "Example", font=sans_regular(13), fill=MUTED)

    draw.text((728, 186), "+Rp 3.060.000", font=sans_bold(38), fill=PRIMARY)
    draw.text((728, 236), "Net after expenses", font=sans_regular(15), fill=MUTED)

    chip_y = 272
    for x, label, value, color in (
        (728, "IN", "+Rp 8.240.000", PRIMARY),
        (888, "OUT", "−Rp 5.180.000", CLAY),
    ):
        draw.rounded_rectangle((x, chip_y, x + 148, chip_y + 62), radius=14, fill=SURFACE, outline=BORDER)
        draw.text((x + 14, chip_y + 9), label, font=sans_bold(11), fill=MUTED)
        draw.text((x + 14, chip_y + 26), value, font=sans_bold(17), fill=color)

    bars = (
        ("Food", 0.92, 1450000),
        ("Travel", 0.62, 980000),
        ("Shopping", 0.48, 760000),
        ("Hobby", 0.33, 520000),
    )
    y = 364
    for label, share, _amount in bars:
        draw.text((728, y - 4), label, font=sans_regular(16), fill=SOFT)
        track = (728, y + 22, 1048, y + 30)
        draw.rounded_rectangle(track, radius=4, fill=(234, 230, 221))
        draw.rounded_rectangle(
            (track[0], track[1], track[0] + int((track[2] - track[0]) * share), track[3]),
            radius=4,
            fill=PRIMARY,
        )
        y += 38

    return canvas.convert("RGB")


def main() -> None:
    STATIC.mkdir(parents=True, exist_ok=True)

    for size, name in ((512, "icon-512.png"), (192, "icon-192.png"), (180, "apple-touch-icon.png")):
        make_icon(size).save(STATIC / name)

    build_og().save(STATIC / "og.png", optimize=True)
    print("wrote", STATIC / "og.png")


if __name__ == "__main__":
    main()
