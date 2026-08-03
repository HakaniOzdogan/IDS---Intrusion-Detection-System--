# Faz 8 — Storage / Kalıcı Depolama

**Durum:** ✅ Tamamlandı (henüz idsd main.go'ya bağlanmadı — Faz 9'da ele alınacak; retention scheduler kurulumu da orada)
**Bağımlılık:** Faz 2 (diğer modüllerle paralel yürütülebilir)

## Amaç

Event ve Alert verilerini kalıcı hale getirmek; adli analiz (forensics) ve correlation
motorunun geçmişe dönük sorgularını desteklemek.

## Yapılacaklar

### 8.1 — Depolama Motoru Seçimi ve Kurulumu
- [ ] Başlangıç için embedded DB (SQLite veya BoltDB) — over-engineering'den kaçınma
- [ ] Şema tasarımı: `events` tablosu, `alerts` tablosu, indeksler (özellikle
      `timestamp`, `source_ip` üzerinde)
- [ ] `Storer` interface implementasyonu (Faz 2'de tanımlanan)

### 8.2 — Yazma Performansı
- [ ] Batch insert desteği (tek tek yazmak yerine belirli aralıklarla toplu yazma)
- [ ] Write-ahead log / append-only yaklaşımının değerlendirilmesi (yüksek yazma
      yükünde)

### 8.3 — Sorgulama API'si
- [ ] Zaman aralığına göre filtreleme
- [ ] Kaynak IP / event tipi / severity bazlı filtreleme
- [ ] Sayfalama (pagination) — panel geçmiş veri görünümü için

### 8.4 — Veri Saklama Politikası (Retention)
- [ ] Eski verinin otomatik temizlenmesi/arşivlenmesi (config'den gün sayısı ayarı)
- [ ] Disk doluluk kontrolü ve uyarı mekanizması

### 8.5 — Ölçeklenme Notu (İleri Aşama, Şimdilik Sadece Dokümante Edilir)
- [ ] Trafik hacmi arttığında Elasticsearch/ClickHouse gibi bir dış sisteme geçiş
      planı (bu fazda implement edilmez, sadece mimari not olarak bırakılır)

## Neden Bu Yaklaşım?

- Baştan dağıtık bir sisteme (Elasticsearch cluster) gitmek, projenin bu aşamasında
  gereksiz operasyonel karmaşıklık katar — embedded DB ile başlamak, "yeterince iyi"
  bir çözümle hızlı ilerlemeyi sağlar.
- Batch insert, disk I/O'yu azaltarak yüksek event hacminde performansı ciddi ölçüde
  artırır — tek tek yazma yüksek trafikte darboğaz oluşturur.
- Retention politikası olmadan disk zamanla dolar ve sistem beklenmedik şekilde
  çökebilir — bu erken düşünülmesi gereken bir operasyonel risktir.

## Test Kriterleri

- [ ] Yazılan event'in doğru şekilde sorgulanabildiği (round-trip) test edilmeli
- [ ] Yük testi: yüksek hacimli event yazımında (örn. 1000 event/sn) performans
      ölçülmeli
- [ ] Zaman aralığı filtreleme sorgularının doğru sonuç döndürdüğü doğrulanmalı
- [ ] Retention politikasının eski veriyi doğru şekilde temizlediği test edilmeli
- [ ] Panelde geçmiş veri sorgulama (örn. "son 24 saat") özelliğinin çalıştığı teyit
      edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Yazma throughput | ≥ 1000 event/sn (embedded DB, batch insert ile) |
| Sorgu gecikmesi (indeksli, son 24 saat) | < 200ms |
| Veri kaybı (crash senaryosunda) | Yok (WAL/journal aktif) |
| Unit test coverage | ≥ %75 |

## Commit Checklist

- [ ] `feat(storage): embedded db kurulumu ve şema tasarımı`
- [ ] `feat(storage): Storer interface implementasyonu`
- [ ] `feat(storage): batch insert ve yazma optimizasyonu`
- [ ] `feat(storage): zaman/ip/severity bazlı sorgulama api'si`
- [ ] `feat(storage): retention politikası`
- [ ] `test(storage): yük testi ve sorgu doğruluk testleri`
- [ ] `feat(storage): panel geçmiş veri görünümü entegrasyonu doğrulandı`
