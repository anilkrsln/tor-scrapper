# 🧅 Tor Scraper - TOR Network Intelligence Collector

**Tor Scraper**, siber tehdit istihbaratı (CTI) süreçlerinde "Collection" (Toplama) aşamasını otomatize etmek amacıyla geliştirilmiş, **Go (Golang)** tabanlı yüksek performanslı bir web kazıma (scraping) aracıdır.

Bu araç, `.onion` uzantılı siteleri **Tor ağı üzerinden anonim** olarak ziyaret eder, sitelerin **ekran görüntülerini (screenshot)** alır ve **HTML kaynak kodlarını** indirir.

---

## 🚀 Özellikler

* **🕵️‍♂️ Anonimlik:** Tüm trafik SOCKS5 protokolü üzerinden Tor ağına (`127.0.0.1:9150`) tünellenir. Gerçek IP adresi asla sızdırılmaz.
* **⚡ Yüksek Performans (Concurrency):** Go'nun **Goroutines** ve **Channels** yapısı kullanılarak "Worker Pool" mimarisiyle geliştirilmiştir. Aynı anda birden fazla siteyi tarayabilir.
* **📸 Akıllı Yakalama:** `chromedp` (Headless Chrome) kullanılarak sitelerin render edilmiş son hallerinin ekran görüntüsünü (`.png`) ve kaynak kodunu (`.html`) kaydeder.
* **🛡️ OpSec (Operasyonel Güvenlik):** User-Agent manipülasyonu ile tarayıcı parmak izini gizler. Başlangıçta otomatik Tor bağlantı kontrolü yapar.
* **📝 Detaylı Loglama:**  `scan_report.log` dosyası ile başarılı/başarısız tüm işlemler raporlanır.
* **u Dayanıklılık (Fault Tolerance):** Kapanan veya zaman aşımına uğrayan siteler programı durdurmaz, otomatik olarak pas geçilir.

---

## 🛠️ Mimari ve Çalışma Mantığı

1.  **Input:** `targets.yaml` dosyasındaki hedef URL'ler okunur ve bir kuyruğa (Channel) eklenir.
2.  **Worker Pool:** Belirlenen sayıda (Varsayılan: 3) **Goroutine** (İşçi) başlatılır.
3.  **Tor Tunneling:** Her işçi, kendine özel izole bir tarayıcı context'i oluşturur ve trafiği yerel Tor portuna yönlendirir.
4.  **Processing:**
    * Siteye bağlanılır -> Render beklenir -> HTML kaydedilir -> Screenshot alınır.
5.  **Output:** Sonuçlar `scraped_data/` klasörüne, loglar `scan_report.log` dosyasına yazılır.

---

## ⚙️ Kurulum ve Gereksinimler

### Ön Koşullar
1.  **Go (Golang):** Sisteminizde Go kurulu olmalıdır.
2.  **Tor Servisi:**
    * **Windows:** Tor Browser açık olmalıdır (Varsayılan Port: `9150`).
    * **Linux/Mac:** Tor servisi çalışıyor olmalıdır (Varsayılan Port: `9050` - *Kod içinden portu değiştirebilirsiniz*).

### Kurulum Adımları

Projeyi klonlayın ve bağımlılıkları indirin:

```bash
git clone [https://github.com/KULLANICI_ADIN/thor-scraper.git](https://github.com/KULLANICI_ADIN/thor-scraper.git)
cd thor-scraper

# Gerekli kütüphaneleri yükleyin
go mod init thor-scraper
go mod tidy

```

## Kullanım
Hedefleri Belirleyin: targets.yaml dosyasına taramak istediğiniz .onion adreslerini ekleyin:
- [http://proje-ornek-adresi.onion](http://proje-ornek-adresi.onion)

Aracı Çalıştırın:

Bash
go run main.go
Sonuçları İnceleyin: Tarama bittiğinde scraped_data klasöründe verileri bulabilirsiniz.