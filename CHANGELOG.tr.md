# Polymarket Setup Dashboard — değişiklik günlüğü

[English](CHANGELOG.md) · [Русский](CHANGELOG.ru.md) · [Українська](CHANGELOG.uk.md) · [Deutsch](CHANGELOG.de.md) · [Français](CHANGELOG.fr.md) · **Türkçe** · [Español](CHANGELOG.es.md)

## 2.1.0 — 2026-12-24

Grafik ve telefon yerleşimi için düzeltmeler.

- **Veri duraklamalarında çizgi yok:** bir kaynak 6 saniyeden uzun süre (veya daha uzunsa iki grafik adımı kadar) veri göndermezse, grafik boşluk bırakır. Önceden grafik duraklamanın üzerinden düz bir çapraz çizgi çiziyordu.
- **Uykudan sonra yetişme:** sekme 5 saniyeden uzun süre gizli kaldıktan sonra geri geldiğinde veya canlı bağlantı 5 saniyeden uzun süre kesildikten sonra geri geldiğinde, sayfa geçmişi yeniden yükler ve grafiği yeniden çizer. Önceden telefon ekranı kilitlendikten sonra grafikte bir sıçrama oluyordu.
- **Telefon: sayfa kaydırma ve fiyat ölçeği.** Grafikte dikey kaydırma sayfayı kaydırır. Fiyat ölçeği TWAP çevresinde ±$500 ile sınırlıdır; çift dokunuş otomatik ölçeği geri getirir.
- **Telefon: üst çubuk tek satırda:** logo, dönem düğmeleri, Live ve ayarlar 360–412 px genişlikte tek satıra sığar.
- **1H ve 1D düğmeleri:** görünür ama devre dışıdır. Bu dönemler uzun bir fiyat geçmişi gerektirir ve daha sonra gelecek.
- **Price-to-beat çizgisi daha kolay görülür:** 2 px, uzun çizgiler, yeşil ve kırmızı bölgelerde yüksek kontrast. Settings → Strike line colour: Contrast (varsayılan), Amber, Soft.
- **Bilinen sorun:** OKX akışı birkaç dakikaya kadar duraklayabilir. Grafik bu duraklamaları boşluk olarak gösterir.

## 2.0 — 1.x'e göre yenilikler

v2 yeni bir yerleşimdir (blokları açma/kapatma, sürükleme ve yeniden boyutlandırma, sunucuda saklanan yerleşim profilleri) ve yalnızca analiz içindir.
v1 veri kaynaklarını (pricechart motoru) korur ve şunları ekler:
- polymarket.com gibi üst raf: tur başlığı ve zaman aralığı, price to beat, Δ ile birlikte güncel 60 saniyelik TWAP, Up/Down, sinyal, tur zamanlayıcısı;
- borsa çizgileri veya mumlarla tur grafiği, 5/15/60 bölgeleri, price-to-beat çizgisi, tur etiketleri (sonucu olan geçmiş turlar);
- bloklar: Prices, Flow (süresiz vadeli işlemler), Signals, Polymarket emir defteri, borsa emir defterleri;
- üst çubukta bağlantı durumu (siz, Bybit, Binance, OKX, Polymarket);
- 5M / 15M anahtarı.

