# Go IDS — Ağ ve Host Tabanlı Saldırı Tespit Sistemi

> Go ile yazılmış, ağ trafiğini (NIDS) ve sunucu loglarıyla kritik dosyaları (HIDS) izleyen; olayları imza ve anomali tabanlı motorlardan geçirip çok adımlı saldırıları korelasyonla puanlayan, alarmları SQLite'a kaydedip canlı bir Vue paneli ve CLI üzerinden sunan saldırı tespit sistemi.

---

## Hangi sorunu çözüyor?

Bir sunucuya yönelik saldırı genellikle tek bir olay değil, bir zincirdir: önce port taraması, ardından SSH'a kaba kuvvet denemeleri, sonra `/etc/passwd` gibi kritik bir dosyada değişiklik. Bu işaretlerin her biri farklı bir kaynakta (ağ paketleri, `auth.log`, dosya sistemi) ve tek başına "düşük önem" seviyesinde görünür.

Go IDS bu kaynakları tek bir olay modelinde birleştirir ve aynı IP'den gelen ilişkili adımları yakalar:

```
NIDS / HIDS (veri toplama) → EventBus → Detection Engine (imza + anomali)
  → Correlation Engine (zincir + skorlama) → Alerting (dedup + rate limit) → Storage (SQLite)
                                                        ↓
                                          REST API + SSE → Vue panel / idsctl
```

## Öne çıkan özellikler

| | Özellik | Ne işe yarar? |
|---|---|---|
| 🌐 | **NIDS — paket yakalama ve ayrıştırma** | `gopacket` ile paketler `core.Event`'e dönüştürülür; DNS sorgu adı ve HTTP metodu gibi uygulama katmanı bilgileri sınırlı bir payload önizlemesiyle eklenir. Bozuk paketler servisi düşürmez, sayılıp atlanır. |
| 🖥️ | **HIDS — log izleme ve dosya bütünlüğü (FIM)** | `fsnotify` ile log dosyaları `tail` edilir, syslog satırları ayrıştırılır, OpenSSH `Failed password` satırlarından kullanıcı ve kaynak IP çıkarılır; izlenen dosyalar için bir baseline oluşturulup değişiklikler `fim_change` olayı olarak yayınlanır. |
| 🔎 | **İmza tabanlı tespit** | `configs/rules.yaml` içindeki kurallar olay tipi, port ve metin deseniyle eşleşir. Kural dosyası **hot-reload** edilir: dosya değiştiğinde yeni kurallar tek bir atomik pointer değişimiyle devreye girer. |
| 📈 | **Anomali tespiti** | IP başına paket hızı için EWMA tabanlı baseline ve z-skor eşiği; belirli bir pencere içinde farklı port sayısına göre port taraması tespiti. Eşikler `config.yaml`'dan ayarlanır. |
| 🔗 | **Korelasyon ve skorlama** | `configs/correlation.yaml` içindeki zincir kuralları, aynı kaynak IP'den belirli bir süre içinde sırayla görülen alarm kategorilerini tek bir korele alarma dönüştürür; kategori ağırlıklarıyla 0–100 arası skor hesaplanır. |
| 🔔 | **Alerting** | Konsol ve webhook (Slack, Discord veya JSON kabul eden herhangi bir uç nokta) kanalları; fingerprint tabanlı tekilleştirme (dedup) ve webhook başına token bucket rate limit. Webhook'a yalnızca `high` / `critical` alarmlar gider. |
| 💾 | **Kalıcı depolama** | cgo gerektirmeyen `modernc.org/sqlite` ile WAL modunda SQLite; günlük retention döngüsü eski kayıtları siler ve disk doluluğu %90'ı geçince uyarı loglar. |
| 📊 | **Canlı panel** | Vue 3 panelinde Dashboard, canlı olay akışı (Server-Sent Events), Alerts ve Rules sayfaları. |
| 🛠️ | **`idsctl` CLI** | Çalışan `idsd`'nin durumunu, son olay/alarmları, yüklü kuralları ve sağlık durumunu terminalden sorgular. |
| ❤️ | **Operasyon uç noktaları** | `/healthz` (liveness), `/readyz` (storage erişimini kontrol eden readiness) ve Prometheus formatında `/metrics`. |

## Mimari

