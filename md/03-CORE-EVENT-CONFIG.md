# Faz 2 — Çekirdek Event Modeli & Config Sistemi

**Durum:** ⬜ Başlanmadı
**Bağımlılık:** Faz 0 (Faz 1 ile paralel de yürütülebilir)

## Amaç

Tüm modüllerin (NIDS, HIDS, Detection, Correlation, Alerting, Storage) ortak konuştuğu
"dil"i kurmak: standart Event yapısı, temel interface'ler (`Detector`, `Parser`,
`Notifier`), ve merkezi config yönetimi. Bu faz olmadan modüller birbirinden bağımsız,
uyumsuz veri yapılarıyla gelişir ve entegrasyonda büyük yeniden yazım gerekir.

## Yapılacaklar

### 2.1 — Event Modeli (`internal/core`)
- [ ] `Event` struct tanımı: `ID`, `Timestamp`, `Source` (nids/hids), `Type`,
      `Severity`, `SourceIP`, `DestIP`, `Metadata map[string]any`
- [ ] `Alert` struct tanımı: birden fazla `Event`'i referans alan, `Score`, `RuleID`,
      `CorrelationID` içeren yapı
- [ ] JSON (de)serialization testleri

### 2.2 — Ortak Interface'ler
- [ ] `Parser` interface: `Parse(raw []byte) (Event, error)`
- [ ] `Detector` interface: `Detect(e Event) ([]Alert, error)`
- [ ] `Notifier` interface: `Notify(a Alert) error`
- [ ] `Storer` interface: `Save(e Event) error`, `Query(filter) ([]Event, error)`

### 2.3 — Config Sistemi
- [ ] YAML config şeması tasarımı (`configs/config.yaml`): sensör ayarları, aktif
      modüller, eşik değerleri, alert kanalları
- [ ] `viper` (veya benzeri) ile config yükleme + doğrulama (validation)
- [ ] Ortam değişkeni override desteği (örn. `IDS_LOG_LEVEL`)
- [ ] Config hot-reload desteği (opsiyonel, ileri seviye — dosya değiştiğinde
      yeniden yüklenmesi)

### 2.4 — Logging Altyapısı
- [ ] Yapılandırılmış logging (`slog` — Go standart kütüphanesi) kurulumu
- [ ] Log seviyeleri (debug/info/warn/error) config'den kontrol edilebilir olmalı

### 2.5 — Event Bus / Channel Altyapısı
- [ ] Modüller arası event akışını taşıyacak temel channel/pub-sub mekanizması
      (basit başlangıç: buffered channel + fan-out fonksiyonu)

## Neden Bu Katman Kritik?

- Bu faz, projenin "ortak sözlüğü"dür. NIDS'in ürettiği veri ile HIDS'in ürettiği veri
  farklı formatlarda olursa, Correlation motoru ikisini birlikte değerlendiremez.
- Interface'lerin en baştan tanımlanması, modüllerin birbirinden **bağımsız**
  geliştirilebilmesini sağlar — örn. Detection Engine, NIDS henüz bitmeden bile
  sahte (mock) bir `Parser` implementasyonuyla test edilebilir.
- Config'in koddan ayrılması, davranışın (eşik değerleri, aktif modüller) yeniden derleme
  gerektirmeden değiştirilebilmesini sağlar.

## Test Kriterleri

- [ ] `Event` ve `Alert` struct'ları için JSON marshal/unmarshal round-trip testi
- [ ] Geçersiz config dosyası verildiğinde anlamlı hata mesajıyla başarısız olma
- [ ] Config validation: eksik zorunlu alan, yanlış tip gibi durumlar yakalanmalı
- [ ] Mock `Parser`/`Detector`/`Notifier` implementasyonlarıyla interface'lerin uçtan
      uca akışı test edilmeli (örnek: mock event → mock detector → mock alert → mock
      notifier zinciri çalışmalı)

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Unit test coverage (`internal/core`) | ≥ %85 |
| Config validation hata mesajı netliği | Her hata alan adı + beklenen tip içermeli |
| Interface stabilitesi | Bu fazdan sonra sık değişmemeli (breaking change min.) |
| Benchmark: Event serialization | < 1µs/op (JSON, basit event için referans) |

## Commit Checklist

- [ ] `feat(core): Event ve Alert veri modelleri`
- [ ] `feat(core): temel Parser/Detector/Notifier/Storer interface'leri`
- [ ] `feat(config): YAML config yükleme ve doğrulama`
- [ ] `feat(core): yapılandırılmış logging altyapısı`
- [ ] `test(core): event serialization ve config validation testleri`
