# Polymarket Setup Dashboard — Änderungsprotokoll

[English](CHANGELOG.md) · [Русский](CHANGELOG.ru.md) · [Українська](CHANGELOG.uk.md) · **Deutsch** · [Français](CHANGELOG.fr.md) · [Türkçe](CHANGELOG.tr.md) · [Español](CHANGELOG.es.md)

## 2.1.0 — 2026-12-24

Korrekturen für das Diagramm und das Handy-Layout.

- **Keine Linie über Datenpausen:** Sendet eine Quelle länger als 6 s nichts (oder zwei Diagrammschritte, falls das länger ist), lässt das Diagramm eine Lücke. Früher zeichnete es eine gerade, schräge Linie über die Pause.
- **Aufholen nach dem Ruhezustand:** Kommt der Tab nach mehr als 5 s im Hintergrund zurück, oder kommt die Live-Verbindung nach mehr als 5 s Ausfall zurück, lädt die Seite den Verlauf neu und zeichnet das Diagramm neu. Früher sprang das Diagramm nach einer Bildschirmsperre des Handys.
- **Handy: Seitenscrollen und Preisskala.** Ein vertikales Wischen auf dem Diagramm scrollt die Seite. Die Preisskala ist auf ±$500 um den TWAP begrenzt; ein Doppeltippen stellt die automatische Skala wieder her.
- **Handy: obere Leiste in einer Zeile:** Logo, Periodenschaltflächen, Live und Einstellungen passen bei 360–412 px in eine Zeile.
- **Schaltflächen 1H und 1D:** sichtbar, aber deaktiviert. Diese Perioden brauchen einen langen Preisverlauf und kommen später.
- **Price-to-beat-Linie besser sichtbar:** 2 px, lange Striche, hoher Kontrast auf grünen und roten Zonen. Settings → Strike line colour: Contrast (Standard), Amber, Soft.
- **Bekanntes Problem:** Der OKX-Feed kann bis zu einigen Minuten pausieren. Das Diagramm zeigt solche Pausen als Lücken.

## 2.0 — was neu ist gegenüber 1.x

v2 ist ein neues Layout (Blöcke ein/aus, Ziehen und Größe ändern, Layout-Profile auf dem Server gespeichert), nur Analyse.
Es behält die Datenquellen von v1 (pricechart-Engine) und ergänzt:
- obere Leiste wie auf polymarket.com: Rundentitel und Zeitraum, price to beat, aktueller TWAP 60 s mit Δ, Up/Down, Signal, Rundentimer;
- Rundendiagramm mit Börsenlinien oder Kerzen, Zonen 5/15/60, Price-to-beat-Linie, Runden-Chips (vergangene Runden mit Ausgang);
- Blöcke: Prices, Flow (Perp-Futures), Signals, Polymarket-Orderbuch, Börsen-Orderbücher;
- Verbindungsstatus in der oberen Leiste (Sie, Bybit, Binance, OKX, Polymarket);
- Umschalter 5M / 15M.

Funktionen von v2 im Detail (neu gegenüber v1):
- **Unterstützungs- und Widerstandszonen 5 / 15 / 60:** Niveaus aus 5-s-, 15-s- und 1-min-Balken einer führenden Börse (Bybit, Binance oder OKX, in den Einstellungen gewählt). Jeder Schritt hat eine eigene Schaltfläche im Diagramm: Zonen + Beschriftungen → nur Zonen → aus. Der höhere Schritt wird kräftiger gezeichnet.
- **Polymarket-Orderbuch** (Block): das Buch des UP- oder DOWN-Tokens der aktuellen Runde (Schaltflächen Up / Down).
- **Börsen-Orderbuch · perp** (Block): Bybit, Binance, OKX oder All (drei Bücher summiert, jedes auf die gemeinsame Mitte verschoben); Preisschritt $0.1 / $1 / $5 / $10.
- **Signals-Block:** eine Zeile pro Signal — Quelle, ▲ UP / ▼ DOWN, Polymarket-Tokenpreis im Moment des Signals, Zeit, offizielles Ergebnis (✓ richtig, ✗ falsch, … Runde nicht beendet). Filterschaltflächen für die Quelle in der Kopfzeile des Blocks: TWAP 60s, Bybit, Binance, OKX (auch in den Einstellungen). Das Feld „Signal · next round“ in der oberen Leiste zeigt den letzten Aufruf mit seiner Win Rate.
- **Diagrammoptionen:** Börsenlinien je Börse ein/aus, Kerzenmodus (eine Börse, Schritt 1 s – 1 min), TWAP-Füllung, Raster.
- **Layout:** Jeder Block kann ein-/ausgeschaltet, an seiner Kopfzeile verschoben und an der Ecke in der Größe geändert werden; 3 Layout-Profile auf dem Server gespeichert (Computer und Handy); Handy: eine Spalte in fester Reihenfolge.
- **Design:** System / Light / Dark.

## 2026-12-23

