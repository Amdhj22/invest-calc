# investment-calc

A terminal-based compound interest calculator built with [Bubble Tea v2](https://charm.land/bubbletea/v2).

## Features

- Input initial amount, monthly additional contribution, years, and annual rate
- Visualizes year-by-year growth with an ASCII bar chart
- Shows total investment, profit (with % return), and final value
- Keyboard navigation between fields

## Demo

```
╭────────────────────────────────────────────────────────────────────────────────────╮
│                                                                                    │
│   Investment Calculator                                                            │
│                                                                                    │
│   > Amount                                                                         │
│   10000                                                                            │
│                                                                                    │
│   Additional                                                                       │
│   500                                                                              │
│   ...                                                                              │
╰────────────────────────────────────────────────────────────────────────────────────╯
```

## Installation

Requires Go 1.21+.

```bash
git clone https://github.com/Amdhj22/investment-calc.git
cd investment-calc
go build -o investment-calc .
./investment-calc
```

Or run directly:

```bash
go run .
```

## Usage

| Key              | Action                  |
|------------------|-------------------------|
| `Tab` / `Down`   | Next field              |
| `Shift+Tab` / `Up` | Previous field        |
| `Enter`          | Confirm / Calculate     |
| `r`              | Reset (from result)     |
| `q` / `Ctrl+C`   | Quit                    |

## Fields

| Field      | Description                          | Constraints        |
|------------|--------------------------------------|--------------------|
| Amount     | Initial investment                   | > 0                |
| Additional | Monthly additional contribution      | ≥ 0                |
| Years      | Investment period                    | 1 – 50             |
| Rate       | Annual interest rate (%)             | 0 – 100            |

## Tech Stack

- [charm.land/bubbletea/v2](https://charm.land/bubbletea/v2) — TUI framework
- [charm.land/bubbles/v2](https://charm.land/bubbles/v2) — UI components
- [charm.land/lipgloss/v2](https://charm.land/lipgloss/v2) — Terminal styling

## License

MIT
