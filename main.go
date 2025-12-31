package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/proxy"
)

const (
	TorProxyIP     = "127.0.0.1" // tor ağına bağlanabilmek için gerekli yapılandırmalar
	TorProxyPort   = "9150"
	OutputDir      = "scraped_data"    // çıktıları alacağımız dosya
	LogFile        = "scan_report.log" // log dosyası
	WorkerCount    = 3                 // eşzamanalı çalışacak worker sayısı
	RequestTimeout = 90 * time.Second
)

// logger
type Logger struct {
	mu   sync.Mutex
	file *os.File
}

// log için gerekli tarih saat formatı
func (l *Logger) Log(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	formattedMsg := fmt.Sprintf("[%s] [%s] %s", timestamp, level, msg)
	// estetik gözükmesi için renk kodları (burası yapay zeka ile yapıldı)
	if level == "SUCCESS" {
		fmt.Printf("\033[32m%s\033[0m\n", formattedMsg)
	} else if level == "ERROR" {
		fmt.Printf("\033[31m%s\033[0m\n", formattedMsg)
	} else if level == "WARNING" {
		fmt.Printf("\033[33m%s\033[0m\n", formattedMsg)
	} else {
		fmt.Println(formattedMsg)
	}
	if l.file != nil {
		l.file.WriteString(formattedMsg + "\n")
	}
}

// URL temizleme
func cleanURL(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimLeft(line, "-")
	line = strings.TrimSpace(line)
	return line
}

// URL leri okuma
func readTargets(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var targets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := cleanURL(scanner.Text())
		if strings.HasPrefix(line, "http") {
			targets = append(targets, line)
		}
	}
	return targets, scanner.Err()
}

func verifyTorConnection(logger *Logger) bool {
	logger.Log("INFO", "Tor Bağlantısı ve IP Adresi kontrol ediliyor...")
	dialer, err := proxy.SOCKS5("tcp", TorProxyIP+":"+TorProxyPort, nil, proxy.Direct)
	if err != nil {
		logger.Log("ERROR", fmt.Sprintf("Proxy başlatılamadı: %v", err))
		return false
	}
	transport := &http.Transport{Dial: dialer.Dial}
	client := &http.Client{Transport: transport, Timeout: 20 * time.Second}

	resp, err := client.Get("https://check.torproject.org/api/ip")
	if err != nil {
		logger.Log("ERROR", fmt.Sprintf("IP kontrolü başarısız: %v", err))
		return false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	logger.Log("SUCCESS", fmt.Sprintf("Tor IP: %s", strings.TrimSpace(string(body))))
	return true
}

func worker(id int, jobs <-chan string, wg *sync.WaitGroup, logger *Logger) {
	defer wg.Done()

	proxyAddr := fmt.Sprintf("socks5://%s:%s", TorProxyIP, TorProxyPort)
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer(proxyAddr), // interneti tora yönlendir
		chromedp.Flag("headless", true), // tarayıcıyı arka planda çalıştır
		chromedp.IgnoreCertErrors,
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"), // tarayıcı gibi gözükmek için gerekli Useragent
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	for targetURL := range jobs { // kanaldan veri geldikçe çalış veri bitince döngüyü bitir
		logger.Log("INFO", fmt.Sprintf("Worker-%d [START]: %s", id, targetURL))

		ctx, cancel := chromedp.NewContext(allocCtx)
		ctx, cancelTimeout := context.WithTimeout(ctx, RequestTimeout)

		var screenshotBuf []byte
		var htmlContent string

		// chromedp ayarları
		err := chromedp.Run(ctx,
			chromedp.Navigate(targetURL),
			chromedp.Sleep(10*time.Second),
			chromedp.OuterHTML("html", &htmlContent),
			chromedp.FullScreenshot(&screenshotBuf, 90),
		)

		if err != nil {
			logger.Log("WARNING", fmt.Sprintf("Siteye erişilemiyor! (%s): %v", targetURL, err))
		} else {
			// Hem HTML hem Screenshot kaydet
			savedHTML := saveFile(targetURL, []byte(htmlContent), "html", logger)
			savedPNG := saveFile(targetURL, screenshotBuf, "png", logger)

			if savedHTML && savedPNG {
				logger.Log("SUCCESS", fmt.Sprintf("Veri alındı: %s", targetURL))
			}
		}

		cancelTimeout()
		cancel()
	}
}

func saveFile(targetURL string, data []byte, ext string, logger *Logger) bool {
	// dosya ismine sıkıntı olabilecek karakterleri temizle
	fileName := strings.ReplaceAll(targetURL, "http://", "")
	fileName = strings.ReplaceAll(fileName, "https://", "")
	fileName = strings.ReplaceAll(fileName, "/", "_")
	fileName = strings.ReplaceAll(fileName, ":", "")

	// uzantıyı ekle
	fileName = fileName + "." + ext

	fullPath := filepath.Join(OutputDir, fileName)

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		logger.Log("ERROR", fmt.Sprintf("%s dosyası yazılamadı: %v", ext, err))
		return false
	}
	return true
}

func main() {
	if _, err := os.Stat(OutputDir); os.IsNotExist(err) { // çıktı alınacak klasörü kontorl et yoksa oluştur
		os.Mkdir(OutputDir, 0755)
	}
	logFile, _ := os.OpenFile(LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666) //dosya izinleri ( yapay zeka kullanılmıştır)
	defer logFile.Close()
	logger := &Logger{file: logFile}

	logger.Log("INFO", "Tor Scraper Başlatılıyor...")

	if !verifyTorConnection(logger) {
		logger.Log("FATAL", "Tor bağlantısı kurulamadı.")
		return
	}

	targets, err := readTargets("targets.yaml")
	if err != nil {
		logger.Log("FATAL", "targets.yaml okunamadı!")
		return
	}
	logger.Log("INFO", fmt.Sprintf("%d adet hedef yüklendi.", len(targets)))

	jobs := make(chan string, len(targets))
	var wg sync.WaitGroup //tüm işlemler bitmeden main fonksiyonu kapatmamak için

	for i := 1; i <= WorkerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg, logger) // workerlar arkada işlem yapmaya başlasın
	}

	for _, url := range targets {
		jobs <- url
	}
	close(jobs)

	wg.Wait()
	logger.Log("INFO", "Tüm işlemler tamamlandı, uygulama sonlandırılıyor...")
}
