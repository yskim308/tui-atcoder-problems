# tui-atcoder-problems

A fast, keyboard-driven Terminal UI for [AtCoder Problems](https://kenkoooo.com/atcoder/), built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

![Demo](assets/tui-demo.gif)

## Credits

This project is a TUI client inspired by and powered by **[kenkoooo/AtCoderProblems](https://github.com/kenkoooo/AtCoderProblems)**. All contest metadata, difficulty models, and submission APIs come from kenkoooo's AtCoder Problems project (with rating history from `atcoder.jp`).

## Features

- **Table of Contests** — Browse `ABC`, `ARC`, `AGC`, `AHC`, and `Others` in a 2D difficulty-colored grid with AC/Attempted shading, search (`/`), and filters (`d`, `f`).
- **User Tab** — In order:
  1. **Recommendations** — Easy (~80%), Moderate (~50%), and Difficult (~20%) unsolved problems with scrollable `10 / 50 / 100` buckets (`n`) and experimental difficulty toggle (`x`).
  2. **Progress Charts** — Side-by-side Daily AC Heatmap and Cumulative AC climbing chart with current/longest streaks.
  3. **Difficulty Pies** — Circular Braille donut gauges for all 8 AtCoder rating tiers (Gray → Red).
- **Offline-first caching** — Caches static resources (`ETag`/12h TTL) and incrementally syncs submissions (`≤ 1 req/s`).

## Install & Run

```bash
go build -o atcoder-tui ./cmd/atcoder-tui
./atcoder-tui --user <your_atcoder_handle>
```

Or run `./atcoder-tui` and press `u` inside the app to set and save your handle.

## Keybindings

| Key | Action |
|---|---|
| `Tab` / `Shift+Tab` | Switch between **Table of Contests** and **User** tabs |
| `u` | Set / switch AtCoder handle |
| `r` / `R` | Sync submissions / force refresh static resources |
| `h` `j` `k` `l` | Navigate grid or recommendation buckets |
| `1`–`5` or `[` `]` | Switch contest category (Table) or jump to section `1`/`2`/`3` (User) |
| `/` | Search contests and problems (Table) |
| `d` / `f` | Toggle difficulty colors / hide all-AC contests (Table) |
| `n` / `x` | Cycle `10/50/100` recommendations / toggle experimental difficulty (User) |
| `Enter` / `o` | Open selected problem on `atcoder.jp` |
| `y` | Copy problem URL |
| `?` / `q` | Help / Quit |

## License

[MIT](LICENSE)
