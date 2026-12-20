# core: TWAP window in Go

The open Go part of the [Polymarket Setup Dashboard](../README.md) engine. It computes a time-weighted average price (TWAP) over a sliding window.

The dashboard uses a **30 second** window on the 5 minute chart and a **60 second** window on the 15 minute chart.

```go
w := core.NewWindow(30 * time.Second)
twap := w.Add(time.Now().UnixMilli(), price) // call on every tick
```

- Each price holds until the next tick arrives, so a long quiet period weighs more than a burst of ticks.
- A tick with an older timestamp counts as arriving at the previous time.
- Safe for concurrent use. No dependencies outside the Go standard library.

**Data note:** this is our own average of a Pyth price feed. It is not the Chainlink value that Polymarket uses to settle a round, so the strike can differ by a few dollars.

```bash
cd core
go test ./...
```

The signal logic, the data collection and the Polymarket feed stay in a private repository.

---

# core: окно TWAP на Go

Открытая часть движка [Polymarket Setup Dashboard](../README.ru.md) на Go. Считает среднюю цену, взвешенную по времени (TWAP), в скользящем окне.

Дашборд использует окно **30 секунд** на 5-минутном графике и **60 секунд** на 15-минутном.

- Каждая цена действует до прихода следующего тика, поэтому долгая тишина весит больше, чем всплеск тиков.
- Тик со старой меткой времени считается пришедшим в прошлый момент.
- Безопасно для параллельного использования. Только стандартная библиотека Go.

**Примечание о данных:** это наше собственное среднее цены Pyth. Это не значение Chainlink, по которому Polymarket закрывает раунд, поэтому страйк может отличаться на несколько долларов.

Логика сигналов, сбор данных и поток Polymarket остаются в закрытом репозитории.
