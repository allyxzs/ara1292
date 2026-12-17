<p align="center"><img src="assets/demo.gif" alt="ARA 1292 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1292 logo" width="120"></p>

# ARA 1292 — Painel de Marketing Local

**Alcance e visitas num relance — números, metas e funil de marketing local, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1292/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1292 visualiza números e metas de marketing local de um negócio de bairro: alcance, visitas ao perfil, cliques, ligações, rotas e conversões. Para cada métrica calcula o atingimento da meta, a variação versus o período anterior, a projeção de fim de período a partir da fração decorrida, um status de ritmo (no ritmo / atenção / atrasado), as taxas de conversão do funil entre etapas sequenciais e um score geral com teto.

- Dashboard azul-petróleo: faixa de KPIs com números grandes, funil de conversão, barras de meta com traço do ritmo decorrido
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código
- Só biblioteca padrão do Go, zero dependências, escuta só em 127.0.0.1:12920

## Interface

![ARA 1292](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go 1.22+)

```bash
./bin/ara1292 demo
./bin/ara1292 panel exemplo/painel.json
./bin/ara1292 grafico assets/grafico.svg
./bin/ara1292 serve   # http://127.0.0.1:12920
make check
```

## Demo determinística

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

Padaria fictícia, período 2026-12 com 55% decorrido, data de referência 2026-12-17. A demo acima é a saída real de `./bin/ara1292 demo`.

## Entrada de exemplo

Veja [`exemplo/painel.json`](exemplo/painel.json): `{"business":"...","period":"2026-12","elapsed":0.55,"metrics":[{"key":"reach","value":18400,"goal":25000,"previous":15200}, ...]}` com chaves `reach, visits, clicks, calls, directions, conversions`. Validação: `goal > 0`, `elapsed` em (0,1], valores >= 0, chaves conhecidas e únicas.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1292","porta":12920}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/panel` | resumo do painel para o JSON enviado |

## Testes

`make check` roda `go vet`, a suíte de testes Go (matemática do núcleo, validação, funil, determinismo do gráfico, API, dicionários trilíngues da página com o mesmo conjunto de chaves e os três READMEs linkados), regenera o gráfico e faz diff, e roda demo + panel no exemplo.

## Privacidade

Tudo roda localmente em 127.0.0.1. Sem chamadas de rede, sem CDN, sem telemetria, sem conta. Seus números nunca saem da sua máquina.

## Limites honestos

Um painel para números que você digita: não conecta a nenhuma plataforma de anúncios, mapas ou analytics, então a qualidade dos dados é sua. As projeções supõem que o ritmo atual continua linearmente (value / elapsed) e as taxas do funil seguem a ordem fixa alcance → visitas → cliques → ligações → rotas → conversões, mesmo que ligações e rotas sejam paralelas na vida real.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
