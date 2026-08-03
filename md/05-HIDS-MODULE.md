# Faz 4 — HIDS Modülü (Host Tabanlı İzleme)

**Durum:** ✅ Tamamlandı (henüz idsd main.go'ya bağlanmadı — Faz 5/9'da ele alınacak)
**Bağımlılık:** Faz 2 (Faz 3 ile paralel yürütülebilir)

## Amaç

Sunucu üzerindeki log dosyalarını ve kritik dosya değişikliklerini izleyip standart
`Event` modeline dönüştürmek.

## Yapılacaklar

### 4.1 — Log İzleme (Log Tailing)
- [ ] `fsnotify`/`tail` ile izlenecek log dosyalarının config'den okunması (örn.
      `/var/log/auth.log`, uygulama logları)
- [ ] Log rotasyonu (logrotate) senaryosunun doğru ele alınması (dosya yeniden
      açıldığında offset kaybı olmamalı)
- [ ] Syslog formatı (RFC 3164/5424) parser'ı

### 4.2 — Dosya Bütünlüğü İzleme (FIM)
- [ ] İzlenecek kritik dosya/dizin listesi config'den okunması
- [ ] SHA-256 hash hesaplama ve önceki hash ile karşılaştırma
- [ ] Değişiklik türünün ayırt edilmesi: içerik değişikliği, izin değişikliği,
      sahiplik değişikliği, silme/yeniden adlandırma
- [ ] Hash veritabanının (baseline) ilk kurulumda oluşturulması

### 4.3 — Kimlik Doğrulama Log Analizi
- [ ] SSH başarısız giriş denemelerinin tespiti (parse + sayaç)
- [ ] Aynı IP'den kısa sürede çoklu başarısız deneme paterni (brute-force ön hazırlığı
      — asıl tespit mantığı Faz 5'te)

### 4.4 — Event Dönüşümü
- [ ] Log/FIM verisinin `core.Event` modeline map edilmesi, timestamp normalizasyonu

## Neden Bu Sıra?

- Log rotasyonu senaryosu erken test edilmezse, üretimde günlerce sessizce veri
  kaybı yaşanabilir (dosya inode değiştiğinde eski dosyayı izlemeye devam etme hatası
  klasik bir tuzaktır).
- FIM baseline'ının ilk kurulumda doğru oluşturulması kritik — yanlış baseline, her
  normal değişikliği "saldırı" olarak işaretler (false-positive patlaması).

## Test Kriterleri

- [ ] Test log dosyasına satır eklendiğinde event'in yakalandığı doğrulanmalı
- [ ] Log rotasyon senaryosu simüle edilip (dosya taşı + yeni dosya oluştur) veri
      kaybı olmadığı doğrulanmalı
- [ ] Test dosyasında içerik/izin değişikliği yapıldığında FIM event'i üretildiği
      doğrulanmalı
- [ ] Panelde HIDS event'lerinin NIDS event'leriyle aynı akışta (Live Feed) göründüğü
      teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Log rotasyonda veri kaybı | 0 satır |
| FIM tespit gecikmesi | < 2sn (event tetiklenmesinden alarm event'ine kadar) |
| Unit test coverage | ≥ %75 |
| False-positive (normal sistem güncellemesi vb.) | Baseline sonrası test ortamında 0 |

## Commit Checklist

- [ ] `feat(hids): log tailing ve rotasyon desteği`
- [ ] `feat(hids): syslog parser`
- [ ] `feat(hids): FIM (dosya bütünlük izleme) modülü`
- [ ] `feat(hids): ssh başarısız giriş tespiti`
- [ ] `test(hids): log rotasyon ve FIM testleri`
- [ ] `feat(hids): panel ile canlı entegrasyon doğrulandı`
