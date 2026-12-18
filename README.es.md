# ARA 1768 — Laboratorio de Go y Juegos de Mesa

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Territorio, komi y expectativa Elo en un solo goban.**

## Qué hace

Puntuación de Go con komi, tasa de victorias y expectativa Elo — local y privado. Ingresa los números en la interfaz web o en un archivo JSON; el núcleo calcula el resumen, una recomendación y el gráfico — todo localmente, solo biblioteca estándar, cero dependencias.

## Demo (determinista, offline)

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

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

```sh
./bin/ara1768 demo
./bin/ara1768 lab exemplo/partidas.json
./bin/ara1768 grafico assets/grafico.svg
./bin/ara1768 serve   # http://127.0.0.1:17680
```

La interfaz es trilingüe (EN/PT/ES) con selector visible; el inglés es el predeterminado y la elección se guarda en localStorage.

## API

| Ruta | Descripción |
|---|---|
| `GET /` | Interfaz web trilingüe |
| `GET /api/health` | `{"ok":true,"agente":"ara1768","porta":17680}` |
| `GET /api/demo` | Resultado de la demo determinista |
| `POST /api/lab` | JSON de entrada (ver `exemplo/partidas.json`) → JSON de resumen |

## Pruebas

```sh
make check   # pruebas + diff del gráfico determinista + demo + ejemplo
```

## Privacidad

El servidor escucha solo en `127.0.0.1:17680`. Sin red externa, sin CDN, sin telemetría; tus números nunca salen de esta máquina.

## Límites honestos

Piedras muertas, seki, luchas de ko y diferencias de reglas (puntuación japonesa vs china) no se juzgan aquí.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
