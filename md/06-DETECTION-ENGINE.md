# Faz 5 — Tespit Motoru (Detection Engine)

**Durum:** ✅ Tamamlandı (henüz idsd main.go'ya bağlanmadı — Faz 9'da uçtan uca entegrasyonla ele alınacak)
**Bağımlılık:** Faz 3, Faz 4

## Amaç

NIDS ve HIDS'ten gelen `Event` akışını, imza tabanlı kurallarla ve istatistiksel
anomali analiziyle değerlendirip `Alert` üretmek.

## Yapılacaklar

### 5.1 — İmza Tabanlı Tespit
- [ ] Kural şeması tasarımı (YAML/JSON: protokol, port, yön, pattern, severity)
- [ ] Kural yükleme/parse mekanizması (dosyadan, hot-reload destekli)
- [ ] Pattern matching motoru (başlangıç: basit `bytes.Contains`; ölçek gerekirse
      Aho-Corasick'e geçiş)
- [ ] Kural değerlendirme sıralamasının optimize edilmesi (ucuz filtreler önce —
      port/protokol kontrolü, pahalı pattern matching en son)

### 5.2 — Anomali Tabanlı Tespit
- [ ] Baseline çıkarma mekanizması (IP başına ortalama paket/saniye, port dağılımı vb.)
- [ ] Z-score tabanlı sapma tespiti
- [ ] Sliding window sayaçları (örn. port tarama: X saniyede Y farklı port)
- [ ] EWMA ile baseline'ın zamanla güncellenmesi

### 5.3 — Detector Interface Implementasyonları
- [ ] `SignatureDetector` ve `AnomalyDetector` olarak `core.Detector` interface'inin
      implementasyonu
- [ ] Her ikisinin paralel çalışıp sonuçların birleştirilmesi

### 5.4 — Test Kural Seti
- [ ] Geliştirme/test amaçlı zararsız örnek kurallar (örn. belirli bir test string'ini
      arayan basit imzalar) — gerçek saldırı payload'ları değil, test doğrulaması
      içindir

## Neden Bu Yaklaşım?

- Kuralların dosyadan yüklenmesi, kod değişikliği gerektirmeden yeni tehdit
  tanımlarının eklenmesini sağlar — operasyonel çeviklik için şart.
- İmza + anomali paralel çalışması, birinin zayıf yönünü diğerinin kapatmasını sağlar
  (bkz. önceki mimari tartışması — sadece imza bilinmeyeni kaçırır, sadece anomali
  gürültülü olur).
- Ucuz filtrelerin önce çalıştırılması, yüksek trafik altında CPU kullanımını ciddi
  ölçüde azaltır.

## Test Kriterleri

- [ ] Test kuralına uyan sentetik event verildiğinde doğru `Alert` üretildiği
      doğrulanmalı (unit test)
- [ ] Kurala uymayan event'lerde alarm ÜRETİLMEMELİ (false-positive testi)
- [ ] Anomali motorunda, baseline'ı aşan sentetik trafik enjekte edilip Z-score
      alarmının tetiklendiği doğrulanmalı
- [ ] Yük testi: yüksek event hacminde tespit gecikmesi ölçülmeli
- [ ] Panelde üretilen alarmların Alerts sayfasında göründüğü teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| İmza tespit gecikmesi (event → alert) | < 50ms |
| Anomali tespit false-positive oranı (test ortamı) | Belirlenen eşiğe göre < %5 |
| Unit test coverage | ≥ %80 (kural motoru), ≥ %70 (anomali motoru) |
| Kural hot-reload süresi | < 1sn, servis kesintisiz |

## Commit Checklist

- [ ] `feat(detection): kural şeması ve yükleme mekanizması`
- [ ] `feat(detection): imza tabanlı pattern matching motoru`
- [ ] `feat(detection): baseline ve z-score anomali tespiti`
- [ ] `feat(detection): sliding window port tarama tespiti`
- [ ] `test(detection): imza ve anomali motoru unit testleri`
- [ ] `feat(detection): panel Alerts sayfası ile entegrasyon doğrulandı`
