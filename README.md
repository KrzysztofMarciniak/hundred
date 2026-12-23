# Hundred

Own less. Count it.

A tracker for the [100 Thing Challenge](https://livingminimally.weebly.com/100-items.html), written in Go and compiled to WebAssembly. It runs entirely in your browser.

![Hundred screenshot](screenshot.png)

## Features

- Custom item limit (default 100)
- Required items, and a storage "closet" that doesn't count toward the limit
- Linked items: a laptop needs its charger
- Custom categories and Nerd Font icons
- Search and editing
- Black/white theme that follows your browser, plus color themes
- Saved in cookies, with JSON and [TOON](https://github.com/toon-format/toon) import and export

## Quick start

You need Go 1.21+, `make` and `curl`.

```sh
make serve
```

Open http://localhost:8080. The first build downloads the icon font.

## Make targets

| Command | What it does |
|---|---|
| `make build` | Build into `dist/` |
| `make serve` | Build and serve locally |
| `make test` | Run tests |
| `make clean` | Remove `dist/` |

## Project layout

```
core/        inventory rules and file formats
cmd/serve/   local static server
web/         index.html
main_wasm.go browser UI
```

## Your data

There is no account or database. Data lives in your browser's cookies, so export a file as a backup. To host it, upload `dist/` to any static host.

## Reading

- [Living Minimally: 100 items](https://livingminimally.weebly.com/100-items.html)
- [The Minimalists: my 288 things](https://www.theminimalists.com/288/)
- [Zen Habits: the 100 things challenge](https://zenhabits.net/minimalist-fun-the-100-things-challenge/)
