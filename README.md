# ARA 1768 — Go and Board Games Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Territory, komi and Elo expectation on one goban.**

## What it does

Go scoring with komi plus win-rate and Elo expectation — local and private. Enter the numbers in the web UI or a JSON file; the core computes the summary, a recommendation and the chart — all locally, standard library only, zero dependencies.

## Demo (deterministic, offline)

```text
score_diff -2.5
winrate 58%
expected 41%
rating_delta +129.7
black_area 142
white_area 144.5
winner White by 2.5
board_points 361
recommendation @rec_close_game
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```sh
./bin/ara1768 demo
./bin/ara1768 lab exemplo/partidas.json
./bin/ara1768 grafico assets/grafico.svg
./bin/ara1768 serve   # http://127.0.0.1:17680
```

The interface is trilingual (EN/PT/ES) with a visible selector; English is the default and the choice is saved in localStorage.

## API

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI |
| `GET /api/health` | `{"ok":true,"agente":"ara1768","porta":17680}` |
| `GET /api/demo` | Deterministic demo result |
| `POST /api/lab` | JSON input (see `exemplo/partidas.json`) → summary JSON |

## Tests

```sh
make check   # tests + deterministic chart diff + demo + example
```

## Privacy

The server binds only to `127.0.0.1:17680`. No external network, no CDN, no telemetry; your numbers never leave this machine.

## Honest limits

Dead-stone status, seki, ko fights and rule-set differences (Japanese vs Chinese scoring) are not adjudicated here.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
