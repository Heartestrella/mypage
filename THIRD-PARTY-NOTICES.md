# Third-party notices

## Project license

go-homepage is distributed under the **MIT License**. The complete license text is in [LICENSE](LICENSE).

Third-party code and packages retain their own licenses as listed below.

## Design reference

The multi-source lyrics retrieval strategy (source chain, unified metadata scoring, query variants, local-file fallback and failure back-off) in `wallpaper/companion/lyrics_*.go` and `static/plugins/lyrics.js` is an independent Go/JavaScript implementation informed by [AF Media Bar](https://github.com/af-desktop/AF-Media-Bar) (Copyright (c) 2026 AmorFate, MIT License). No source code was copied; the scoring weights and retrieval order were used as a design reference.

## Bundled vendor files

| File | Project | License |
| --- | --- | --- |
| `static/vendor/lyrica.js`, `web/vendor/lyrica.js` | Lyrica | see `*.LICENSE` alongside the file |

## Runtime dependencies (not bundled)

The companion lyrics endpoint talks to the public JSON APIs of LRCLIB, NetEase Cloud Music, QQ Music, Kugou Music and Soda Music at runtime. Those services are not part of this project and their terms apply. Lyric text retrieved from them is displayed on demand and is not redistributed. The static page (no companion) only talks to LRCLIB.

API paths and the request/response envelopes for NetEase (`eapi`) and QQ Music (`musicu.fcg`, `lyric_download.fcg`) were cross-checked against [Lyricify-Lyrics-Helper](https://github.com/WXRIW/Lyricify-Lyrics-Helper) (Apache-2.0). The Go implementation is original; no code was copied.

Known limitations (as of 0.4.0): the Soda Music search endpoint returns an empty body and the provider is currently non-functional; the public NetEase search frequently returns cover versions instead of the original for popular tracks.
