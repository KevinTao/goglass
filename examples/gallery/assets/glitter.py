"""Draws the gallery's black glitter backdrop.

A sheet of glitter is not a starfield. It is a dense dust of tiny facets, most
of them dim, that each catch a little of the room's light. This draws one with
a light falling from the upper left, at 45 degrees: the flecks there are
brighter and catch a longer glint, and the sheet falls away to the lower right.
The flecks are a pixel or three, never a blob, so a pane's blur smears a
texture rather than a sky of stars.

    python3 glitter.py glitter.jpg     # run from this directory

Needs Pillow and numpy. The seed is fixed, so the sheet is the same every run.
"""
import sys

import numpy as np
from PIL import Image

W, H = 1600, 1133
rng = np.random.default_rng(23)

# The light comes from the upper left, at 45 degrees. Across the sheet, `s` runs
# from 0 there to 1 at the lower right, and `diag` is the light's strength:
# bright at the top left, gone at the bottom right.
YY, XX = np.mgrid[0:H, 0:W]
U, V = XX / (W - 1), YY / (H - 1)
S = (U + V) / 2
DIAG = 1 - S
BAND = np.exp(-((S - 0.32) / 0.22) ** 2)
LIGHT = 0.55 + 0.75 * DIAG + 0.22 * BAND


def noise(scale, lo=0.0, hi=1.0):
    """A smooth field of noise across the sheet, from lo to hi."""
    h, w = max(2, H // scale), max(2, W // scale)
    n = rng.normal(size=(h, w))
    n = (n - n.min()) / (n.max() - n.min())
    small = Image.fromarray((n * 255).astype(np.uint8))
    field = small.resize((W, H), Image.BICUBIC)
    return lo + (hi - lo) * np.asarray(field, float) / 255


def main(path):
    # The ground: black, with the light's own sheen across it. The upper left
    # is lifted a little toward the room; the lower right falls almost to black
    # and takes a faint warm cast, as a sheet turned away from the window does.
    base = np.empty((H, W, 3), float)
    base[...] = (4.0, 4.0, 5.5)
    base += DIAG[..., None] * np.array((9.0, 10.5, 14.0))
    base += BAND[..., None] * np.array((4.0, 4.0, 5.0))
    base += (1 - DIAG)[..., None] * np.array((5.0, 3.5, 2.5))

    # The sheet's own unevenness: broad mottling, and the fine crinkle of the
    # backing showing through.
    base += (noise(40) - 0.5)[..., None] * np.array((6.0, 6.0, 7.0))
    base += (noise(3) - 0.5)[..., None] * 3.0

    # The flecks. Each is a point, never a blob: a flake of glitter catches the
    # light in a point, and a point is what makes the sheet read as glitter
    # rather than as stars.
    n = 360_000
    x = rng.integers(0, W, n)
    y = rng.integers(0, H, n)
    bright = 0.05 + 0.80 * rng.random(n) ** 3.0

    # A real sheet clumps: some patches catch the light far more than others.
    clump = noise(30)
    bright *= 0.45 + 1.1 * clump[y, x]

    # The 45 degree light decides how much of each fleck the eye sees. Along the
    # lit diagonal the flecks are brighter; away from it they sink into the
    # black.
    bright *= 0.55 + 0.75 * LIGHT[y, x]
    elite = rng.random(n) < 0.012
    bright[elite] = 0.88 + 0.12 * rng.random(np.count_nonzero(elite))
    bright = np.clip(bright, 0, 1)

    # Silver is most of it; some flecks are champagne, a few cool, a very few
    # with a warm pink cast.
    tint = np.ones((n, 3))
    pick = rng.random(n)
    tint[pick < 0.10] = (1.00, 0.93, 0.82)
    tint[(pick >= 0.10) & (pick < 0.16)] = (0.82, 0.90, 1.00)
    tint[(pick >= 0.16) & (pick < 0.18)] = (1.00, 0.86, 0.88)

    # The light does not make every facet the same size: a fleck that faces it
    # squarely throws a longer glint than one turned away. A glint is one, two
    # or three pixels along the light's 45 degree diagonal, and a few lean the
    # other way where the sheet's crinkle turns them.
    facing = bright * (0.35 + 0.65 * LIGHT[y, x])
    p2 = np.clip(0.10 + 0.55 * facing**1.4, 0, 0.72)
    size = np.ones(n, np.int8)
    size += (rng.random(n) < p2).astype(np.int8)
    size += (rng.random(n) < p2 * 0.30).astype(np.int8)
    down = rng.random(n) < 0.72
    dx = np.ones(n, np.int8)
    dy = np.where(down, 1, -1).astype(np.int8)

    flecks = np.zeros((H, W, 3))
    for c in range(3):
        flecks[..., c] = np.bincount(y * W + x, weights=bright * tint[:, c],
                                     minlength=H * W).reshape(H, W)

    # The glint's second pixel, and for the longest ones a third, each dimmer
    # than the core: a streak of light, not a flare.
    for step, keep, weight in ((1, size >= 2, 0.62), (2, size >= 3, 0.36)):
        idx = np.flatnonzero(keep)
        xs = (x[idx] + step * dx[idx]) % W
        ys = (y[idx] + step * dy[idx]) % H
        for c in range(3):
            np.add.at(flecks[..., c], (ys, xs),
                      bright[idx] * weight * tint[idx, c])

    img = base + flecks * 235
    img += rng.normal(0, 1.2, (H, W, 3))

    # A shallow vignette only at the far corners: the light itself is the
    # sheet's falloff, so the corners keep the diagonal's direction.
    r = np.sqrt(((U - 0.5) / 0.5) ** 2 + ((V - 0.5) / 0.5) ** 2)
    img *= (1 - np.clip((r - 0.9) / 0.8, 0, 1) * 0.12)[..., None]

    Image.fromarray(np.clip(img, 0, 255).astype(np.uint8)).save(
        path, quality=91, optimize=True)
    print(path)


main(sys.argv[1] if len(sys.argv) > 1 else "glitter.jpg")
