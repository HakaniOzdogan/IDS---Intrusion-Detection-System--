# Faz 10 — Deployment & CI/CD

**Durum:** ⚠️ Kısmi — gözlemlenebilirlik uç noktaları (`/healthz`, `/readyz`,
`/metrics`) uygulandı ve test edildi. Docker imajı, systemd unit ve prod
config bir noktada eklenip Docker build+run ile doğrulanmıştı, ancak bu proje
gerçekten bir sunucuya dağıtılmayacağı için kullanıcı isteğiyle kaldırıldı
(Dockerfile, deploy/, configs/config.prod.yaml, CI'daki docker-build job'ı).
Branch protection ve registry push zaten bu ortamdan yapılamayan GitHub repo
ayarlarıydı.
**Bağımlılık:** Faz 9

## Amaç

Sistemi tekrarlanabilir, güvenilir şekilde dağıtılabilir hale getirmek ve sürekli
entegrasyon/dağıtım hattını olgunlaştırmak.

## Yapılacaklar

### 10.1 — Paketleme
- [ ] Go binary'sinin çoklu platform için derlenmesi (Linux amd64/arm64 öncelikli)
- [ ] Dockerfile (multi-stage build — küçük final image)
- [ ] Frontend build çıktısının binary/image içine gömülmesi veya ayrı servis olarak
      sunulması kararının netleştirilmesi

### 10.2 — Yapılandırma Yönetimi (Üretim)
- [ ] Üretim config örneği (`configs/config.prod.yaml`)
- [ ] Secrets yönetimi (webhook URL, DB credentials vb.) — düz metin config'e
      YAZILMAMALI, ortam değişkeni veya secret manager kullanılmalı

### 10.3 — CI/CD Pipeline Olgunlaştırma
- [ ] Build + test + lint aşamalarının her PR'da zorunlu kılınması (branch protection)
- [ ] Docker image build ve registry'e push aşaması
- [ ] (Opsiyonel) Otomatik deploy aşaması (staging ortamına)

### 10.4 — Gözlemlenebilirlik (Observability)
- [ ] Sağlık kontrolü endpoint'i (`/healthz`, `/readyz`)
- [ ] Prometheus metrik endpoint'i (paket işleme hızı, alarm sayısı, hata oranı vb.)
- [ ] Yapılandırılmış loglama üretim seviyesinde gözden geçirme (JSON log formatı)

### 10.5 — Çalıştırma Ayrıcalıkları (Privilege) Notu
- [ ] Paket yakalama genelde yükseltilmiş yetki (`CAP_NET_RAW` veya root) gerektirir —
      bu yetkinin **minimum gerekli düzeyde** verilmesi (systemd capability
      bounding, tam root yerine sadece gerekli capability)
- [ ] Servisin systemd unit dosyası ile çalıştırılması, sandbox ayarları
      (`ProtectSystem`, `NoNewPrivileges` vb.)

## Neden Bu Adımlar Önemli?

- IDS gibi ağ trafiğine erişen bir servis, dikkatsiz yetkilendirilirse kendisi bir
  saldırı yüzeyi haline gelebilir — bu yüzden minimum ayrıcalık prensibi burada özellikle
  önemli.
- Gözlemlenebilirlik olmadan, IDS'in kendisinin sağlıklı çalışıp çalışmadığını
  (örn. paket kaybediyor mu, bir modül duruyor mu) fark etmek zorlaşır — "kim IDS'i
  izliyor" sorusu operasyonel olarak kritik.

## Test Kriterleri

- [ ] Docker image'ın temiz bir ortamda build edilip çalıştığı doğrulanmalı
- [ ] Health check endpoint'lerinin doğru durum döndürdüğü test edilmeli
- [ ] Minimum yetkiyle (root olmadan, sadece gerekli capability ile) servisin
      çalıştığı doğrulanmalı
- [ ] CI pipeline'ın PR üzerinde tüm aşamaları (build/test/lint) doğru çalıştırdığı
      teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Docker image boyutu | Mümkün olduğunca küçük (multi-stage build ile) |
| Servis ayrıcalığı | Root değil, minimum capability |
| CI pipeline süresi | Makul (örn. < 10 dakika) |
| Health check yanıt süresi | < 50ms |
| Secrets'ın koda/config'e düz metin gömülmesi | 0 vaka |

## Commit Checklist

- [ ] `feat(deploy): dockerfile ve multi-stage build`
- [ ] `feat(deploy): healthz/readyz endpoint'leri`
- [ ] `feat(deploy): prometheus metrik endpoint'i`
- [ ] `feat(deploy): systemd unit dosyası ve capability kısıtlama`
- [ ] `ci: docker build ve registry push pipeline`
- [ ] `docs: üretim kurulum ve secrets yönetimi rehberi`
