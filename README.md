# Polymarket Setup Dashboard 2.1: BTC Up or Down rounds with order books, candles and support/resistance zones

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Version](https://img.shields.io/badge/version-2.1-orange)
![Status](https://img.shields.io/badge/status-research%20project-informational)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)
![Price](https://img.shields.io/badge/price-nothing%20is%20sold-success)

**English** · [Русский](README.ru.md) · [Українська](README.uk.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Türkçe](README.tr.md) · [Español](README.es.md)

[Changelog](CHANGELOG.md) · [Demo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)

**Polymarket Setup Dashboard** is an analytics screen for Polymarket Bitcoin "Up or Down" 5-minute rounds. One page shows the round (price to beat, time left, Up and Down prices), the BTC price on Bybit, Binance and OKX as lines or candles, support and resistance zones, the Polymarket order book, the perpetual futures order books of three exchanges, flow gauges and a log of direction signals with their results.

**It only shows data. It does not place orders, does not hold keys to any account and does not trade.**

> **Disclaimer.** This is a **research project**. **Nothing is sold here:** no subscriptions, no paid features, no payments, no trading signals as a service. The dashboard is analytics only and is not financial advice, not an offer and not a recommendation to buy, sell or trade. Signals and win rates describe the past and do not predict results. Data can be delayed, incomplete or wrong. Prediction markets carry a high risk of loss and are restricted in some countries: use them only where it is legal for you. Not affiliated with or endorsed by Polymarket, Chainlink, Pyth, Binance, Bybit, OKX or TradingView. Names are used only to identify data sources. Trademarks belong to their owners.

**Dark theme, with zone 60**

![Polymarket Setup Dashboard 2.0, dark theme: candles, support and resistance zones, Polymarket order book and exchange order book](assets/v2-desktop-dark.png)

**Light theme**

![Polymarket Setup Dashboard 2.0, light theme: Bybit candles, order books, signals](assets/v2-desktop-light.png)

More screenshots (phone, light and dark) are in [Screenshots](#screenshots).

## Contents

- [Demo](#demo)
- [What is new in 2.1](#what-is-new-in-21)
- [What is new in 2.0](#what-is-new-in-20)
- [Blocks](#blocks)
- [Screenshots](#screenshots)
- [Settings](#settings)
- [Open part and closed part](#open-part-and-closed-part)
- [Technology](#technology)
- [Data note](#data-note)
- [Project status and legal notes](#project-status-and-legal-notes)
- [Looking for co-developers](#looking-for-co-developers)
- [Run it locally](#run-it-locally)

## Demo

Open the [demo page](https://episode-lab.github.io/Polymarket-Setup-Dashboard/). It is a **frozen snapshot** recorded on 2026-12-23 at 15:32 UTC. It is not live: the clock, the prices and the order books do not move. The controls work: blocks on and off, drag and resize, candles, zones, order book side and price step, theme. The numbers on the page (for example successful signals and win rate) are values from that moment, not a track record. The snapshot covers 5-minute rounds.

## What is new in 2.1

Version 2.1 fixes the chart and the phone layout.

| New in 2.1 | What it does |
|---|---|
| No line across data pauses | If a source sends nothing for more than 6 s, the chart leaves a gap instead of a diagonal line. |
| Catch-up after sleep | After the tab was hidden or the connection was down for more than 5 s, the page loads the history again. No jump after a phone screen lock. |
| Phone scroll and price scale | A vertical swipe on the chart scrolls the page. The price scale is limited to ±$500 around the TWAP; a double tap returns the automatic scale. |
| Phone top bar | Logo, period buttons, Live and settings fit in one line. |
| 1H and 1D buttons | Shown but disabled for now: these periods need a long price history. |
| Price-to-beat line | Thicker and easier to see on green and red zones. Colour in Settings: Contrast, Amber or Soft. |

Details are in the [changelog](CHANGELOG.md).

## What is new in 2.0

Version 2.0 is a new page. Version 1 had one chart with tiles. Version 2.0 is a set of blocks that you arrange yourself.

| New in 2.0 | What it does |
|---|---|
| Round shelf | Round title and time range in ET, price to beat, current 60-second TWAP with the difference, Up and Down prices, the signal for the next round, round timer. The shelf stays in place while you scroll |
| Candles | The chart shows exchange lines or candles of one exchange. Candle step: 1 second to 1 minute |
| Support and resistance zones 5 / 15 / 60 | Levels from 5-second, 15-second and 1-minute bars of one leading exchange. Each step has its own button: zones with labels, zones only, off. A higher step is drawn stronger |
| Polymarket order book | The book of the current round's Up or Down token: price in cents, shares, total |
| Exchange order book (perpetual futures) | Bybit, Binance, OKX, or all three summed into one book. Price step: $0.1, $1, $5 or $10 |
| Signals block | One line per signal: source, Up or Down, the Polymarket token price at that moment, time and the official round result |
| Per-exchange setup | Every exchange is switched separately: its line on the chart, its signals, its candles, its zones, its order book. Use only the exchange you trust for your analysis |
| Round pills | Past rounds under the chart with their outcome |
| Layout | Every block can be turned on or off, moved and resized. Three layout profiles are kept on the backend. On a phone the blocks stand in one column |
| Themes | System, Light and Dark. The change applies at once, without a page reload |
| Connection status | Round-trip time to Bybit, Binance, OKX and Polymarket behind the Live button |
| Faster load | During start the points go to buffers and the chart is drawn once at the end |

The full list of changes is in the [changelog](CHANGELOG.md).

## Blocks

| Block | What it shows |
|---|---|
| Round shelf | Price to beat, current TWAP 60 s, Up / Down in cents with bid and ask, signal for the next round, time left |
| Round chart | Exchange lines or candles, TWAP line with fill, price-to-beat segment per round, round boundaries, zones 5 / 15 / 60 |
| Prices | TWAP 60 s and the last price of Bybit, Binance and OKX. Per exchange: current signal, successful signals out of all, win rate |
| Flow · perp futures | Volume flow intensity, climax percentile (volume), climax percentile (delta), aggregated power |
| Signals | Log of direction signals with the token price at signal time and the result: right, wrong, or round not finished |
| Polymarket book | Asks and bids of the Up or Down token of the current round, spread, mid price |
| Exchange book · perp | Asks and bids of BTC perpetual futures on one exchange or on all three, with a share bar per exchange |

## Screenshots

Light theme, candles:

![Polymarket Setup Dashboard 2.0, light theme: Bybit candles, order books, signals](assets/v2-desktop-light.png)

Phone, light and dark theme (full page):

| Light | Dark, with zone 60 |
|---|---|
| <img src="assets/v2-mobile-light.png" width="300" alt="Polymarket Setup Dashboard 2.0 on a phone, light theme"> | <img src="assets/v2-mobile-dark.png" width="300" alt="Polymarket Setup Dashboard 2.0 on a phone, dark theme, zone 60"> |

## Settings

Open Settings with the gear button.

| Setting | Choices |
|---|---|
| Blocks | Round chart, Prices, Flow gauges, Polymarket book, Exchange book, Signals: each on or off |
| Chart lines | Bybit, Binance, OKX: each on or off |
| Candles | Exchange (Bybit, Binance or OKX) and step |
| Zones | Leading exchange for zones; step buttons 5 / 15 / 60 on the chart |
| Signal sources | TWAP 60s, Bybit, Binance, OKX: each on or off |
| Chart look | TWAP fill, grid |
| Layout profiles | Save and apply three layouts (needs the backend; not in the frozen demo) |
| Theme | System, Light, Dark |

## Open part and closed part

- **Open in this repository:** the dashboard page ([`index.html`](index.html)), the recorded data for the frozen demo ([`data/v2/`](data/v2/)), the screenshots and the Go TWAP window in [`core/`](core/).
- **Closed:** the backend that collects the exchange and Polymarket streams, and the signal logic. They are in a private repository.

The page in this repository runs as a frozen demo. A small script at the top of `index.html` answers its requests from the recorded files. For live data the page needs a backend with the same endpoints.

## Technology

| Part | Language and tools | Where |
|---|---|---|
| Backend engine: price streams, Polymarket market stream, order books, signals | **Go** (WebSocket and HTTP clients) | Private repository |
| TWAP window | **Go**, standard library only, with tests | [`core/`](core/) |
| Dashboard page | **HTML and JavaScript**, one file | [`index.html`](index.html) |
| Charts | [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0) | CDN |
| Block layout | [Gridstack](https://github.com/gridstack/gridstack.js) (MIT) | CDN |

## Data note

- The exchange lines, candles and order books are BTC-USDT perpetual futures data of Bybit, Binance and OKX.
- The TWAP line is our own 60-second time-weighted average of the Pyth BTC/USD price. Polymarket settles rounds on Chainlink BTC/USD, so the values can differ by a few dollars.
- Price to beat and round results are taken from Polymarket.
- Up and Down prices are the best ask of each token of the current round.
- Win rate on the page is the share of signals whose direction matched the round result. It is not profit: it does not include the price of the token or fees.

## Project status and legal notes

- **Research project.** We study how the BTC price on exchanges and the Polymarket round price move together. The dashboard is our research tool.
- **Nothing is sold.** This repository has no paid plan, no subscription and no payment form. The demo is free and needs no account.
- **No trading.** The dashboard has no order function and never asks for wallet keys or exchange keys.
- **No live public service.** The public page is a frozen snapshot. We do not run a public site with live exchange data.
- **Your own responsibility.** If you connect the page to live data, you must follow the terms of each data source and the law of your country.

## Looking for co-developers

We look for people who want to develop this dashboard with us: Go backend, data quality, front end, design, testing. Write to [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com) or open an issue.

## Run it locally

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

The page loads fonts, the chart library and the layout library from public CDNs, so you need internet access.

## Credits

Charts: [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0). Layout: [Gridstack](https://github.com/gridstack/gridstack.js) (MIT). Both are loaded from unpkg.

*Keywords: Polymarket dashboard, Polymarket BTC Up or Down, Polymarket 5 minute rounds, Polymarket order book, price to beat, BTC order book Bybit Binance OKX, support and resistance zones, candles, TWAP, prediction market analytics.*