v2 özellikleri ayrıntılı olarak (v1'e göre yeni):
- **Destek / direnç bölgeleri 5 / 15 / 60:** seviyeler, tek bir öncü borsanın (Bybit, Binance veya OKX; Settings içinde seçilir) 5 saniyelik, 15 saniyelik ve 1 dakikalık çubuklarından gelir. Her adımın grafikte kendi düğmesi vardır: bölgeler + etiketler → yalnızca bölgeler → kapalı. Daha yüksek adım daha belirgin çizilir.
- **Polymarket emir defteri** (blok): geçerli turun UP veya DOWN token'ının defteri (Up / Down düğmeleri).
- **Borsa emir defteri · perp** (blok): Bybit, Binance, OKX veya All (üç defter toplanır, her biri ortak orta fiyata kaydırılır); fiyat adımı $0.1 / $1 / $5 / $10.
- **Signals bloğu:** sinyal başına bir satır — kaynak, ▲ UP / ▼ DOWN, sinyal anındaki Polymarket token fiyatı, zaman, resmî sonuç (✓ doğru, ✗ yanlış, … tur bitmedi). Blok başlığında kaynak filtre düğmeleri: TWAP 60s, Bybit, Binance, OKX (Settings içinde de var). Üst raftaki "Signal · next round" kutusu son tahmini kazanma oranıyla birlikte gösterir.
- **Grafik seçenekleri:** her borsa için borsa çizgilerini açma/kapatma, mum modu (tek borsa, adım 1 sn – 1 dk), TWAP dolgusu, ızgara.
- **Yerleşim:** her blok açılıp kapatılabilir, başlığından taşınabilir ve köşesinden yeniden boyutlandırılabilir; 3 yerleşim profili sunucuda saklanır (bilgisayar ve telefon); telefon: sabit sırada tek sütun.
- **Tema:** System / Light / Dark.

## 2026-12-23

### Dashboard v2 (`index.html`)
- **Saat dilimi:** tur aralığı, grafik ekseni ve ipuçları, Polymarket gibi ET (America/New_York) saatiyle ("December 23, 9:40 AM – 9:45 AM ET"). Önceden tarayıcının yerel saatiydi.
- **Tur zamanlayıcısı:** Polymarket gibi, tam saniyeler yukarı yuvarlanır; her karede sistem saatinden yeniden hesaplanır (gizli sekmeler için ek olarak 200 ms yedek). Önceden 1 sn'lik bir aralıktı; yoğun sayfada ~2 sn'ye kadar geriliyordu ve 1 sn eksik gösteriyordu.
- **Üst raf sabitlendi:** piyasa rafı üst çubuğun altında sabit kalır; değerlerin genişliği sabittir, bu yüzden bir değerin uzunluğu değiştiğinde (0.1¢ → 100.0¢, WAIT → ▼ DOWN) bloklar artık zıplamaz.
- **Up/Down:** motorun WebSocket'inden gelen canlı en iyi ask ana kaynaktır (≤ 3 sn eski, yalnızca geçerli tur); sorgulanan REST defteri yalnızca yedektir. Neden: REST defteri geride kalıyordu (Polymarket 6¢ gösterirken 31¢ görünüyordu).
- **Tema:** Settings → Theme: System / Light / Dark. Tüm renkler CSS değişkenlerine taşındı. Değişiklik yerinde ~20 ms içinde uygulanır (grafik ve seri renkleri yeniden okunur), sayfa yenilenmez; System seçeneği işletim sistemi anahtarını canlı izler. Test için geçersiz kılma: `?theme=light|dark|auto`.
- **Duyarlı yerleşim:** 360–1440 px aralığında yatay taşma yok. 769–1280 px: üst çubukta kısa kaynak adları, daha küçük raf değerleri; ≤ 900 px: üst çubuk satır atlar; ≤ 768 px: grafik başlığı kendi başlığını gizler, bölge düğmeleri satır atlamaz.
- **Uyarı (altbilgi):** tam metin — yalnızca analiz, finansal tavsiye değildir; veriler gecikmeli veya hatalı olabilir; yüksek kayıp riski, yalnızca yasal olduğu yerde kullanın; Polymarket, Chainlink, Pyth, Binance, Bybit, OKX ile bağlantısı yoktur.
- **Grafikte price to beat:** tur başına bir kesikli parça, tur başlangıcından tur sonuna kadar (tur başına ayrı bir seri, son 30 tur). Turlar arasında dikey birleşim yok, solda tam genişlikte çizgi yok; geçerli turun parçası tur sonunda biter ve "Price to beat" etiketini taşır.
- **Daha hızlı yükleme (10–20 sn yerine ~3 sn, sayfa artık "yanıt vermiyor" durumuna düşmüyor):** açılış sırasında noktalar yalnızca tamponlara gider; grafik sonunda bir kez çizilir. Tampon kırpma artık her noktada 40 000 öğelik bir diziyi kaydırmaz. Profil uygulama, zaman dilimi değiştirme ve Reset layout işlemlerini de hızlandırır (bunlar hâlâ yeniden yükler).
- **Signals bloğu: tek sütun.** Satır başına bir sinyal, en yenisi üstte, dikey kaydırma; alanlar hizalıdır. Etiketler daha küçük (26 px, 12 px metin). Telefon: blok varsayılan olarak 8 satır yüksekliğindedir; yüksekliği köşeden değiştirilebilir (dokunmatik ekranlarda her zaman görünür) ve telefon başına saklanır.
- **Bağlantı süreleri Live düğmesinin arkasında:** üst çubuk yalnızca "Live" gösterir; tıklama küçük bir liste açar (You, Bybit, Binance, OKX, Polymarket, ms); dışarı tıklama kapatır. Üst çubukta yer açar; telefonlarda çubuk yine tek satırdır.

### Motor (pricechart)
- **Her `price_change` ile Up/Down:** geçerli turun token'larının her artımlı `price_change` (ve `best_bid_ask`) mesajından en iyi ask alınır; yalnızca değişiklikler gönderilir, ayrıca 1 sn'lik canlı tutma mesajı vardır. Önceden yalnızca tam `book` anlık görüntüleri kullanılıyordu, bu yüzden Up/Down bunların arasında donuyordu. 5m (`main.go`) ve 15m (`fifteen.go`) için yapıldı.
- **Tur geçişi tam sınırda:** sonraki turun token'larına önceden abone olunur; 100 ms'lik bir zamanlayıcı bunları sınırda devreye alır. Önceden 10 sn'ye kadar geç oluyordu. Gamma'nın sınırdan hemen sonra hâlâ listelediği bitmiş turlar atlanır.
- **Tur başlangıcında yeniden bağlanma yok:** yeniden abone olma (soketi yeniden bağlar, 1–5 sn veri gelmez), geçerli turun token'ları değişmedikçe turun 60. saniyesine kadar bekler.
- **Eskime bekçisi (watchdog) 60 sn → 10 sn:** Polymarket piyasa soketi için (5m ve 15m).
- `go vet`, `go test ./cmd/pricechart`: geçer. Dosyalar `gofmt` ile biçimlendirildi.

> **Çeviri hakkında.** Bu sayfa bir yapay zekâ modeli tarafından çevrilmiştir ve hata içerebilir. Bir hata fark ederseniz epiai.lab@gmail.com adresine yazın veya [GitHub'da bir kayıt açın](https://github.com/Episode-lab/Polymarket-Setup-Dashboard/issues) ve hatanın yerini belirtin.
