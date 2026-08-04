# Go IDS

Go ile yazılan, ağ (NIDS) ve host (HIDS) tabanlı saldırı tespit sistemi. İmza ve
anomali tabanlı tespit motorlarını, korelasyon/skorlama katmanını ve canlı bir
panel üzerinden izlemeyi hedefler.

Geliştirme planı ve faz faz görev listeleri için [`md/`](md/) klasörüne bakın —
başlangıç noktası [`md/00-ROADMAP.md`](md/00-ROADMAP.md).

## Mimari (özet)

```
NIDS/HIDS (veri toplama) → Detection Engine (imza + anomali)
  → Correlation Engine (skorlama) → Alerting (bildirim) → Storage (kalıcı kayıt)
```

Tüm modüller `internal/core` altında tanımlı ortak `Event`/`Alert` modelini ve
`Parser`/`Detector`/`Notifier`/`Storer` arayüzlerini kullanır.

## Klasör Yapısı

```
/cmd/idsd         → ana servis binary'si
/cmd/idsctl       → CLI kontrol aracı (opsiyonel)
/internal/core        → Event modeli, ortak interface'ler
/internal/nids        → Ağ izleme modülü
/internal/hids        → Host izleme modülü
/internal/detection   → Tespit motoru
/internal/correlation → Korelasyon motoru
/internal/alerting    → Bildirim katmanı
/internal/storage     → Depolama katmanı
/internal/config      → Config yükleme/doğrulama
/web/frontend         → Panel (Vue)
/configs              → Örnek config dosyaları
/scripts              → Yardımcı scriptler
/test/integration     → Uçtan uca testler
```

## Gereksinimler

- Go 1.26+
- (Faz 1+) Node.js — panel için
- (Faz 3+) libpcap/Npcap — paket yakalama için

## Kurulum ve Çalıştırma

```bash
git clone <repo-url>
cd Go_Ids
go mod tidy
make build
make run
```

## Geliştirme Komutları

```bash
make build   # go build ./...
make vet     # go vet ./...
make lint    # golangci-lint run
make test    # go test ./... -v
make run     # go run ./cmd/idsd
```

Sağlık kontrolü uç noktaları (izlemek isterseniz): `GET /healthz` (liveness),
`GET /readyz` (readiness — storage erişilebilirliğini kontrol eder),
`GET /metrics` (Prometheus text format).

## Durum

Faz 0-10 tamamlandı. Fazların detaylı durumu için `md/` klasöründeki ilgili
dosyalara bakın.
