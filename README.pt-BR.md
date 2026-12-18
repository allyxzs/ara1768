# ARA 1768 — Laboratório de Go e Jogos de Tabuleiro

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Território, komi e expectativa Elo num só goban.**

## O que faz

Pontuação de Go com komi, taxa de vitórias e expectativa Elo — local e privado. Informe os números na interface web ou num arquivo JSON; o núcleo calcula o resumo, uma recomendação e o gráfico — tudo localmente, só biblioteca padrão, zero dependências.

## Demo (determinística, offline)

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

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1768 demo
./bin/ara1768 lab exemplo/partidas.json
./bin/ara1768 grafico assets/grafico.svg
./bin/ara1768 serve   # http://127.0.0.1:17680
```

A interface é trilíngue (EN/PT/ES) com seletor visível; inglês é o padrão e a escolha fica salva em localStorage.

## API

| Rota | Descrição |
|---|---|
| `GET /` | Interface web trilíngue |
| `GET /api/health` | `{"ok":true,"agente":"ara1768","porta":17680}` |
| `GET /api/demo` | Resultado da demo determinística |
| `POST /api/lab` | JSON de entrada (veja `exemplo/partidas.json`) → JSON de resumo |

## Testes

```sh
make check   # testes + diff do gráfico determinístico + demo + exemplo
```

## Privacidade

O servidor escuta só em `127.0.0.1:17680`. Sem rede externa, sem CDN, sem telemetria; seus números nunca saem desta máquina.

## Limites honestos

Pedras mortas, seki, lutas de ko e diferenças de regras (pontuação japonesa vs chinesa) não são julgadas aqui.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
