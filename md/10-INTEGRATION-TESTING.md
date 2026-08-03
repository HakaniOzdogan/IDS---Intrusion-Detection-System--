# Faz 9 — Entegrasyon Testleri & Uçtan Uca Doğrulama

**Durum:** ✅ Tamamlandı (4/4 senaryo + goroutine-leak/yük testi; NIDS canlı
yakalama hâlâ -tags pcap gerektirdiği için senaryolarda gerçek arayüz yerine
nids.Sensor.Submit ile sentetik paket kullanıldı — bkz. md/04-NIDS-MODULE.md)
**Bağımlılık:** Tüm önceki fazlar (0-8)

## Amaç

Tüm modüllerin birlikte, gerçek (veya gerçekçi sentetik) veriyle uçtan uca doğru
çalıştığını kanıtlamak. Bu faza kadar her modül izole test edilmişti; burada
"bütün sistem" test edilir.

## Yapılacaklar

### 9.1 — Uçtan Uca Senaryo Testleri
- [ ] Senaryo 1: Port taraması → NIDS tespit → Correlation → Alert → Panel + Webhook
      bildirimi zincirinin tamamının uçtan uca doğrulanması
- [ ] Senaryo 2: SSH brute-force → HIDS tespit → Correlation → Alert zincirinin
      doğrulanması
- [ ] Senaryo 3: Kritik dosya değişikliği (FIM) → Alert → Storage'a yazılma → Panelde
      geçmiş sorguda görünme
- [ ] Senaryo 4: Karma saldırı (NIDS + HIDS event'lerinin birlikte korelasyona girdiği
      çok adımlı senaryo)

### 9.2 — Yük ve Dayanıklılık Testleri
- [ ] Sürekli orta-yüksek trafik altında (örn. 30 dakika) sistem kararlılığı
      (memory leak, goroutine leak kontrolü — `pprof` ile)
- [ ] Bir modülün (örn. Storage) geçici olarak yanıt vermemesi durumunda diğer
      modüllerin (NIDS/HIDS) çökmeden devam ettiğinin doğrulanması (graceful
      degradation)
- [ ] Servis yeniden başlatıldığında (restart) state kaybı olup olmadığının
      değerlendirilmesi

### 9.3 — False Positive / False Negative Değerlendirmesi
- [ ] Bilinen zararsız trafik profiliyle false-positive oranı ölçümü
- [ ] Bilinen (test amaçlı, zararsız) saldırı simülasyonlarıyla false-negative
      oranı ölçümü

### 9.4 — Panel Uçtan Uca Doğrulama
- [ ] Dashboard'daki tüm metriklerin gerçek veriyle doğru güncellendiği
- [ ] Live Feed'in gecikme olmadan aktığı
- [ ] Alerts sayfasında korelasyon detaylarının doğru göründüğü

## Neden Bu Faz Ayrı Tutulmalı?

- Birim testleri her modülün "kendi içinde doğru" çalıştığını kanıtlar ama modüller
  arası entegrasyon hatalarını (örn. yanlış channel boyutu, deadlock, veri şeması
  uyuşmazlığı) yakalayamaz — bu yalnızca gerçek uçtan uca testlerle görülür.
- Yük ve dayanıklılık testleri, geliştirme ortamında fark edilmeyen ama üretimde ciddi
  sorunlara yol açabilecek (memory leak, goroutine leak) durumları erken yakalar.

## Test Kriterleri

- [ ] Tüm 4 senaryo otomatik entegrasyon testi olarak yazılmış ve CI'da çalışıyor
      olmalı
- [ ] 30 dakikalık yük testinde bellek kullanımı stabil olmalı (sürekli artış = leak
      belirtisi)
- [ ] Hiçbir senaryoda panic/crash yaşanmamalı

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Uçtan uca senaryo başarı oranı | %100 (4/4 senaryo) |
| False-positive oranı (test trafiği) | Belirlenen hedefe göre (örn. < %5) |
| False-negative oranı (test saldırı seti) | Belirlenen hedefe göre (örn. < %10) |
| Memory/goroutine leak | Yok (pprof ile doğrulanmış) |
| Servis restart sonrası veri bütünlüğü | Kayıp yok |

## Commit Checklist

- [ ] `test(integration): port tarama uçtan uca senaryosu`
- [ ] `test(integration): ssh brute-force uçtan uca senaryosu`
- [ ] `test(integration): fim uçtan uca senaryosu`
- [ ] `test(integration): karma saldırı senaryosu`
- [ ] `test(integration): yük ve dayanıklılık testleri`
- [ ] `docs: false-positive/negative değerlendirme raporu`