### Dashboard v2 (`index.html`)
- **Zeitzone:** Rundenzeitraum, Diagrammachse und Tooltips in ET (America/New_York), wie bei Polymarket („December 23, 9:40 AM – 9:45 AM ET“). Früher Ortszeit des Browsers.
- **Rundentimer:** ganze Sekunden, aufgerundet, wie bei Polymarket; bei jedem Frame aus der Systemuhr neu berechnet (dazu ein 200-ms-Fallback für verborgene Tabs). Früher ein 1-s-Intervall, das auf einer ausgelasteten Seite bis zu ~2 s nachging und 1 s zu kurz war.
- **Obere Leiste fixiert:** Die Marktleiste haftet unter der oberen Leiste; die Werte haben feste Breiten, daher springen die Blöcke nicht mehr, wenn sich die Länge eines Werts ändert (0.1¢ → 100.0¢, WAIT → ▼ DOWN).
- **Up/Down:** Der aktuelle Best Ask aus dem WebSocket der Engine ist die Hauptquelle (frisch ≤ 3 s, nur aktuelle Runde); das abgefragte REST-Buch ist nur der Fallback. Grund: Das REST-Buch hinkte nach (31¢ angezeigt, während Polymarket 6¢ zeigte).
- **Design:** Settings → Theme: System / Light / Dark. Alle Farben wurden in CSS-Variablen verschoben. Eine Änderung wirkt an Ort und Stelle in ~20 ms (Farben von Diagramm und Serien werden neu gelesen), ohne Neuladen der Seite; die Option System folgt dem Umschalter des Betriebssystems live. Test-Override: `?theme=light|dark|auto`.
- **Responsiv:** kein horizontaler Überlauf bei 360–1440 px. 769–1280 px: kurze Quellennamen in der oberen Leiste, kleinere Werte in der Marktleiste; ≤ 900 px: die obere Leiste bricht um; ≤ 768 px: die Diagrammkopfzeile blendet ihren Titel aus, die Zonenschaltflächen brechen nicht um.
- **Disclaimer (Fußzeile):** voller Text — nur Analyse, keine Finanzberatung; Daten können verzögert oder falsch sein; hohes Verlustrisiko, nur dort nutzen, wo es legal ist; nicht verbunden mit Polymarket, Chainlink, Pyth, Binance, Bybit, OKX.
- **Price to beat im Diagramm:** ein gestrichelter Abschnitt pro Runde, vom Rundenanfang bis zum Rundenende (eine eigene Serie pro Runde, letzte 30 Runden). Keine senkrechten Verbindungen zwischen Runden, keine Linie über die ganze Breite nach links; der Abschnitt der aktuellen Runde endet am Rundenende und trägt die Beschriftung „Price to beat“.
- **Schnelleres Laden (~3 s statt 10–20 s, die Seite meldet sich nicht mehr als „reagiert nicht“):** Beim Start gehen die Punkte nur in Puffer; das Diagramm wird am Ende einmal gezeichnet. Das Kürzen des Puffers verschiebt nicht mehr bei jedem Punkt ein Array mit 40 000 Elementen. Beschleunigt auch das Anwenden eines Profils, den Wechsel des Zeitrahmens und Reset layout (sie laden weiterhin neu).
- **Signals-Block: eine Spalte.** Ein Signal pro Zeile, das neueste oben, vertikales Scrollen; die Felder fluchten. Chips kleiner (26 px, Text 12 px). Handy: Der Block ist standardmäßig 8 Zeilen hoch; seine Höhe lässt sich an der Ecke ändern (auf Touchscreens immer sichtbar) und wird pro Handy gespeichert.
- **Verbindungszeiten hinter der Schaltfläche Live:** Die obere Leiste zeigt nur „Live“; ein Klick öffnet eine kleine Liste (You, Bybit, Binance, OKX, Polymarket, ms); ein Klick außerhalb schließt sie. Das schafft Platz in der oberen Leiste; auf dem Handy ist die Leiste wieder einzeilig.

### Engine (pricechart)
- **Up/Down aus jedem `price_change`:** Best Ask aus jedem inkrementellen `price_change` (und `best_bid_ask`) der Tokens der aktuellen Runde; nur Änderungen werden gesendet, dazu ein Keep-alive pro Sekunde. Früher dienten nur vollständige `book`-Schnappschüsse, daher fror Up/Down dazwischen ein. Umgesetzt für 5m (`main.go`) und 15m (`fifteen.go`).
- **Rundenwechsel genau an der Grenze:** Die Tokens der nächsten Runde werden vorab abonniert; ein 100-ms-Ticker setzt sie an der Grenze ein. Früher bis zu 10 s zu spät. Beendete Runden, die Gamma direkt nach der Grenze noch auflistet, werden übersprungen.
- **Kein Reconnect zu Rundenbeginn:** Das erneute Abonnieren (das den Socket neu verbindet, 1–5 s ohne Daten) wartet bis 60 s nach Rundenbeginn, außer die Tokens der aktuellen Runde haben sich geändert.
- **Stale-Watchdog 60 s → 10 s** für den Polymarket-Market-Socket (5m und 15m).
- `go vet`, `go test ./cmd/pricechart`: bestanden. Dateien mit `gofmt` formatiert.

> **Zur Übersetzung.** Diese Seite wurde von einem KI-Modell übersetzt und kann Fehler enthalten. Wenn Sie einen Fehler finden, schreiben Sie an epiai.lab@gmail.com oder [eröffnen Sie ein Issue auf GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) und geben Sie die Stelle an.
