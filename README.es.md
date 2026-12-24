# Polymarket Setup Dashboard 2.1: rondas BTC Up or Down con libros de órdenes, velas y zonas de soporte y resistencia

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Version](https://img.shields.io/badge/version-2.1-orange)
![Status](https://img.shields.io/badge/status-research%20project-informational)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)
![Price](https://img.shields.io/badge/price-nothing%20is%20sold-success)

[English](README.md) · [Русский](README.ru.md) · [Українська](README.uk.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Türkçe](README.tr.md) · **Español**

[Registro de cambios](CHANGELOG.es.md) · [Demo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)

**Polymarket Setup Dashboard** es una pantalla de análisis para las rondas de 5 minutos «Up or Down» de Polymarket Bitcoin. Una sola página muestra la ronda (price to beat —el precio de referencia—, tiempo restante, precios de Up y Down), el precio de BTC en Bybit, Binance y OKX como líneas o velas, zonas de soporte y resistencia, el libro de órdenes de Polymarket, los libros de órdenes de futuros perpetuos de tres exchanges, indicadores de flujo y un registro de señales de dirección con sus resultados.

**Solo muestra datos. No coloca órdenes, no guarda claves de ninguna cuenta y no opera.**

> **Aviso legal.** Este es un **proyecto de investigación**. **Aquí no se vende nada:** ni suscripciones, ni funciones de pago, ni pagos, ni señales de trading como servicio. El panel es solo de análisis y no es asesoramiento financiero, ni una oferta, ni una recomendación de comprar, vender u operar. Las señales y los win rates describen el pasado y no predicen resultados. Los datos pueden estar retrasados, incompletos o ser erróneos. Los mercados de predicción conllevan un alto riesgo de pérdida y están restringidos en algunos países: úselos solo donde sea legal para usted. Sin afiliación ni respaldo de Polymarket, Chainlink, Pyth, Binance, Bybit, OKX o TradingView. Los nombres se usan solo para identificar las fuentes de datos. Las marcas pertenecen a sus propietarios.

**Tema oscuro, con la zona 60**

![Polymarket Setup Dashboard 2.0, tema oscuro: velas, zonas de soporte y resistencia, libro de órdenes de Polymarket y libro de órdenes del exchange](assets/v2-desktop-dark.png)

**Tema claro**

![Polymarket Setup Dashboard 2.0, tema claro: velas de Bybit, libros de órdenes, señales](assets/v2-desktop-light.png)

Hay más capturas de pantalla (teléfono, claro y oscuro) en [Capturas de pantalla](#capturas-de-pantalla).

## Contenido

- [Demo](#demo)
- [Novedades de la versión 2.1](#novedades-de-la-versión-21)
- [Novedades de la versión 2.0](#novedades-de-la-versión-20)
- [Bloques](#bloques)
- [Capturas de pantalla](#capturas-de-pantalla)
- [Configuración](#configuración)
- [Parte abierta y parte cerrada](#parte-abierta-y-parte-cerrada)
- [Tecnología](#tecnología)
- [Nota sobre los datos](#nota-sobre-los-datos)
- [Estado del proyecto y notas legales](#estado-del-proyecto-y-notas-legales)
- [Búsqueda de colaboradores de desarrollo](#búsqueda-de-colaboradores-de-desarrollo)
- [Ejecución en local](#ejecución-en-local)

## Demo

Abra la [página de demo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/). Es una **instantánea congelada** grabada el 2026-12-23 a las 15:32 UTC. No es en vivo: el reloj, los precios y los libros de órdenes no se mueven. Los controles funcionan: activar y desactivar bloques, arrastrar y cambiar el tamaño, velas, zonas, lado del libro de órdenes y paso de precio, tema. Los números de la página (por ejemplo, señales exitosas y win rate) son valores de ese momento, no un historial de resultados. La instantánea cubre rondas de 5 minutos.

## Novedades de la versión 2.1

La versión 2.1 corrige el gráfico y el diseño en el teléfono.

| Novedad en 2.1 | Qué hace |
|---|---|
| Sin línea sobre las pausas de datos | Si una fuente no envía nada durante más de 6 s, el gráfico deja un hueco en lugar de una línea diagonal. |
| Recuperación tras la suspensión | Si la pestaña estuvo oculta o la conexión estuvo caída más de 5 s, la página carga de nuevo el historial. Sin saltos tras bloquear la pantalla del teléfono. |
| Desplazamiento en el teléfono y escala de precio | Un gesto vertical sobre el gráfico desplaza la página. La escala de precio se limita a ±$500 alrededor del TWAP; un doble toque restablece la escala automática. |
| Barra superior en el teléfono | El logotipo, los botones de periodo, Live y los ajustes caben en una sola línea. |
| Botones 1H y 1D | Se muestran, pero están desactivados por ahora: estos periodos necesitan un historial de precios largo. |
| Línea de Price to beat | Más gruesa y más visible sobre las zonas verdes y rojas. Color en Settings: Contrast, Amber o Soft. |

Los detalles están en el [registro de cambios](CHANGELOG.es.md).

## Novedades de la versión 2.0

La versión 2.0 es una página nueva. La versión 1 tenía un solo gráfico con mosaicos. La versión 2.0 es un conjunto de bloques que usted mismo organiza.

| Novedad en 2.0 | Qué hace |
|---|---|
| Round shelf (barra de la ronda) | Título de la ronda y rango horario en ET, price to beat, TWAP actual de 60 segundos con la diferencia, precios de Up y Down, la señal para la siguiente ronda, temporizador de la ronda. La barra se queda en su sitio al desplazarse |
| Candles (velas) | El gráfico muestra líneas de los exchanges o velas de un solo exchange. Paso de vela: de 1 segundo a 1 minuto |
| Zonas de soporte y resistencia 5 / 15 / 60 | Niveles a partir de barras de 5 segundos, 15 segundos y 1 minuto de un exchange líder. Cada paso tiene su propio botón: zonas con etiquetas, solo zonas, desactivado. Un paso mayor se dibuja con más fuerza |
| Libro de órdenes de Polymarket | El libro del token Up o Down de la ronda actual: precio en centavos, participaciones, total |
| Libro de órdenes del exchange (futuros perpetuos) | Bybit, Binance, OKX, o los tres sumados en un solo libro. Paso de precio: $0.1, $1, $5 o $10 |
| Signals block (bloque de señales) | Una línea por señal: fuente, Up o Down, el precio del token de Polymarket en ese momento, la hora y el resultado oficial de la ronda |
| Configuración por exchange | Cada exchange se activa por separado: su línea en el gráfico, sus señales, sus velas, sus zonas, su libro de órdenes. Use solo el exchange en el que confíe para su análisis |
| Round pills (etiquetas de rondas) | Rondas pasadas bajo el gráfico con su resultado |
| Layout (disposición) | Cada bloque se puede activar o desactivar, mover y cambiar de tamaño. Tres perfiles de disposición se guardan en el backend. En un teléfono los bloques quedan en una columna |
| Themes (temas) | System, Light y Dark. El cambio se aplica al instante, sin recargar la página |
| Estado de la conexión | Tiempo de ida y vuelta a Bybit, Binance, OKX y Polymarket detrás del botón Live |
| Carga más rápida | Durante el inicio los puntos van a búferes y el gráfico se dibuja una sola vez al final |

La lista completa de cambios está en el [registro de cambios](CHANGELOG.es.md).

## Bloques

| Bloque | Qué muestra |
|---|---|
| Round shelf (barra de la ronda) | Price to beat, TWAP actual 60 s, Up / Down en centavos con bid y ask, señal para la siguiente ronda, tiempo restante |
| Round chart (gráfico de la ronda) | Líneas de los exchanges o velas, línea TWAP con relleno, segmento de price to beat por ronda, límites de las rondas, zonas 5 / 15 / 60 |
| Prices (precios) | TWAP 60 s y el último precio de Bybit, Binance y OKX. Por exchange: señal actual, señales exitosas sobre el total, win rate |
| Flow · perp futures (flujo · futuros perpetuos) | Intensidad del flujo de volumen, percentil de clímax (volumen), percentil de clímax (delta), potencia agregada |
| Signals (señales) | Registro de señales de dirección con el precio del token en el momento de la señal y el resultado: acierto, error o ronda no terminada |
| Polymarket book (libro de Polymarket) | Asks y bids del token Up o Down de la ronda actual, spread, precio medio |
| Exchange book · perp (libro del exchange · perpetuos) | Asks y bids de los futuros perpetuos de BTC en un exchange o en los tres, con una barra de participación por exchange |

## Capturas de pantalla

Tema claro, velas:

![Polymarket Setup Dashboard 2.0, tema claro: velas de Bybit, libros de órdenes, señales](assets/v2-desktop-light.png)

Teléfono, tema claro y oscuro (página completa):

| Claro | Oscuro, con la zona 60 |
|---|---|
| <img src="assets/v2-mobile-light.png" width="300" alt="Polymarket Setup Dashboard 2.0 en un teléfono, tema claro"> | <img src="assets/v2-mobile-dark.png" width="300" alt="Polymarket Setup Dashboard 2.0 en un teléfono, tema oscuro, zona 60"> |

## Configuración

Abra Settings (configuración) con el botón del engranaje.

| Ajuste | Opciones |
|---|---|
| Blocks (bloques) | Round chart, Prices, Flow gauges, Polymarket book, Exchange book, Signals: cada uno activado o desactivado |
| Chart lines (líneas del gráfico) | Bybit, Binance, OKX: cada una activada o desactivada |
| Candles (velas) | Exchange (Bybit, Binance u OKX) y paso |
| Zones (zonas) | Exchange líder para las zonas; botones de paso 5 / 15 / 60 en el gráfico |
| Signal sources (fuentes de señales) | TWAP 60s, Bybit, Binance, OKX: cada una activada o desactivada |
| Chart look (aspecto del gráfico) | TWAP fill, grid |
| Layout profiles (perfiles de disposición) | Guardar y aplicar tres disposiciones (requiere el backend; no está en la demo congelada) |
| Theme (tema) | System, Light, Dark |

## Parte abierta y parte cerrada

- **Abierto en este repositorio:** la página del panel ([`index.html`](index.html)), los datos grabados para la demo congelada ([`data/v2/`](data/v2/)), las capturas de pantalla y la ventana TWAP en Go en [`core/`](core/).
- **Cerrado:** el backend que recopila los flujos de los exchanges y de Polymarket, y la lógica de las señales. Están en un repositorio privado.

La página de este repositorio funciona como una demo congelada. Un pequeño script al comienzo de `index.html` responde a sus solicitudes con los archivos grabados. Para datos en vivo, la página necesita un backend con los mismos endpoints.

## Tecnología

| Parte | Lenguaje y herramientas | Dónde |
|---|---|---|
| Motor del backend: flujos de precios, flujo de mercado de Polymarket, libros de órdenes, señales | **Go** (clientes WebSocket y HTTP) | Repositorio privado |
| Ventana TWAP | **Go**, solo biblioteca estándar, con pruebas | [`core/`](core/) |
| Página del panel | **HTML y JavaScript**, un solo archivo | [`index.html`](index.html) |
| Gráficos | [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0) | CDN |
| Disposición de bloques | [Gridstack](https://github.com/gridstack/gridstack.js) (MIT) | CDN |

## Nota sobre los datos

- Las líneas de los exchanges, las velas y los libros de órdenes son datos de futuros perpetuos BTC-USDT de Bybit, Binance y OKX.
- La línea TWAP es nuestro propio promedio ponderado por tiempo de 60 segundos del precio BTC/USD de Pyth. Polymarket liquida las rondas con Chainlink BTC/USD, por lo que los valores pueden diferir en unos pocos dólares.
- El price to beat y los resultados de las rondas se toman de Polymarket.
- Los precios de Up y Down son el mejor ask de cada token de la ronda actual.
- El win rate de la página es la proporción de señales cuya dirección coincidió con el resultado de la ronda. No es ganancia: no incluye el precio del token ni las comisiones.

## Estado del proyecto y notas legales

- **Proyecto de investigación.** Estudiamos cómo se mueven juntos el precio de BTC en los exchanges y el precio de la ronda de Polymarket. El panel es nuestra herramienta de investigación.
- **No se vende nada.** Este repositorio no tiene plan de pago, ni suscripción, ni formulario de pago. La demo es gratuita y no necesita cuenta.
- **Sin operaciones.** El panel no tiene función de órdenes y nunca pide claves de billetera ni claves de exchange.
- **Sin servicio público en vivo.** La página pública es una instantánea congelada. No operamos un sitio público con datos de exchanges en vivo.
- **Su propia responsabilidad.** Si conecta la página a datos en vivo, debe cumplir los términos de cada fuente de datos y la ley de su país.

## Búsqueda de colaboradores de desarrollo

Buscamos personas que quieran desarrollar este panel con nosotros: backend en Go, calidad de datos, front end, diseño, pruebas. Escriba a [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com) o abra un issue.

## Ejecución en local

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

La página carga las fuentes, la biblioteca de gráficos y la biblioteca de disposición desde CDN públicos, por lo que necesita acceso a internet.

## Créditos

Gráficos: [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0). Disposición: [Gridstack](https://github.com/gridstack/gridstack.js) (MIT). Ambas se cargan desde unpkg.

*Palabras clave: panel de Polymarket, Polymarket BTC Up or Down, rondas de 5 minutos de Polymarket, libro de órdenes de Polymarket, price to beat, libro de órdenes de BTC Bybit Binance OKX, zonas de soporte y resistencia, velas, TWAP, análisis de mercados de predicción.*

> **Sobre la traducción.** Esta página fue traducida por un modelo de IA y puede contener errores. Si encuentra un error, escriba a epiai.lab@gmail.com o [abra una incidencia en GitHub](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) e indique dónde está.
