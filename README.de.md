# Polymarket Setup Dashboard 2.1: BTC-Up-or-Down-Runden mit Orderbüchern, Kerzen und Unterstützungs- und Widerstandszonen

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Version](https://img.shields.io/badge/version-2.1-orange)
![Status](https://img.shields.io/badge/status-research%20project-informational)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)
![Price](https://img.shields.io/badge/price-nothing%20is%20sold-success)

[English](README.md) · [Русский](README.ru.md) · [Українська](README.uk.md) · **Deutsch** · [Français](README.fr.md) · [Türkçe](README.tr.md) · [Español](README.es.md)

[Änderungsprotokoll](CHANGELOG.de.md) · [Demo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)

**Polymarket Setup Dashboard** ist ein Analysebildschirm für die 5-Minuten-Runden „Up or Down“ von Polymarket Bitcoin. Eine Seite zeigt die Runde (price to beat – der Vergleichspreis, Restzeit, Preise für Up und Down), den BTC-Preis auf Bybit, Binance und OKX als Linien oder Kerzen, Unterstützungs- und Widerstandszonen, das Polymarket-Orderbuch, die Orderbücher der Perpetual Futures von drei Börsen, Fluss-Anzeigen und ein Protokoll der Richtungssignale mit ihren Ergebnissen.

**Es zeigt nur Daten. Es platziert keine Orders, besitzt keine Schlüssel zu irgendeinem Konto und handelt nicht.**

> **Haftungsausschluss.** Dies ist ein **Forschungsprojekt**. **Hier wird nichts verkauft:** keine Abonnements, keine kostenpflichtigen Funktionen, keine Zahlungen, keine Handelssignale als Dienstleistung. Das Dashboard dient ausschließlich der Analyse und ist keine Finanzberatung, kein Angebot und keine Empfehlung zum Kaufen, Verkaufen oder Handeln. Signale und Win Rates beschreiben die Vergangenheit und sagen keine Ergebnisse voraus. Daten können verzögert, unvollständig oder falsch sein. Prognosemärkte bergen ein hohes Verlustrisiko und sind in einigen Ländern eingeschränkt: Nutzen Sie sie nur dort, wo es für Sie legal ist. Keine Verbindung zu Polymarket, Chainlink, Pyth, Binance, Bybit, OKX oder TradingView und keine Billigung durch diese. Die Namen dienen nur dazu, Datenquellen zu benennen. Marken gehören ihren jeweiligen Inhabern.

**Dunkles Design, mit Zone 60**

![Polymarket Setup Dashboard 2.1, dunkles Design: Kerzen, Unterstützungs- und Widerstandszonen, Polymarket-Orderbuch und Börsen-Orderbuch](assets/v2-desktop-dark.png)

**Helles Design**

![Polymarket Setup Dashboard 2.1, helles Design: Bybit-Kerzen, Orderbücher, Signale](assets/v2-desktop-light.png)

Weitere Screenshots (Handy, hell und dunkel) finden Sie unter [Screenshots](#screenshots).

## Inhalt

- [Demo](#demo)
- [Was ist neu in 2.1](#was-ist-neu-in-21)
- [Was ist neu in 2.0](#was-ist-neu-in-20)
- [Blöcke](#blöcke)
- [Screenshots](#screenshots)
- [Einstellungen](#einstellungen)
- [Offener und geschlossener Teil](#offener-und-geschlossener-teil)
- [Technologie](#technologie)
- [Hinweis zu den Daten](#hinweis-zu-den-daten)
- [Projektstatus und rechtliche Hinweise](#projektstatus-und-rechtliche-hinweise)
- [Mitentwickler gesucht](#mitentwickler-gesucht)
- [Lokal ausführen](#lokal-ausführen)

## Demo

Öffnen Sie die [Demo-Seite](https://episode-lab.github.io/Polymarket-Setup-Dashboard/). Sie ist ein **eingefrorener Schnappschuss**, aufgezeichnet am 2026-12-23 um 15:32 UTC. Sie ist nicht live: Uhr, Preise und Orderbücher bewegen sich nicht. Die Bedienelemente funktionieren: Blöcke ein- und ausschalten, Ziehen und Größe ändern, Kerzen, Zonen, Seite des Orderbuchs und Preisschritt, Design. Die Zahlen auf der Seite (zum Beispiel erfolgreiche Signale und Win Rate) sind Werte aus diesem Moment, keine Erfolgsbilanz. Der Schnappschuss umfasst 5-Minuten-Runden.

## Was ist neu in 2.1

Version 2.1 behebt Fehler im Diagramm und im Handy-Layout.

| Neu in 2.1 | Was es tut |
|---|---|
| Keine Linie über Datenpausen | Sendet eine Quelle länger als 6 s nichts, lässt das Diagramm eine Lücke statt einer schrägen Linie. |
| Aufholen nach dem Ruhezustand | War der Tab verborgen oder die Verbindung länger als 5 s unterbrochen, lädt die Seite den Verlauf neu. Kein Sprung nach der Bildschirmsperre des Handys. |
| Handy: Scrollen und Preisskala | Ein vertikales Wischen auf dem Diagramm scrollt die Seite. Die Preisskala ist auf ±$500 um den TWAP begrenzt; ein Doppeltippen stellt die automatische Skala wieder her. |
| Handy: obere Leiste | Logo, Periodenschaltflächen, Live und Einstellungen passen in eine Zeile. |
| Schaltflächen 1H und 1D | Sichtbar, aber vorerst deaktiviert: Diese Perioden brauchen einen langen Preisverlauf. |
| Price-to-beat-Linie | Dicker und auf grünen und roten Zonen besser zu sehen. Farbe in den Einstellungen: Contrast, Amber oder Soft. |

Details finden Sie im [Änderungsprotokoll](CHANGELOG.de.md).

## Was ist neu in 2.0

Version 2.0 ist eine neue Seite. Version 1 hatte ein Diagramm mit Kacheln. Version 2.0 ist eine Reihe von Blöcken, die Sie selbst anordnen.

| Neu in 2.0 | Was es tut |
|---|---|
| Round shelf (Runden-Leiste) | Rundentitel und Zeitraum in ET, price to beat, aktueller 60-Sekunden-TWAP mit der Differenz, Preise für Up und Down, das Signal für die nächste Runde, Rundentimer. Die Leiste bleibt beim Scrollen an ihrem Platz |
| Candles (Kerzen) | Das Diagramm zeigt Börsenlinien oder Kerzen einer Börse. Kerzenschritt: 1 Sekunde bis 1 Minute |
| Unterstützungs- und Widerstandszonen 5 / 15 / 60 | Niveaus aus 5-Sekunden-, 15-Sekunden- und 1-Minuten-Balken einer führenden Börse. Jeder Schritt hat eine eigene Schaltfläche: Zonen mit Beschriftung, nur Zonen, aus. Ein höherer Schritt wird kräftiger gezeichnet |
| Polymarket-Orderbuch | Das Buch des Up- oder Down-Tokens der aktuellen Runde: Preis in Cent, Anteile, Summe |
| Börsen-Orderbuch (Perpetual Futures) | Bybit, Binance, OKX oder alle drei, zu einem Buch summiert. Preisschritt: $0.1, $1, $5 oder $10 |
| Signals block (Signalblock) | Eine Zeile pro Signal: Quelle, Up oder Down, der Polymarket-Tokenpreis in diesem Moment, Zeit und das offizielle Rundenergebnis |
| Einrichtung pro Börse | Jede Börse wird einzeln geschaltet: ihre Linie im Diagramm, ihre Signale, ihre Kerzen, ihre Zonen, ihr Orderbuch. Nutzen Sie für Ihre Analyse nur die Börse, der Sie vertrauen |
| Round pills (Runden-Chips) | Vergangene Runden unter dem Diagramm mit ihrem Ausgang |
| Layout (Anordnung) | Jeder Block kann ein- oder ausgeschaltet, verschoben und in der Größe geändert werden. Drei Layout-Profile werden im Backend gespeichert. Auf dem Handy stehen die Blöcke in einer Spalte |
| Themes (Designs) | System, Light und Dark. Die Änderung wirkt sofort, ohne die Seite neu zu laden |
| Verbindungsstatus | Laufzeit zu Bybit, Binance, OKX und Polymarket hinter der Schaltfläche Live |
| Schnelleres Laden | Beim Start gehen die Punkte in Puffer, und das Diagramm wird am Ende einmal gezeichnet |

Die vollständige Liste der Änderungen finden Sie im [Änderungsprotokoll](CHANGELOG.de.md).

## Blöcke

| Block | Was er zeigt |
|---|---|
| Round shelf (Runden-Leiste) | Price to beat, aktueller TWAP 60 s, Up / Down in Cent mit Bid und Ask, Signal für die nächste Runde, Restzeit |
| Round chart (Rundendiagramm) | Börsenlinien oder Kerzen, TWAP-Linie mit Füllung, Price-to-beat-Segment je Runde, Rundengrenzen, Zonen 5 / 15 / 60 |
| Prices (Preise) | TWAP 60 s und der letzte Preis von Bybit, Binance und OKX. Pro Börse: aktuelles Signal, erfolgreiche Signale von allen, Win Rate |
| Flow · perp futures (Fluss · Perpetual Futures) | Intensität des Volumenflusses, Climax-Perzentil (Volumen), Climax-Perzentil (Delta), aggregierte Stärke |
| Signals (Signale) | Protokoll der Richtungssignale mit dem Tokenpreis zum Signalzeitpunkt und dem Ergebnis: richtig, falsch oder Runde nicht beendet |
| Polymarket book (Polymarket-Buch) | Asks und Bids des Up- oder Down-Tokens der aktuellen Runde, Spread, Mittelpreis |
| Exchange book · perp (Börsenbuch · Perpetual) | Asks und Bids der BTC-Perpetual-Futures an einer Börse oder an allen drei, mit einem Anteilsbalken je Börse |

## Screenshots

Helles Design, Kerzen:

![Polymarket Setup Dashboard 2.1, helles Design: Bybit-Kerzen, Orderbücher, Signale](assets/v2-desktop-light.png)

Handy, helles und dunkles Design (ganze Seite):

| Hell | Dunkel, mit Zone 60 |
|---|---|
| <img src="assets/v2-mobile-light.png" width="300" alt="Polymarket Setup Dashboard 2.1 auf einem Handy, helles Design"> | <img src="assets/v2-mobile-dark.png" width="300" alt="Polymarket Setup Dashboard 2.1 auf einem Handy, dunkles Design, Zone 60"> |

## Einstellungen

Öffnen Sie Settings (Einstellungen) mit der Zahnrad-Schaltfläche.

| Einstellung | Auswahl |
|---|---|
| Blocks (Blöcke) | Round chart, Prices, Flow gauges, Polymarket book, Exchange book, Signals: jeweils ein oder aus |
| Chart lines (Diagrammlinien) | Bybit, Binance, OKX: jeweils ein oder aus |
| Candles (Kerzen) | Börse (Bybit, Binance oder OKX) und Schritt |
| Zones (Zonen) | Führende Börse für Zonen; Schrittschaltflächen 5 / 15 / 60 im Diagramm |
| Signal sources (Signalquellen) | TWAP 60s, Bybit, Binance, OKX: jeweils ein oder aus |
| Chart look (Diagrammdarstellung) | TWAP fill, grid |
| Layout profiles (Layout-Profile) | Drei Layouts speichern und anwenden (benötigt das Backend; nicht in der eingefrorenen Demo) |
| Theme (Design) | System, Light, Dark |

## Offener und geschlossener Teil

- **Offen in diesem Repository:** die Dashboard-Seite ([`index.html`](index.html)), die aufgezeichneten Daten für die eingefrorene Demo ([`data/v2/`](data/v2/)), die Screenshots und das Go-TWAP-Fenster in [`core/`](core/).
- **Geschlossen:** das Backend, das die Streams der Börsen und von Polymarket sammelt, sowie die Signallogik. Sie liegen in einem privaten Repository.

Die Seite in diesem Repository läuft als eingefrorene Demo. Ein kleines Skript am Anfang von `index.html` beantwortet ihre Anfragen aus den aufgezeichneten Dateien. Für Live-Daten braucht die Seite ein Backend mit denselben Endpunkten.

## Technologie

| Teil | Sprache und Werkzeuge | Wo |
|---|---|---|
| Backend-Engine: Preis-Streams, Polymarket-Markt-Stream, Orderbücher, Signale | **Go** (WebSocket- und HTTP-Clients) | Privates Repository |
| TWAP-Fenster | **Go**, nur Standardbibliothek, mit Tests | [`core/`](core/) |
| Dashboard-Seite | **HTML und JavaScript**, eine Datei | [`index.html`](index.html) |
| Diagramme | [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0) | CDN |
| Block-Layout | [Gridstack](https://github.com/gridstack/gridstack.js) (MIT) | CDN |

## Hinweis zu den Daten

- Die Börsenlinien, Kerzen und Orderbücher sind Daten der BTC-USDT-Perpetual-Futures von Bybit, Binance und OKX.
- Die TWAP-Linie ist unser eigener zeitgewichteter 60-Sekunden-Durchschnitt des Pyth-Preises BTC/USD. Polymarket rechnet Runden über Chainlink BTC/USD ab, daher können sich die Werte um einige Dollar unterscheiden.
- Price to beat und Rundenergebnisse stammen von Polymarket.
- Die Preise für Up und Down sind der beste Ask jedes Tokens der aktuellen Runde.
- Die Win Rate auf der Seite ist der Anteil der Signale, deren Richtung mit dem Rundenergebnis übereinstimmte. Sie ist kein Gewinn: Sie enthält weder den Preis des Tokens noch Gebühren.

## Projektstatus und rechtliche Hinweise

- **Forschungsprojekt.** Wir untersuchen, wie sich der BTC-Preis an den Börsen und der Rundenpreis von Polymarket gemeinsam bewegen. Das Dashboard ist unser Forschungswerkzeug.
- **Nichts wird verkauft.** Dieses Repository hat keinen kostenpflichtigen Plan, kein Abonnement und kein Zahlungsformular. Die Demo ist kostenlos und braucht kein Konto.
- **Kein Handel.** Das Dashboard hat keine Order-Funktion und fragt nie nach Wallet-Schlüsseln oder Börsenschlüsseln.
- **Kein öffentlicher Live-Dienst.** Die öffentliche Seite ist ein eingefrorener Schnappschuss. Wir betreiben keine öffentliche Website mit Live-Börsendaten.
- **Ihre eigene Verantwortung.** Wenn Sie die Seite mit Live-Daten verbinden, müssen Sie die Bedingungen jeder Datenquelle und das Recht Ihres Landes beachten.

## Mitentwickler gesucht

Wir suchen Menschen, die dieses Dashboard gemeinsam mit uns weiterentwickeln möchten: Go-Backend, Datenqualität, Frontend, Design, Tests. Schreiben Sie an [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com) oder öffnen Sie ein Issue.

## Lokal ausführen

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

Die Seite lädt Schriften, die Diagramm-Bibliothek und die Layout-Bibliothek von öffentlichen CDNs, daher brauchen Sie Internetzugang.

## Danksagung

Diagramme: [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0). Layout: [Gridstack](https://github.com/gridstack/gridstack.js) (MIT). Beide werden von unpkg geladen.

*Schlüsselwörter: Polymarket-Dashboard, Polymarket BTC Up or Down, Polymarket-5-Minuten-Runden, Polymarket-Orderbuch, price to beat, BTC-Orderbuch Bybit Binance OKX, Unterstützungs- und Widerstandszonen, Kerzen, TWAP, Analysen für Prognosemärkte.*

> **Zur Übersetzung.** Diese Seite wurde von einem KI-Modell übersetzt und kann Fehler enthalten. Wenn Sie einen Fehler finden, schreiben Sie an epiai.lab@gmail.com oder [eröffnen Sie ein Issue auf GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) und geben Sie die Stelle an.