```mermaid
flowchart LR
    subgraph SENS["Sensörler"]
        N["internal/nids<br/>gopacket parser<br/>(canlı yakalama: -tags pcap)"]
        H["internal/hids<br/>log tail · syslog · authlog · FIM"]
    end

    BUS(["internal/core<br/>EventBus · Event / Alert modeli"])

    subgraph PIPE["internal/pipeline"]
        D["internal/detection<br/>SignatureDetector (hot-reload)<br/>AnomalyDetector (EWMA, port scan)"]
        C["internal/correlation<br/>zincir kuralları · skorlama"]
        A["internal/alerting<br/>dedup · router · rate limit"]
        D --> C --> A
    end

    N --> BUS
    H --> BUS
    BUS --> D
    A --> CON["Konsol"]
    A --> WH["Webhook"]
    PIPE --> S[("internal/storage<br/>SQLite (WAL) + retention")]

    subgraph API["internal/webapi — :8090"]
        R["/api/status · events · alerts · rules"]
        SSE["/api/events/stream (SSE)"]
        OPS["/healthz · /readyz · /metrics"]
    end

    S --> R
    BUS --> SSE
    API --> UI["web/frontend<br/>Vue 3 panel"]
    API --> CLI["cmd/idsctl"]

    CFG["internal/config<br/>configs/*.yaml (viper)"] -.-> SENS
    CFG -.-> PIPE
```

Tüm modüller `internal/core` altında tanımlı ortak `Event` / `Alert` modelini ve `Parser` / `Detector` / `Notifier` / `Storer` arayüzlerini kullanır. Bileşenler `cmd/idsd/wiring.go` içinde birbirine bağlanır.

## Teknoloji yığını

| Katman | Teknoloji |
|---|---|
| Dil / servis | Go, standart kütüphane `net/http` (Go 1.22+ metot tabanlı routing), `log/slog` |
| Paket yakalama | `google/gopacket` (canlı yakalama için libpcap / Npcap) |
| Dosya izleme | `fsnotify` |
| Yapılandırma | `spf13/viper` (YAML) |
| Depolama | SQLite — `modernc.org/sqlite` (saf Go, cgo yok) |
| Panel | Vue 3, Vue Router, Vite; testler için Vitest + `@vue/test-utils` + jsdom |
| Kalite / CI | `go vet`, `golangci-lint`, GitHub Actions |

## Gereksinimler

- Go 1.26+
- Node.js — panel için
- libpcap (Linux/macOS) veya Npcap (Windows) — yalnızca canlı paket yakalama için

## Kurulum ve çalıştırma

```bash
git clone https://github.com/HakaniOzdogan/IDS---Intrusion-Detection-System--.git
cd IDS---Intrusion-Detection-System--
go mod tidy
make build
make run          # go run ./cmd/idsd  →  API: http://localhost:8090
```

`idsd` varsayılan olarak `configs/config.yaml` dosyasını okur; farklı bir dosya için `-config` bayrağı kullanılır:

```bash
go run ./cmd/idsd -config configs/config.yaml
```

> **Varsayılan yapılandırma Linux içindir.** HIDS `/var/log/auth.log`, `/etc/passwd` ve `/etc/shadow` yollarını izler; bu dosyaları okumak için genellikle root yetkisi gerekir. Windows/macOS'ta veya root olmadan çalıştırırken `sensors.hids.enabled: false` yapın ya da `log_paths` / `watch_paths` değerlerini mevcut dosyalarla değiştirin; aksi hâlde servis başlangıçta hata verip kapanır. Örnek webhook adresi (`https://example.com/webhook`) de kendi uç noktanızla değiştirilmelidir.

### Canlı paket yakalama (NIDS)

Varsayılan `go build ./...` libpcap'e bağımlı değildir; bu derlemede NIDS yapılandırılmış olsa bile yalnızca bir uyarı loglanır. Gerçek yakalama için libpcap/Npcap kurulu bir sistemde `pcap` etiketiyle derleyin:

```bash
go run -tags pcap ./cmd/idsd       # cgo + libpcap/Npcap gerektirir
```

Dinlenecek arayüz `sensors.nids.interface` (varsayılan `eth0`) ile, promiscuous mod `sensors.nids.promiscuous` ile ayarlanır.

### Panel

```bash
cd web/frontend
npm install
npm run dev       # http://localhost:5173 — /api istekleri Vite proxy ile :8090'a yönlenir
npm test          # Vitest
```

### `idsctl`

```bash
go run ./cmd/idsctl status
go run ./cmd/idsctl events -limit 50
go run ./cmd/idsctl alerts
go run ./cmd/idsctl rules
go run ./cmd/idsctl health
# farklı adres: -addr http://host:8090
```

## Geliştirme komutları

```bash
make build   # go build ./...
make vet     # go vet ./...
make lint    # golangci-lint run
make test    # go test ./... -v
make run     # go run ./cmd/idsd
make tidy    # go mod tidy
```

## Yapılandırma

| Dosya | İçerik | Değişiklik ne zaman etkili olur? |
|---|---|---|
| `configs/config.yaml` | Log seviyesi, sensörler, modüller, anomali eşikleri, alert kanalları, storage yolu ve retention süresi | Yeniden başlatmada |
| `configs/rules.yaml` | İmza kuralları (`event_type`, `port`, `pattern`, `severity`) | **Anında** (hot-reload) |
| `configs/correlation.yaml` | Zincir kuralları (`categories`, `window_seconds`) ve kategori ağırlıkları | Yeniden başlatmada (rebuild gerekmez) |

