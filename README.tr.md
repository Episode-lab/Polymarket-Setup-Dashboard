# Polymarket Setup Dashboard 2.1: Emir defterleri, mumlar ve destek ile direnç bölgeleriyle BTC Up or Down turları

[![Demo](https://img.shields.io/badge/demo-frozen%20snapshot-blue)](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)
![Version](https://img.shields.io/badge/version-2.1-orange)
![Status](https://img.shields.io/badge/status-research%20project-informational)
![Stack](https://img.shields.io/badge/stack-Go%20%2B%20HTML%20%2B%20JS-lightgrey)
![Orders](https://img.shields.io/badge/places%20orders-no-success)
![Price](https://img.shields.io/badge/price-nothing%20is%20sold-success)

[English](README.md) · [Русский](README.ru.md) · [Українська](README.uk.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · **Türkçe** · [Español](README.es.md)

[Değişiklik günlüğü](CHANGELOG.tr.md) · [Demo](https://episode-lab.github.io/Polymarket-Setup-Dashboard/)

**Polymarket Setup Dashboard**, Polymarket Bitcoin "Up or Down" 5 dakikalık turları için bir analiz ekranıdır. Tek bir sayfa; turu (price to beat — karşılaştırma fiyatı, kalan süre, Up ve Down fiyatları), Bybit, Binance ve OKX üzerindeki BTC fiyatını çizgiler veya mumlar olarak, destek ve direnç bölgelerini, Polymarket emir defterini, üç borsanın süresiz vadeli işlem (perpetual futures) emir defterlerini, akış göstergelerini ve sonuçlarıyla birlikte yön sinyallerinin kaydını gösterir.

**Yalnızca veri gösterir. Emir vermez, hiçbir hesabın anahtarını tutmaz ve işlem yapmaz.**

> **Sorumluluk reddi.** Bu bir **araştırma projesidir**. **Burada hiçbir şey satılmaz:** abonelik yok, ücretli özellik yok, ödeme yok, hizmet olarak işlem sinyali yok. Pano yalnızca analiz amaçlıdır; yatırım tavsiyesi, teklif veya alım, satım ya da işlem yapma önerisi değildir. Sinyaller ve win rate değerleri geçmişi anlatır ve sonuçları öngörmez. Veriler gecikmeli, eksik veya yanlış olabilir. Tahmin piyasaları yüksek kayıp riski taşır ve bazı ülkelerde kısıtlanmıştır: bunları yalnızca sizin için yasal olduğu yerde kullanın. Polymarket, Chainlink, Pyth, Binance, Bybit, OKX veya TradingView ile bağlantılı değildir ve onlar tarafından onaylanmamıştır. Adlar yalnızca veri kaynaklarını belirtmek için kullanılır. Ticari markalar sahiplerine aittir.

**Koyu tema, 60 bölgesiyle**

![Polymarket Setup Dashboard 2.1, koyu tema: mumlar, destek ve direnç bölgeleri, Polymarket emir defteri ve borsa emir defteri](assets/v2-desktop-dark.png)

**Açık tema**

![Polymarket Setup Dashboard 2.1, açık tema: Bybit mumları, emir defterleri, sinyaller](assets/v2-desktop-light.png)

Daha fazla ekran görüntüsü (telefon, açık ve koyu) [Ekran görüntüleri](#ekran-görüntüleri) bölümündedir.

## İçindekiler

- [Demo](#demo)
- [Sürüm 2.1'deki yenilikler](#sürüm-21deki-yenilikler)
- [Sürüm 2.0'daki yenilikler](#sürüm-20daki-yenilikler)
- [Bloklar](#bloklar)
- [Ekran görüntüleri](#ekran-görüntüleri)
- [Ayarlar](#ayarlar)
- [Açık ve kapalı kısım](#açık-ve-kapalı-kısım)
- [Teknoloji](#teknoloji)
- [Veri notu](#veri-notu)
- [Proje durumu ve yasal notlar](#proje-durumu-ve-yasal-notlar)
- [Ortak geliştirici arayışı](#ortak-geliştirici-arayışı)
- [Yerel olarak çalıştırma](#yerel-olarak-çalıştırma)

## Demo

[Demo sayfasını](https://episode-lab.github.io/Polymarket-Setup-Dashboard/) açın. Bu, 2026-12-23 tarihinde 15:32 UTC'de kaydedilmiş **donmuş bir anlık görüntüdür**. Canlı değildir: saat, fiyatlar ve emir defterleri hareket etmez. Kontroller çalışır: blokları açma ve kapatma, sürükleme ve yeniden boyutlandırma, mumlar, bölgeler, emir defteri tarafı ve fiyat adımı, tema. Sayfadaki sayılar (örneğin başarılı sinyaller ve win rate) o ana ait değerlerdir, bir performans geçmişi değildir. Anlık görüntü 5 dakikalık turları kapsar.

## Sürüm 2.1'deki yenilikler

Sürüm 2.1, grafiği ve telefon yerleşimini düzeltir.

| 2.1'deki yenilikler | Ne yapar |
|---|---|
| Veri duraklamalarında çizgi yok | Bir kaynak 6 saniyeden uzun süre veri göndermezse, grafik çapraz çizgi yerine boşluk bırakır. |
| Uykudan sonra yetişme | Sekme gizli kaldıktan veya bağlantı 5 saniyeden uzun süre kesildikten sonra sayfa geçmişi yeniden yükler. Telefon ekranı kilitlendikten sonra sıçrama olmaz. |
| Telefonda kaydırma ve fiyat ölçeği | Grafikte dikey kaydırma sayfayı kaydırır. Fiyat ölçeği TWAP çevresinde ±$500 ile sınırlıdır; çift dokunuş otomatik ölçeği geri getirir. |
| Telefonda üst çubuk | Logo, dönem düğmeleri, Live ve ayarlar tek satıra sığar. |
| 1H ve 1D düğmeleri | Şimdilik görünür ama devre dışıdır: bu dönemler uzun bir fiyat geçmişi gerektirir. |
| Price-to-beat çizgisi | Daha kalın ve yeşil ile kırmızı bölgelerde daha kolay görülür. Rengi Settings içinde seçin: Contrast, Amber veya Soft. |

Değişikliklerin tam listesi [değişiklik günlüğündedir](CHANGELOG.tr.md).

## Sürüm 2.0'daki yenilikler

Sürüm 2.0 yeni bir sayfadır. Sürüm 1'de kutucuklu tek bir grafik vardı. Sürüm 2.0, sizin kendiniz düzenlediğiniz bir blok kümesidir.

| 2.0'daki yenilikler | Ne yapar |
|---|---|
| Round shelf (tur rafı) | ET saatiyle tur başlığı ve zaman aralığı, price to beat, farkıyla birlikte güncel 60 saniyelik TWAP, Up ve Down fiyatları, sonraki tur için sinyal, tur zamanlayıcısı. Raf, kaydırırken yerinde kalır |
| Candles (mumlar) | Grafik, borsa çizgilerini veya tek bir borsanın mumlarını gösterir. Mum adımı: 1 saniyeden 1 dakikaya |
| Destek ve direnç bölgeleri 5 / 15 / 60 | Öncü bir borsanın 5 saniyelik, 15 saniyelik ve 1 dakikalık çubuklarından seviyeler. Her adımın kendi düğmesi vardır: etiketli bölgeler, yalnızca bölgeler, kapalı. Daha yüksek adım daha belirgin çizilir |
| Polymarket emir defteri | Geçerli turun Up veya Down token'ının defteri: sent cinsinden fiyat, paylar, toplam |
| Borsa emir defteri (süresiz vadeli işlemler) | Bybit, Binance, OKX veya üçü tek bir defterde toplanmış olarak. Fiyat adımı: $0.1, $1, $5 veya $10 |
| Signals block (sinyal bloğu) | Sinyal başına bir satır: kaynak, Up veya Down, o andaki Polymarket token fiyatı, zaman ve resmî tur sonucu |
| Borsa bazında kurulum | Her borsa ayrı ayrı açılır: grafikteki çizgisi, sinyalleri, mumları, bölgeleri, emir defteri. Analiziniz için yalnızca güvendiğiniz borsayı kullanın |
| Round pills (tur etiketleri) | Grafiğin altında geçmiş turlar ve sonuçları |
| Layout (yerleşim) | Her blok açılıp kapatılabilir, taşınabilir ve yeniden boyutlandırılabilir. Üç yerleşim profili arka uçta (backend) saklanır. Telefonda bloklar tek sütunda durur |
| Themes (temalar) | System, Light ve Dark. Değişiklik, sayfa yenilenmeden hemen uygulanır |
| Bağlantı durumu | Live düğmesinin arkasında Bybit, Binance, OKX ve Polymarket'e gidiş-dönüş süresi |
| Daha hızlı yükleme | Başlangıçta noktalar tamponlara gider ve grafik sonunda bir kez çizilir |

Değişikliklerin tam listesi [değişiklik günlüğündedir](CHANGELOG.tr.md).

## Bloklar

| Blok | Ne gösterir |
|---|---|
| Round shelf (tur rafı) | Price to beat, güncel TWAP 60 s, sent cinsinden Up / Down (bid ve ask ile), sonraki tur için sinyal, kalan süre |
| Round chart (tur grafiği) | Borsa çizgileri veya mumlar, dolgulu TWAP çizgisi, tur başına price to beat parçası, tur sınırları, 5 / 15 / 60 bölgeleri |
| Prices (fiyatlar) | TWAP 60 s ve Bybit, Binance ve OKX'in son fiyatı. Borsa başına: güncel sinyal, tüm sinyaller içinde başarılı sinyaller, win rate |
| Flow · perp futures (akış · süresiz vadeli işlemler) | Hacim akışı yoğunluğu, climax yüzdelik dilimi (hacim), climax yüzdelik dilimi (delta), toplam güç |
| Signals (sinyaller) | Sinyal anındaki token fiyatı ve sonuçla birlikte yön sinyallerinin kaydı: doğru, yanlış veya tur bitmedi |
| Polymarket book (Polymarket defteri) | Geçerli turun Up veya Down token'ının ask ve bid'leri, spread, orta fiyat |
| Exchange book · perp (borsa defteri · süresiz) | Tek bir borsadaki veya üçündeki BTC süresiz vadeli işlemlerinin ask ve bid'leri; borsa başına bir pay çubuğuyla |

## Ekran görüntüleri

Açık tema, mumlar:

![Polymarket Setup Dashboard 2.1, açık tema: Bybit mumları, emir defterleri, sinyaller](assets/v2-desktop-light.png)

Telefon, açık ve koyu tema (tam sayfa):

| Açık | Koyu, 60 bölgesiyle |
|---|---|
| <img src="assets/v2-mobile-light.png" width="300" alt="Telefonda Polymarket Setup Dashboard 2.1, açık tema"> | <img src="assets/v2-mobile-dark.png" width="300" alt="Telefonda Polymarket Setup Dashboard 2.1, koyu tema, 60 bölgesi"> |

## Ayarlar

Dişli düğmesiyle Settings (ayarlar) bölümünü açın.

| Ayar | Seçenekler |
|---|---|
| Blocks (bloklar) | Round chart, Prices, Flow gauges, Polymarket book, Exchange book, Signals: her biri açık veya kapalı |
| Chart lines (grafik çizgileri) | Bybit, Binance, OKX: her biri açık veya kapalı |
| Candles (mumlar) | Borsa (Bybit, Binance veya OKX) ve adım |
| Zones (bölgeler) | Bölgeler için öncü borsa; grafikte 5 / 15 / 60 adım düğmeleri |
| Signal sources (sinyal kaynakları) | TWAP 60s, Bybit, Binance, OKX: her biri açık veya kapalı |
| Chart look (grafik görünümü) | TWAP fill, grid |
| Layout profiles (yerleşim profilleri) | Üç yerleşimi kaydet ve uygula (arka uç gerekir; donmuş demoda yok) |
| Theme (tema) | System, Light, Dark |

## Açık ve kapalı kısım

- **Bu depoda açık olanlar:** pano sayfası ([`index.html`](index.html)), donmuş demo için kaydedilmiş veriler ([`data/v2/`](data/v2/)), ekran görüntüleri ve [`core/`](core/) içindeki Go TWAP penceresi.
- **Kapalı olanlar:** borsa ve Polymarket akışlarını toplayan arka uç ve sinyal mantığı. Bunlar özel bir depodadır.

Bu depodaki sayfa donmuş bir demo olarak çalışır. `index.html` dosyasının başındaki küçük bir script, isteklerini kaydedilmiş dosyalardan yanıtlar. Canlı veri için sayfanın aynı uç noktalara sahip bir arka uca ihtiyacı vardır.

## Teknoloji

| Bölüm | Dil ve araçlar | Nerede |
|---|---|---|
| Arka uç motoru: fiyat akışları, Polymarket piyasa akışı, emir defterleri, sinyaller | **Go** (WebSocket ve HTTP istemcileri) | Özel depo |
| TWAP penceresi | **Go**, yalnızca standart kütüphane, testlerle | [`core/`](core/) |
| Pano sayfası | **HTML ve JavaScript**, tek dosya | [`index.html`](index.html) |
| Grafikler | [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0) | CDN |
| Blok yerleşimi | [Gridstack](https://github.com/gridstack/gridstack.js) (MIT) | CDN |

## Veri notu

- Borsa çizgileri, mumlar ve emir defterleri; Bybit, Binance ve OKX'in BTC-USDT süresiz vadeli işlem verileridir.
- TWAP çizgisi, Pyth BTC/USD fiyatının kendi hesapladığımız 60 saniyelik zaman ağırlıklı ortalamasıdır. Polymarket turları Chainlink BTC/USD üzerinden sonuçlandırır, bu nedenle değerler birkaç dolar farklı olabilir.
- Price to beat ve tur sonuçları Polymarket'ten alınır.
- Up ve Down fiyatları, geçerli turun her token'ının en iyi ask fiyatıdır.
- Sayfadaki win rate, yönü tur sonucuyla eşleşen sinyallerin oranıdır. Kâr değildir: token fiyatını ve ücretleri içermez.

## Proje durumu ve yasal notlar

- **Araştırma projesi.** Borsalardaki BTC fiyatı ile Polymarket tur fiyatının birlikte nasıl hareket ettiğini inceliyoruz. Pano bizim araştırma aracımızdır.
- **Hiçbir şey satılmaz.** Bu depoda ücretli plan, abonelik ve ödeme formu yoktur. Demo ücretsizdir ve hesap gerektirmez.
- **İşlem yok.** Panoda emir işlevi yoktur ve cüzdan anahtarlarını veya borsa anahtarlarını asla istemez.
- **Canlı herkese açık hizmet yok.** Herkese açık sayfa donmuş bir anlık görüntüdür. Canlı borsa verileri sunan herkese açık bir site işletmiyoruz.
- **Sorumluluk size aittir.** Sayfayı canlı verilere bağlarsanız, her veri kaynağının koşullarına ve ülkenizin yasalarına uymak zorundasınız.

## Ortak geliştirici arayışı

Bu panoyu bizimle birlikte geliştirmek isteyen kişiler arıyoruz: Go arka ucu, veri kalitesi, ön yüz, tasarım, test. [epiai.lab@gmail.com](mailto:epiai.lab@gmail.com) adresine yazın veya bir issue açın.

## Yerel olarak çalıştırma

```bash
git clone https://github.com/Episode-lab/Polymarket-Setup-Dashboard.git
cd Polymarket-Setup-Dashboard
python3 -m http.server 8000
# open http://127.0.0.1:8000
```

Sayfa yazı tiplerini, grafik kütüphanesini ve yerleşim kütüphanesini herkese açık CDN'lerden yükler, bu nedenle internet erişimi gerekir.

## Katkılar

Grafikler: [TradingView Lightweight Charts](https://github.com/tradingview/lightweight-charts) (Apache-2.0). Yerleşim: [Gridstack](https://github.com/gridstack/gridstack.js) (MIT). İkisi de unpkg üzerinden yüklenir.

*Anahtar kelimeler: Polymarket panosu, Polymarket BTC Up or Down, Polymarket 5 dakikalık turlar, Polymarket emir defteri, price to beat, BTC emir defteri Bybit Binance OKX, destek ve direnç bölgeleri, mumlar, TWAP, tahmin piyasası analizi.*

> **Çeviri hakkında.** Bu sayfa bir yapay zekâ modeli tarafından çevrilmiştir ve hata içerebilir. Bir hata fark ederseniz epiai.lab@gmail.com adresine yazın veya [GitHub'da bir kayıt açın](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) ve hatanın yerini belirtin.
