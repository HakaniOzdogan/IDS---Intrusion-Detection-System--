# Faz 6 — Correlation & Scoring Motoru

**Durum:** ✅ Tamamlandı — Faz 9'da idsd main.go'ya bağlandı (varsayılan zincirler
cmd/idsd/wiring.go'da; dosyadan yükleme henüz yok, ileride eklenebilir)
**Bağımlılık:** Faz 5

## Amaç

Farklı kaynaklardan (NIDS + HIDS, imza + anomali) gelen tekil alarmları zaman ve
bağlam bazında ilişkilendirip, gerçek saldırı zincirlerini yansıtan skorlu,
önceliklendirilmiş alarmlar üretmek.

## Yapılacaklar

### 6.1 — Event/Alert Buffer & Sliding Window
- [ ] Kaynak IP/kullanıcı bazlı gruplama yapısı (`map[string][]Event` + zaman
      damgası)
- [ ] Pencere dışına çıkan (expire olan) kayıtların temizlenmesi (min-heap veya
      zaman sıralı deque ile verimli temizlik)

### 6.2 — Korelasyon Kuralları
- [ ] Basit zincir kuralları: "A tipi olay + X saniye içinde B tipi olay = C alarmı"
- [ ] Kural tanımlarının config/dosyadan okunması (kod değişikliği gerektirmeden yeni
      korelasyon senaryosu eklenebilmeli)
- [ ] Örnek senaryolar: port taraması → başarısız SSH denemeleri → FIM değişikliği
      zinciri

### 6.3 — Skorlama
- [ ] Ağırlıklı toplam skorlama modeli (her tespit türüne ağırlık atanması, config'den
      ayarlanabilir)
- [ ] Skor eşiğine göre severity seviyesi belirleme (low/medium/high/critical)

### 6.4 — Correlation Interface
- [ ] `CorrelationEngine` yapısının `core.Alert` listesi üretmesi, ilgili event ID'lerini
      referans olarak taşıması (izlenebilirlik için)

## Neden Bu Katman Kritik?

- Bu katman olmadan operatör, aralarında bağlantı olan onlarca tekil alarmı ayrı ayrı
  değerlendirmek zorunda kalır — asıl "saldırı hikayesini" görme gücü burada oluşur.
- Skorlama, operatörün hangi alarma önce bakması gerektiğine karar vermesini sağlar;
  skorsuz bir sistemde her alarm eşit önemde görünür ve alert fatigue oluşur.

## Test Kriterleri

- [ ] Sentetik olarak zincirleme event üretilip (örn. port tarama + başarısız SSH)
      beklenen korelasyon alarmının oluştuğu doğrulanmalı
- [ ] Pencere dışına çıkan event'lerin korelasyona dahil EDİLMEDİĞİ doğrulanmalı
- [ ] Skorlama ağırlıkları değiştirildiğinde severity seviyesinin doğru güncellendiği
      test edilmeli
- [ ] Panelde korelasyonla oluşan alarmın, hangi tekil event'lerden oluştuğunun detay
      görünümünde görüldüğü teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Korelasyon gecikmesi (son event → alarm) | < 500ms |
| Bellek kullanımı (sliding window, yüksek event hacminde) | Sınırlı ve öngörülebilir (config'de üst limit) |
| Unit test coverage | ≥ %80 |
| Skorlama tutarlılığı | Aynı senaryo tekrar edildiğinde aynı skor üretilmeli (deterministik) |

## Commit Checklist

- [ ] `feat(correlation): sliding window event buffer`
- [ ] `feat(correlation): zincir tabanlı korelasyon kuralları`
- [ ] `feat(correlation): ağırlıklı skorlama modeli`
- [ ] `test(correlation): zincir senaryo ve pencere sınır testleri`
- [ ] `feat(correlation): panel alarm detay görünümü ile entegrasyon doğrulandı`
