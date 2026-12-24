# Polymarket Setup Dashboard — changelog

**English** · [Русский](CHANGELOG.ru.md) · [Українська](CHANGELOG.uk.md) · [Deutsch](CHANGELOG.de.md) · [Français](CHANGELOG.fr.md) · [Türkçe](CHANGELOG.tr.md) · [Español](CHANGELOG.es.md)

## 2.1.0 — 2026-12-24

Fixes for the chart and the phone layout.

- **No line across data pauses:** if a source sends nothing for more than 6 s (or two chart steps, if that is longer), the chart leaves a gap. Before, it drew a straight diagonal line across the pause.
- **Catch-up after sleep:** when the tab comes back after more than 5 s hidden, or the live connection comes back after more than 5 s down, the page loads the history again and redraws the chart. Before, the chart had a jump after a phone screen lock.
- **Phone: page scroll and price scale.** A vertical swipe on the chart scrolls the page. The price scale is limited to ±$500 around the TWAP; a double tap returns the automatic scale.
- **Phone: top bar on one line:** logo, period buttons, Live and settings fit in one line at 360–412 px.
- **1H and 1D buttons:** shown but disabled. These periods need a long price history and come later.
- **Price-to-beat line easier to see:** 2 px, long dashes, high contrast on green and red zones. Settings → Strike line colour: Contrast (default), Amber, Soft.
- **Known issue:** the OKX feed can pause for up to a few minutes. The chart shows such pauses as gaps.

## 2.0 — what is new against 1.x

v2 is a new layout (blocks on/off, drag and resize, layout profiles stored on the server), analytics only.
It keeps the v1 data sources (pricechart engine) and adds:
- top shelf like polymarket.com: round title and time range, price to beat, current TWAP 60 s with Δ, Up/Down, signal, round timer;
- round chart with exchange lines or candles, zones 5/15/60, price-to-beat line, round pills (past rounds with outcome);
- blocks: Prices, Flow (perp futures), Signals, Polymarket order book, exchange order books;
- connection status in the top bar (you, Bybit, Binance, OKX, Polymarket);
- 5M / 15M switch.

v2 features in detail (new against v1):
- **Support / resistance zones 5 / 15 / 60:** levels from 5 s, 15 s and 1 min bars of one leading exchange (Bybit, Binance or OKX, chosen in Settings). Each step has its own button on the chart: zones + labels → zones only → off. The higher step is drawn stronger.
- **Polymarket order book** (block): the book of the current round's UP or DOWN token (Up / Down buttons).
- **Exchange order book · perp** (block): Bybit, Binance, OKX or All (three books summed, each moved to the common mid); price step $0.1 / $1 / $5 / $10.
- **Signals block:** one line per signal — source, ▲ UP / ▼ DOWN, Polymarket token price at the moment of the signal, time, official result (✓ right, ✗ wrong, … round not finished). Source filter buttons in the block header: TWAP 60s, Bybit, Binance, OKX (also in Settings). The top shelf box "Signal · next round" shows the latest call with its win rate.
- **Chart options:** exchange lines on/off per exchange, candles mode (one exchange, step 1 s – 1 min), TWAP fill, grid.
- **Layout:** each block can be turned on/off, moved by its header and resized by the corner; 3 layout profiles saved on the server (computer and phone); phone: one column in a fixed order.
- **Theme:** System / Light / Dark.

## 2026-12-23

### Dashboard v2 (`index.html`)
- **Time zone:** round range, chart axis and tooltips in ET (America/New_York), like Polymarket ("December 23, 9:40 AM – 9:45 AM ET"). Was browser-local time.
- **Round timer:** whole seconds rounded up, like Polymarket; recomputed from the system clock on every frame (plus a 200 ms fallback for hidden tabs). Was a 1 s interval that lagged up to ~2 s on a busy page and was 1 s short.
- **Top shelf fixed:** the market shelf is sticky under the top bar; values have fixed widths, so blocks no longer jump when a value changes length (0.1¢ → 100.0¢, WAIT → ▼ DOWN).
- **Up/Down:** the live best ask from the engine's WebSocket is the main source (fresh ≤ 3 s, current round only); the polled REST book is only the fallback. Reason: the REST book lagged (31¢ shown while Polymarket showed 6¢).
- **Theme:** Settings → Theme: System / Light / Dark. All colours moved to CSS variables. A change applies in place in ~20 ms (chart and series colours re-read), no page reload; the System option follows the OS switch live. Test override: `?theme=light|dark|auto`.
- **Responsive:** no horizontal overflow at 360–1440 px. 769–1280 px: short source names in the top bar, smaller shelf values; ≤ 900 px: the top bar wraps; ≤ 768 px: chart header hides its title, zone buttons do not wrap.
- **Disclaimer (footer):** full text — analytics only, not financial advice; data can be delayed or wrong; high risk of loss, use only where legal; not affiliated with Polymarket, Chainlink, Pyth, Binance, Bybit, OKX.
- **Price to beat on the chart:** one dashed segment per round, from the round start to the round end (a separate series per round, last 30 rounds). No vertical joins between rounds, no full-width line to the left; the current round's segment ends at the round end and carries the "Price to beat" label.
- **Faster load (~3 s instead of 10–20 s, page no longer "not responding"):** during boot points only go to buffers; the chart is drawn once at the end. The buffer trim no longer shifts a 40 000-item array on every point. Also speeds up profile apply, timeframe switch and Reset layout (they still reload).
- **Signals block: one column.** One signal per line, newest on top, vertical scroll; fields line up. Chips smaller (26 px, 12 px text). Phone: the block is 8 rows tall by default; its height can be changed by the corner (always visible on touch screens) and is kept per phone.
- **Connection times behind the Live button:** the top bar shows only "Live"; a click opens a small list (You, Bybit, Binance, OKX, Polymarket, ms); a click outside closes it. Frees the top bar; on phones the bar is one line again.

### Engine (pricechart)
- **Up/Down from every `price_change`:** best ask from each incremental `price_change` (and `best_bid_ask`) of the current round's tokens; only changes are pushed, plus a 1 s keep-alive. Before, only full `book` snapshots were used, so Up/Down froze between them. Done for 5m (`main.go`) and 15m (`fifteen.go`).
- **Round switch exactly at the boundary:** the next round's tokens are pre-subscribed; a 100 ms ticker promotes them at the boundary. Was up to 10 s late. Ended rounds that Gamma still lists right after the boundary are skipped.
- **No reconnect at round start:** re-subscribing (which reconnects the socket, 1–5 s without data) waits until 60 s into the round unless the current round's tokens changed.
- **Stale watchdog 60 s → 10 s** for the Polymarket market socket (5m and 15m).
- `go vet`, `go test ./cmd/pricechart`: pass. Files formatted with `gofmt`.
