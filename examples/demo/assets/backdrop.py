"""Draws the gallery's sample backdrop: a lake at dusk, with grain.

The demo needs an image with edges and texture behind the glass. A flat
gradient shows a pane's tint but not what its blur does, and the repository
should not carry a photograph of anyone else's, so this draws one: sky, sun,
clouds, three ridges, the water under them, and the grain a camera adds. The
result is the same every run.

    python3 backdrop.py backdrop.jpg     # run from this directory

Needs Pillow and numpy. `go run ./examples/demo -photo your.jpg` shows your
own picture in the Photo backdrop instead.
"""
import sys

import numpy as np
from PIL import Image, ImageFilter

W, H = 1600, 1000
rng = np.random.default_rng(7)


def mix(img, color, alpha):
    a = np.asarray(alpha, float)
    if a.ndim:
        a = a[..., None]
    return img * (1 - a) + np.array(color, float) * a


def sky():
    top, mid, low = (24, 34, 68), (118, 116, 158), (246, 172, 116)
    y = np.linspace(0, 1, H)[:, None]
    t_low = np.clip((y - 0.60) / 0.40, 0, 1) ** 0.85
    t_mid = np.clip(y / 0.60, 0, 1) ** 1.4
    img = np.zeros((H, W, 3))
    for c in range(3):
        img[:, :, c] = np.where(y < 0.60, mid[c] + (top[c] - mid[c]) * (1 - t_mid),
                                mid[c] + (low[c] - mid[c]) * t_low)
    return img


def glow(img, cx, cy, radius, color, strength):
    ys, xs = np.mgrid[0:H, 0:W]
    d = np.sqrt(((xs - cx) / radius) ** 2 + ((ys - cy) / radius) ** 2)
    return mix(img, color, np.clip(1 - d, 0, 1) ** 2.2 * strength)


def clouds(img):
    noise = rng.standard_normal((36, 56))
    noise = (noise - noise.min()) / 6
    small = Image.fromarray(np.clip(noise * 255, 0, 255).astype(np.uint8)).resize((W, H), Image.BICUBIC)
    small = np.asarray(small.filter(ImageFilter.GaussianBlur(7)), float) / 255
    band = np.clip(1 - np.abs(np.linspace(0, 1, H)[:, None] - 0.42) / 0.34, 0, 1) ** 1.6
    lit = np.clip((small - 0.42) * 1.8, 0, 1) * band
    img = mix(img, (255, 198, 178), lit * 0.5)
    shade = np.clip((0.55 - small) * 1.4, 0, 1) * band
    return mix(img, (92, 78, 112), shade * 0.35)


def ridge(img, base, amp, color, seed, rim):
    r = np.random.default_rng(seed)
    x = np.linspace(0, 1, W)
    n = np.zeros(W)
    for k, w in ((1, 0.55), (2, 0.28), (4, 0.13), (8, 0.06), (17, 0.03)):
        n += w * np.sin(2 * np.pi * k * x + r.uniform(0, 6.3))
    n /= np.abs(n).max()
    line = (base + amp * n) * H
    ys = np.arange(H)[:, None]
    body = ys > line
    out = np.where(body[..., None], np.array(color, float), img)
    # The sun catches the top of the ridge: a thin line just under it.
    edge = body & (ys <= line + 2.5)
    out = np.where(edge[..., None], np.array(rim, float), out)
    return out


def stars(img):
    ys = rng.integers(0, int(H * 0.45), 260)
    xs = rng.integers(0, W, 260)
    for y, x in zip(ys, xs):
        a = rng.uniform(0.15, 0.7)
        img[max(0, y - 1):y + 2, max(0, x - 1):x + 2] = mix(
            img[max(0, y - 1):y + 2, max(0, x - 1):x + 2], (255, 248, 230), a)
    return img


def main(path):
    img = sky()
    img = glow(img, W * 0.62, H * 0.63, 460, (255, 214, 150), 0.8)
    img = glow(img, W * 0.62, H * 0.63, 110, (255, 246, 226), 0.9)
    img = stars(img)
    img = clouds(img)
    img = ridge(img, 0.605, 0.045, (104, 98, 128), 3, (196, 168, 176))
    img = ridge(img, 0.665, 0.035, (66, 64, 92), 9, (168, 138, 152))
    img = ridge(img, 0.735, 0.028, (36, 38, 58), 21, (120, 96, 116))

    # Water: the sky again, mirrored and softened, with the sun's path on it.
    shore = int(H * 0.80)
    mirrored = Image.fromarray(np.clip(img[shore - (H - shore):shore][::-1], 0, 255).astype(np.uint8))
    water = np.asarray(mirrored.filter(ImageFilter.GaussianBlur(2.5)).resize((W, H - shore)), float)
    x = np.arange(W)[None, :]
    path_light = np.exp(-((x - W * 0.62) / (W * 0.05)) ** 2) * np.linspace(0.35, 0, H - shore)[:, None]
    water = mix(water, (255, 226, 190), path_light)
    water *= np.linspace(0.78, 0.55, H - shore)[:, None, None]
    img[shore:] = water

    img += rng.normal(0, 3.5, (H, W, 3))
    ys, xs = np.mgrid[0:H, 0:W]
    v = np.sqrt(((xs - W / 2) / (W / 2)) ** 2 + ((ys - H / 2) / (H / 2)) ** 2)
    img *= (1 - np.clip((v - 0.55) / 0.9, 0, 1) * 0.32)[..., None]
    Image.fromarray(np.clip(img, 0, 255).astype(np.uint8)).save(path, quality=86, optimize=True)
    print(path)


main(sys.argv[1] if len(sys.argv) > 1 else "backdrop.jpg")
