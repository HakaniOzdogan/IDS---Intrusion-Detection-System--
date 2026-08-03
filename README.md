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
/deploy               → systemd unit vb. dağıtım dosyaları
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

## Dağıtım (Deployment)

### Docker

```bash
docker build -t go-ids .
docker run -d --name go-ids \
  -p 8090:8090 \
  -v $(pwd)/configs/config.prod.yaml:/app/configs/config.yaml:ro \
  -v go-ids-data:/app/data \
  go-ids
```

İmaj `gcr.io/distroless/static-debian12:nonroot` üzerine kurulu (root değil,
kabuksuz), `CGO_ENABLED=0` statik binary ile ~24MB. Canlı paket yakalama
(NIDS) `-tags pcap` ile ayrıca derlenmesi gereken bir özellik olduğundan bu
imajda dahil değildir — bkz. [`md/04-NIDS-MODULE.md`](md/04-NIDS-MODULE.md).

Sağlık kontrolü: `GET /healthz` (liveness), `GET /readyz` (readiness —
storage erişilebilirliğini kontrol eder), `GET /metrics` (Prometheus text
format).

### systemd

[`deploy/idsd.service`](deploy/idsd.service) örnek unit dosyası: root
olmayan bir kullanıcıyla, `CAP_NET_RAW`/`CAP_NET_ADMIN` dışında hiçbir
ayrıcalık olmadan, `ProtectSystem=strict` vb. sandbox ayarlarıyla çalışır.

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin idsd
sudo mkdir -p /opt/go-ids /etc/go-ids /var/lib/go-ids
sudo cp idsd /opt/go-ids/
sudo cp configs/config.prod.yaml /etc/go-ids/config.yaml
sudo chown -R idsd:idsd /var/lib/go-ids
sudo cp deploy/idsd.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now idsd
```

### Secrets

`configs/config.prod.yaml` düz metin secret içermez. Webhook URL'si gibi
hassas değerler `IDS_` önekli ortam değişkenleriyle veya deploy aracınızın
render adımıyla enjekte edilmeli (bkz. `internal/config/load.go`).

## Durum

Faz 0-10 tamamlandı. Fazların detaylı durumu için `md/` klasöründeki ilgili
dosyalara bakın.
