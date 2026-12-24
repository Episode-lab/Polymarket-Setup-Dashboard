# Polymarket Setup Dashboard — registro de cambios

[English](CHANGELOG.md) · [Русский](CHANGELOG.ru.md) · [Українська](CHANGELOG.uk.md) · [Deutsch](CHANGELOG.de.md) · [Français](CHANGELOG.fr.md) · [Türkçe](CHANGELOG.tr.md) · **Español**

## 2.1.0 — 2026-12-24

Correcciones del gráfico y del diseño en el teléfono.

- **Sin línea sobre las pausas de datos:** si una fuente no envía nada durante más de 6 s (o dos pasos del gráfico, si es más), el gráfico deja un hueco. Antes dibujaba una línea diagonal recta sobre la pausa.
- **Recuperación tras la suspensión:** cuando la pestaña vuelve tras estar oculta más de 5 s, o la conexión en vivo vuelve tras estar caída más de 5 s, la página carga de nuevo el historial y redibuja el gráfico. Antes el gráfico daba un salto tras bloquear la pantalla del teléfono.
- **Teléfono: desplazamiento de la página y escala de precio.** Un gesto vertical sobre el gráfico desplaza la página. La escala de precio se limita a ±$500 alrededor del TWAP; un doble toque restablece la escala automática.
- **Teléfono: barra superior en una línea:** el logotipo, los botones de periodo, Live y los ajustes caben en una sola línea a 360–412 px.
- **Botones 1H y 1D:** se muestran, pero están desactivados. Estos periodos necesitan un historial de precios largo y llegarán más adelante.
- **Línea de Price to beat más visible:** 2 px, guiones largos, alto contraste sobre las zonas verdes y rojas. Settings → Strike line colour: Contrast (por defecto), Amber, Soft.
- **Problema conocido:** el feed de OKX puede hacer una pausa de hasta unos minutos. El gráfico muestra esas pausas como huecos.

## 2.0 — novedades respecto a 1.x

v2 es un diseño nuevo (bloques activables y desactivables, arrastrar y cambiar el tamaño, perfiles de diseño guardados en el servidor), solo analítica.
Mantiene las fuentes de datos de v1 (motor pricechart) y añade:
- barra superior como en polymarket.com: título de la ronda y rango de tiempo, price to beat, TWAP 60 s actual con Δ, Up/Down, señal, temporizador de la ronda;
- gráfico de la ronda con líneas de exchange o velas, zonas 5/15/60, línea de price to beat, etiquetas de ronda (rondas pasadas con su resultado);
- bloques: Prices, Flow (futuros perpetuos), Signals, libro de órdenes de Polymarket, libros de órdenes de los exchanges;
- estado de la conexión en la barra superior (usted, Bybit, Binance, OKX, Polymarket);
- interruptor 5M / 15M.

Funciones de v2 en detalle (nuevas respecto a v1):
- **Zonas de soporte y resistencia 5 / 15 / 60:** niveles de barras de 5 s, 15 s y 1 min de un exchange líder (Bybit, Binance u OKX, se elige en Settings). Cada paso tiene su propio botón en el gráfico: zonas + etiquetas → solo zonas → desactivado. El paso mayor se dibuja con más fuerza.
- **Libro de órdenes de Polymarket** (bloque): el libro del token UP o DOWN de la ronda actual (botones Up / Down).
- **Libro de órdenes del exchange · perp** (bloque): Bybit, Binance, OKX o All (tres libros sumados, cada uno movido al punto medio común); paso de precio $0.1 / $1 / $5 / $10.
- **Bloque Signals:** una línea por señal — fuente, ▲ UP / ▼ DOWN, precio del token de Polymarket en el momento de la señal, hora, resultado oficial (✓ acierto, ✗ fallo, … ronda sin terminar). Botones de filtro por fuente en el encabezado del bloque: TWAP 60s, Bybit, Binance, OKX (también en Settings). El cuadro "Signal · next round" de la barra superior muestra la última señal con su win rate.
- **Opciones del gráfico:** líneas de exchange activables por exchange, modo de velas (un exchange, paso de 1 s a 1 min), relleno de TWAP, cuadrícula.
- **Diseño:** cada bloque se puede activar o desactivar, mover por su encabezado y cambiar de tamaño por la esquina; 3 perfiles de diseño guardados en el servidor (ordenador y teléfono); teléfono: una columna en orden fijo.
- **Tema:** System / Light / Dark.

## 2026-12-23

