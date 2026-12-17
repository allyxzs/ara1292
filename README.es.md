<p align="center"><img src="assets/demo.gif" alt="ARA 1292 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1292 logo" width="120"></p>

# ARA 1292 — Panel de Marketing Local

**Alcance y visitas de un vistazo — números, metas y embudo de marketing local, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1292/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1292 visualiza números y metas de marketing local de un negocio de barrio: alcance, visitas al perfil, clics, llamadas, cómo llegar y conversiones. Para cada métrica calcula el cumplimiento de la meta, la variación frente al período anterior, la proyección de fin de período desde la fracción transcurrida, un estado de ritmo (en ritmo / atención / atrasado), las tasas de conversión del embudo entre etapas secuenciales y una puntuación general con tope.

- Panel azul petróleo: franja de KPI con números grandes, embudo de conversión, barras de meta con marca del ritmo transcurrido
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código
- Solo biblioteca estándar de Go, cero dependencias, escucha solo en 127.0.0.1:12920

## Interfaz

![ARA 1292](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go 1.22+)

```bash
./bin/ara1292 demo
./bin/ara1292 panel exemplo/painel.json
./bin/ara1292 grafico assets/grafico.svg
./bin/ara1292 serve   # http://127.0.0.1:12920
make check
```

## Demo determinista

```text
ARA 1292 — Local Marketing Panel (demo, 2026-12-17)
Padaria Horizonte (fictional) · 2026-12 · elapsed 55% · score 69.20
- Reach                 18400 / 25000     73.60% of goal  change +21.05%  projection    33455 (133.82%)  on track
- Profile visits         3200 / 5000      64.00% of goal  change +10.34%  projection     5818 (116.36%)  on track
- Clicks                 1450 / 2000      72.50% of goal  change +22.88%  projection     2636 (131.82%)  on track
- Calls                   210 / 300       70.00% of goal  change +13.51%  projection      382 (127.27%)  on track
- Directions              640 / 900       71.11% of goal  change +23.08%  projection     1164 (129.29%)  on track
- Conversions             128 / 200       64.00% of goal  change +33.33%  projection      233 (116.36%)  on track
  funnel Reach -> Profile visits: 17.39%
  funnel Profile visits -> Clicks: 45.31%
  funnel Clicks -> Calls: 14.48%
  funnel Calls -> Directions: 304.76%
  funnel Directions -> Conversions: 20.00%
on_track 6 · watch 0 · behind 0 · best Reach · worst Profile visits
```

Panadería ficticia, período 2026-12 con 55% transcurrido, fecha de referencia 2026-12-17. La demo anterior es la salida real de `./bin/ara1292 demo`.

## Entrada de ejemplo

Mira [`exemplo/painel.json`](exemplo/painel.json): `{"business":"...","period":"2026-12","elapsed":0.55,"metrics":[{"key":"reach","value":18400,"goal":25000,"previous":15200}, ...]}` con claves `reach, visits, clicks, calls, directions, conversions`. Validación: `goal > 0`, `elapsed` en (0,1], valores >= 0, claves conocidas y únicas.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1292","porta":12920}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/panel` | resumen del panel para el JSON enviado |

## Pruebas

`make check` ejecuta `go vet`, la suite de pruebas Go (matemática del núcleo, validación, embudo, determinismo del gráfico, API, diccionarios trilingües de la página con el mismo conjunto de claves y los tres README enlazados), regenera el gráfico y hace diff, y ejecuta demo + panel en el ejemplo.

## Privacidad

Todo se ejecuta localmente en 127.0.0.1. Sin llamadas de red, sin CDN, sin telemetría, sin cuenta. Tus números nunca salen de tu máquina.

## Límites honestos

Un panel para números que escribes: no se conecta a ninguna plataforma de anuncios, mapas o analítica, así que la calidad de los datos es tuya. Las proyecciones suponen que el ritmo actual continúa linealmente (value / elapsed) y las tasas del embudo siguen el orden fijo alcance → visitas → clics → llamadas → cómo llegar → conversiones, aunque llamadas y cómo llegar sean paralelas en la vida real.

## Licencia

MIT — mira [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
