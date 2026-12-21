# Polymarket Setup Dashboard: BTC 5-minute and 15-minute round signals across Bybit, Binance and OKX

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Type](https://img.shields.io/badge/type-visual%20dashboard-informational)
![Stack](https://img.shields.io/badge/stack-HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)

[Русская версия](README.ru.md)

> **The closed part is open by invitation only.** The backend, the data collection and the signal logic are in a private repository. We are ready to collaborate: write to [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com).

**Polymarket Setup Dashboard** is a visual setup dashboard for Polymarket Bitcoin "Up or Down" rounds. It shows, in one screen, how the BTC price moves on Bybit, Binance and OKX compared with the Polymarket price, how far the Polymarket price is from the round strike, what the UP and DOWN sides cost, how much time is left in the round, and whether a signal exists or the system is waiting. It works in 5-minute and 15-minute round modes.

**It only shows data. It does not place orders and does not trade.**

> **Disclaimer.** This is a visual tool and a frozen demo, not financial advice. It does not promise profit. Prediction markets and crypto trading are restricted in some countries: check your local law. Not affiliated with Polymarket, Bybit, Binance, OKX or TradingView. Trademarks belong to their owners.

![How to read the dashboard](assets/dashboard-annotated.png)

## Live demo

Open the [demo page](https://episode-lab.github.io/Polymarket-Setup-Dashboard/). It is a **frozen snapshot** recorded on 2026-12-21 at 11:23 UTC. All buttons work: the 5m / 15m switch, exchange lines on and off, colours and widths. The chart does not move, and the clock is stopped. The numbers in the tiles (for example successful signals and win rate) are values from that moment, not a track record.

## What the dashboard shows

| Block | What it shows |
|---|---|
| Exchange tiles (Bybit, Binance, OKX) | Last price, the signal of that exchange (UP, DOWN or WAIT), successful signals out of all signals, win rate |
| Polymarket | 30-second time-weighted average (TWAP) of the BTC price on Polymarket |
| Round strike | The Polymarket price at the start of the current round |
| Deviation | Polymarket price minus strike |
| UP / DOWN | Current best ask of each side, in cents (0 to 100) |
| Round ends in | Time left in the current round |
| Signal | UP or DOWN when a lean exists, WAIT while the decision window is open |
| Successful / Win rate | Signals that matched the round result, out of all signals |
| Flow gauges | Volume flow intensity, climax percentiles (volume and delta), aggregated power, built from perpetual futures trades |

## What is on the chart

| Element | Meaning |
|---|---|
| Orange, green and yellow lines | BTC price on Bybit, Binance and OKX (OKX is off by default) |
| Blue line | Polymarket 30-second TWAP |
| Dotted line | Round strike, restarted in every round |
| Grey vertical lines | Round boundaries (5-minute or 15-minute segments) |
| Red dashed lines | Round end (stop line) |
| 5m / 15m switch | Changes the round length and the whole chart |

## Open part and closed part

- **Open in this repository:** the dashboard page, the frozen data, the screenshots and the Go TWAP window in [`core/`](core/).
- **Closed:** the backend, the data collection and the signal logic. They live in a private repository.

## Technology

| Part | Language and tools | Where |
|---|---|---|
| Backend engine: price streams, Polymarket feed, signals, win-rate statistics | **Go** (WebSocket and HTTP clients) | Private repository |
| TWAP window (30 and 60 seconds) | **Go**, standard library only, with tests | [`core/`](core/) in this repository |
| Data storage | CSV logs, one file per series | Private repository |
| Dashboard page | **HTML and JavaScript**, [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) | This repository |
| Frozen demo | The same page with recorded data, no server needed | This repository |

The engine is written in Go. The open [`core/`](core/) package shows its TWAP window. The rest of the engine stays private.

## Win rate of the trading system

The system records every signal and checks it when the round ends. A signal is **correct** when its direction (Up or Down) matches the round result.

| Signal source | Records | Correct | Win rate |
|---|---|---|---|
| Bybit | 3,459 | 2,023 | 58.5% |
| Binance | 3,138 | 1,856 | 59.1% |
| OKX | 3,223 | 1,899 | 58.9% |
| TWAP | 4,136 | 2,415 | 58.4% |
| **All sources** | **13,956** | **8,193** | **58.7%** |

- **Period:** 2026-09-14 to 2026-12-20, 7,391 five-minute rounds. The 15-minute mode has no statistics yet.
- **What it is not:** this is the share of correct signal directions, not profit. It does not include the price paid for the UP or DOWN side, or fees.
- **Status:** the figure covers the whole recording period and will be updated from fresh data. Past results do not promise future results.

## Data note

- The exchange lines are BTC-USDT perpetual futures prices.
- The Polymarket line is a 30-second average computed from a live Polymarket price feed. It is not the Chainlink value that Polymarket uses to settle a round, so the strike can differ from the official one by a few dollars.

## Work with us

Want to continue the development, connect your own data or get the signal engine for your community? Write to **epiai.lab@gmail.com**. The signal logic and the live backend are available by agreement.

## Run it locally

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

The page loads the chart library from a public CDN, so you need internet access.

## Credits

Charts: [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0), loaded from unpkg.

*Keywords: Polymarket dashboard, Polymarket BTC Up or Down, Polymarket 5 minute, Polymarket 15 minute, Bybit Binance OKX price comparison, crypto signal dashboard, strike deviation, TWAP, win rate, prediction market tools.*
