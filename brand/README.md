# Brand

<img src="icon.svg" width="96" height="96" alt="Email Verifier icon">

An envelope whose flap is a check mark: the address is checked, and no letter is sent.

## Files

| File | Use it for |
| --- | --- |
| `icon.svg` | The icon, at 32 pixels or larger |
| `icon-small.svg` | The icon, below 32 pixels |
| `icon-mono.svg` | One-color printing. It has no background and uses the text color around it |
| `icon.ico` | Windows programs |
| `logo-light.svg`, `logo-dark.svg` | The icon with the name, on light or dark backgrounds |
| `banner-light.svg`, `banner-dark.svg` | The top of the project README |
| `social-preview.svg`, `social-preview.png` | The picture shown when the project link is shared |
| `icons/` | Result and feature icons |

## Colors

| Color | Value | Use |
| --- | --- | --- |
| Blue | `#1b5fc1` | Icon background |
| Mint | `#8ff0c4` | The check mark only |
| Ink | `#14191f` | Text on light backgrounds |
| Paper | `#f5f7f9` | Light background |
| Night | `#0f1215` | Dark background |

Results always use the same icon and color, with the word next to it:

| Result | Light theme | Dark theme |
| --- | --- | --- |
| <img src="icons/valid.svg" width="16" height="16" alt=""> Valid | `#0b7a45` | `#63d596` |
| <img src="icons/invalid.svg" width="16" height="16" alt=""> Invalid | `#c0262b` | `#ff8f87` |
| <img src="icons/risky.svg" width="16" height="16" alt=""> Risky | `#8f5a00` | `#f7bd55` |
| <img src="icons/unknown.svg" width="16" height="16" alt=""> Unknown | `#59626d` | `#a5adb7` |

The files in `icons/` use one middle shade that is readable on both.

## Rules

- Leave empty space around the icon of at least a quarter of its width.
- Do not stretch, rotate or recolor it. For one color, use `icon-mono.svg`.

## Credits

The typeface is [Geist](https://vercel.com/font). Letters in the pictures are saved as shapes, so no
font is needed. The pictures in `icons/` and the result icons in the banners come from
[Lucide](https://lucide.dev), under the [license here](icons/LICENSE).