### Dashboard v2 (`index.html`)
- **Zona horaria:** el rango de la ronda, el eje del gráfico y los tooltips usan ET (America/New_York), como Polymarket ("December 23, 9:40 AM – 9:45 AM ET"). Antes usaban la hora local del navegador.
- **Temporizador de la ronda:** segundos enteros redondeados hacia arriba, como Polymarket; se recalcula con el reloj del sistema en cada fotograma (más un respaldo de 200 ms para pestañas ocultas). Antes era un intervalo de 1 s que se retrasaba hasta ~2 s en una página cargada y iba 1 s corto.
- **Barra superior fija:** la barra del mercado queda fija bajo la barra superior; los valores tienen anchos fijos, así que los bloques ya no saltan cuando un valor cambia de longitud (0.1¢ → 100.0¢, WAIT → ▼ DOWN).
- **Up/Down:** la mejor oferta de venta (ask) en vivo del WebSocket del motor es la fuente principal (reciente ≤ 3 s, solo la ronda actual); el libro REST consultado periódicamente es solo el respaldo. Motivo: el libro REST iba con retraso (mostraba 31¢ mientras Polymarket mostraba 6¢).
- **Tema:** Settings → Theme: System / Light / Dark. Todos los colores pasaron a variables CSS. El cambio se aplica en el sitio en ~20 ms (los colores del gráfico y de las series se leen de nuevo), sin recargar la página; la opción System sigue en vivo el cambio del sistema operativo. Parámetro de prueba: `?theme=light|dark|auto`.
- **Diseño adaptable:** sin desbordamiento horizontal a 360–1440 px. 769–1280 px: nombres cortos de las fuentes en la barra superior, valores más pequeños en la barra del mercado; ≤ 900 px: la barra superior pasa a varias líneas; ≤ 768 px: el encabezado del gráfico oculta su título y los botones de zonas no se parten en varias líneas.
- **Aviso legal (pie de página):** texto completo — solo analítica, no es asesoramiento financiero; los datos pueden llegar con retraso o ser erróneos; alto riesgo de pérdida, úselo solo donde sea legal; sin relación con Polymarket, Chainlink, Pyth, Binance, Bybit, OKX.
- **Price to beat en el gráfico:** un segmento discontinuo por ronda, desde el inicio hasta el final de la ronda (una serie aparte por ronda, últimas 30 rondas). Sin uniones verticales entre rondas y sin línea de ancho completo hacia la izquierda; el segmento de la ronda actual termina al final de la ronda y lleva la etiqueta "Price to beat".
- **Carga más rápida (~3 s en lugar de 10–20 s, la página ya no "no responde"):** durante el inicio los puntos solo van a búferes; el gráfico se dibuja una sola vez al final. El recorte del búfer ya no desplaza un array de 40 000 elementos en cada punto. También acelera la aplicación de perfiles, el cambio de periodo y Reset layout (siguen recargando).
- **Bloque Signals: una columna.** Una señal por línea, la más reciente arriba, desplazamiento vertical; los campos quedan alineados. Chips más pequeños (26 px, texto de 12 px). Teléfono: el bloque tiene 8 filas de alto por defecto; su altura se puede cambiar por la esquina (siempre visible en pantallas táctiles) y se guarda por teléfono.
- **Tiempos de conexión detrás del botón Live:** la barra superior muestra solo "Live"; un clic abre una lista pequeña (You, Bybit, Binance, OKX, Polymarket, ms); un clic fuera la cierra. Libera espacio en la barra superior; en los teléfonos la barra vuelve a ocupar una línea.

### Motor (pricechart)
- **Up/Down a partir de cada `price_change`:** mejor oferta de venta (ask) de cada `price_change` incremental (y de `best_bid_ask`) de los tokens de la ronda actual; solo se envían los cambios, más un keep-alive de 1 s. Antes solo se usaban las instantáneas completas de `book`, así que Up/Down se congelaba entre ellas. Hecho para 5m (`main.go`) y 15m (`fifteen.go`).
- **Cambio de ronda justo en el límite:** los tokens de la ronda siguiente se suscriben con antelación; un temporizador de 100 ms los activa en el límite. Antes llegaba a 10 s tarde. Se omiten las rondas terminadas que Gamma aún lista justo después del límite.
- **Sin reconexión al inicio de la ronda:** la nueva suscripción (que reconecta el socket, 1–5 s sin datos) espera hasta 60 s después del inicio de la ronda, salvo que cambien los tokens de la ronda actual.
- **Vigilante de datos obsoletos de 60 s → 10 s** para el socket de mercado de Polymarket (5m y 15m).
- `go vet`, `go test ./cmd/pricechart`: pasan. Archivos formateados con `gofmt`.

> **Sobre la traducción.** Esta página fue traducida por un modelo de IA y puede contener errores. Si encuentra un error, escriba a epiai.lab@gmail.com o [abra una incidencia en GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) e indique dónde está.