`rules.yaml` içindeki kurallar uçtan uca doğrulama için hazırlanmış zararsız test desenleridir, gerçek tehdit imzaları değildir. Örnek korelasyon zincirleri:

- **`chain-attack-sequence`** — port taraması → SSH başarısız giriş → dosya bütünlük değişikliği (300 sn içinde, aynı IP)
- **`chain-ssh-bruteforce`** — 30 sn içinde üç başarısız SSH girişi

## API uç noktaları

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/status` | Servis durumu, aktif sensör sayısı |
| `GET` | `/api/events` | Kayıtlı olaylar |
| `GET` | `/api/events/stream` | Canlı olay akışı (Server-Sent Events) |
| `GET` | `/api/alerts` | Kayıtlı alarmlar |
| `GET` | `/api/rules` | Yüklü imza kuralları |
| `GET` | `/healthz` | Liveness — süreç cevap veriyor mu |
| `GET` | `/readyz` | Readiness — storage erişilebilir mi |
| `GET` | `/metrics` | Prometheus text format (`idsd_up`, `idsd_uptime_seconds`) |

## Testler

Her `internal/` paketinin yanında birim testleri bulunur. `test/integration/` altındaki uçtan uca senaryolar gerçek pipeline'ı çalıştırır:

- `TestScenarioPortScan` — port taramasının tespiti
- `TestScenarioSSHBruteForce` — SSH kaba kuvvet zinciri
- `TestScenarioFIMChangeIsQueryable` — FIM değişikliğinin storage üzerinden sorgulanabilmesi
- `TestScenarioMixedNIDSHIDSCorrelation` — NIDS ve HIDS olaylarının birlikte korelasyonu
- `TestSustainedLoadNoGoroutineLeak` — sürekli yük altında goroutine sızıntısı kontrolü

```bash
make test                 # tüm testler
go test -short ./...      # yük testlerini atlar
```

GitHub Actions (`.github/workflows/ci.yml`) her push ve pull request'te build, vet, test ve golangci-lint adımlarını çalıştırır.

## Proje yapısı

```
├── cmd/
│   ├── idsd/                 # ana servis: main.go, wiring.go, nids_pcap.go / nids_stub.go
│   └── idsctl/               # CLI kontrol aracı
├── internal/
│   ├── core/                 # Event/Alert modeli, EventBus, ortak arayüzler, logging
│   ├── config/               # config yükleme ve doğrulama
│   ├── nids/                 # paket ayrıştırma, canlı yakalama (pcap tag), metrikler
│   ├── hids/                 # log tail, syslog, authlog, FIM (unix/windows dosya sahipliği)
│   ├── detection/            # imza + anomali tespit motoru
│   ├── correlation/          # zincir kuralları, olay tamponu, skorlama
│   ├── alerting/             # console, webhook, SSE, dedup, rate limit, router
│   ├── pipeline/             # detection → correlation → alerting → storage akışı
│   ├── storage/              # SQLite, retention, disk alanı kontrolü
│   └── webapi/               # REST + SSE + ops uç noktaları
├── configs/                  # config.yaml, rules.yaml, correlation.yaml
├── web/frontend/             # Vue 3 panel
├── test/integration/         # uçtan uca senaryo ve yük testleri
├── md/                       # faz faz geliştirme planı
└── .github/workflows/ci.yml
```

## Tasarım kararları

- **Toplama ile karar vermeyi ayırmak:** HIDS başarısız giriş sayısını tutar ama "saldırı var" kararını vermez; bu karar tespit motorunundur. Her katman tek bir sorumluluk taşır.
- **cgo'yu opsiyonel tutmak:** libpcap gerektiren canlı yakalama `pcap` build tag'inin arkasında; varsayılan derleme her platformda çalışır ve paket ayrıştırma testleri libpcap olmadan koşar. SQLite için de saf Go sürücüsü seçildi.
- **Hot-reload yalnızca durumsuz yerde:** İmza kuralları anında yenilenir; korelasyon motoru ise canlı bir bellek içi tampon tuttuğu için kurallar yalnızca yeniden başlatmada değişir.
- **Anomali baseline'ını korumak:** EWMA baseline'ı her pakette değil belirli aralıklarla güncellenir ve ısınma süresince alarm üretilmez; böylece ani bir patlama "normal" olarak öğrenilmeden yakalanır.
- **Bağımlılık eklemeden metrik:** `/metrics` tam bir Prometheus istemci kütüphanesi yerine elle yazılmış birkaç gauge/counter ile sunulur.

## Durum ve yol haritası

Faz 0–10 tamamlandı. Geliştirme planı ve faz faz görev listeleri için [`md/`](md/) klasörüne bakın; başlangıç noktası [`md/00-ROADMAP.md`](md/00-ROADMAP.md). Paneldeki **Settings** sayfası henüz yalnızca bir iskelettir.

---

Bu proje, Arjeta'daki Go stajı (Temmuz 2026) kapsamında geliştirilmiştir.
