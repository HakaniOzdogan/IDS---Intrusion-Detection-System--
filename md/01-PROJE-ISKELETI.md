# Faz 0 — Proje İskeleti & Ortak Standartlar

**Durum:** ✅ Tamamlandı
**Bağımlılık:** Yok (ilk faz)

## Amaç

Tüm modüllerin üzerine inşa edileceği ortak temeli kurmak: klasör yapısı, modül sistemi,
linting/format standartları, CI iskeleti. Bu faz atlanırsa sonraki fazlarda tutarsız kod
stili ve tekrarlanan altyapı sorunları çıkar.

## Yapılacaklar

- [ ] `go.mod` ile modül başlatma (`go mod init <repo-yolu>`)
- [ ] Klasör yapısını kurma:
  ```
  /cmd
    /idsd          → ana servis binary'si (main.go)
    /idsctl         → CLI kontrol aracı (opsiyonel)
  /internal
    /core           → Event modeli, ortak interface'ler
    /nids           → Ağ izleme modülü
    /hids           → Host izleme modülü
    /detection      → Tespit motoru
    /correlation    → Korelasyon motoru
    /alerting       → Bildirim katmanı
    /storage        → Depolama katmanı
    /config         → Config yükleme/doğrulama
  /web
    /frontend       → Panel (React/HTML)
  /configs           → Örnek config dosyaları (yaml)
  /scripts           → Yardımcı scriptler (test verisi üretme vb.)
  /docs               → Bu MD dosyaları
  /test
    /integration    → Uçtan uca testler
  ```
- [ ] `.gitignore` (binary, `.env`, `node_modules`, `*.db` vb.)
- [ ] Lint yapılandırması: `.golangci.yml` (en az `govet`, `staticcheck`, `errcheck`,
      `gosimple`, `unused` aktif)
- [ ] `Makefile` veya `justfile` ile standart komutlar: `make build`, `make test`,
      `make lint`, `make run`
- [ ] Temel `README.md` (proje amacı, kurulum, çalıştırma talimatı — ileride güncellenecek)
- [ ] Git repo başlatma, ilk commit, `main` branch koruması (opsiyonel: branch protection)
- [ ] CI iskeleti (GitHub Actions): her push'ta `build + vet + test` çalıştıran basit workflow

## Neden Bu Yapı?

- `/internal` kullanmak, bu paketlerin proje dışından import edilmesini Go tarafında
  derleme zamanında engeller — dış bağımlılık sızıntısını önler.
- `/cmd` altında ayrı binary klasörleri, ileride birden fazla çalıştırılabilir araç
  (servis + CLI) eklemeyi kolaylaştırır.
- Modül bazlı klasörleme (`nids`, `hids`, `detection`...) mimaride konuşulan katmanlarla
  birebir örtüşür — kod ile dokümantasyon arasında zihinsel eşleme kurar.

## Test Kriterleri

- `go build ./...` boş projede bile hatasız derlenmeli (iskelet + placeholder dosyalarla).
- `make lint` çalışıyor ve temiz geçiyor olmalı.
- CI workflow'u bir dummy commit ile tetiklenip yeşil (başarılı) dönmeli.

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Build durumu | Hatasız |
| Lint hataları | 0 |
| CI pipeline durumu | Yeşil |
| README eksiksizliği | Kurulum adımları çalışır durumda test edilmiş olmalı |

## Commit Checklist

- [ ] `chore: proje iskeleti oluşturuldu`
- [ ] `chore: lint ve CI yapılandırması eklendi`
- [ ] `docs: README ilk sürüm`
