# Faz 3 — NIDS Modülü (Ağ Trafiği İzleme)

**Durum:** ✅ Tamamlandı (parse/metrics/sensor her yerde derlenir; canlı yakalama
`-tags pcap` ile, henüz idsd main.go'ya bağlanmadı — bu Faz 5/9'da ele alınacak)
**Bağımlılık:** Faz 2

## Amaç

Ağ arayüzünden ham paketleri yakalayıp, standart `Event` modeline dönüştürüp çekirdek
event akışına aktarmak.

## Yapılacaklar

### 3.1 — Paket Yakalama Katmanı
- [ ] `gopacket` + `libpcap` (veya AF_PACKET) ile arayüz üzerinden canlı yakalama
- [ ] Promiscuous mode ayarı, arayüz seçimi config'den okunmalı
- [ ] Buffered channel ile üretici-tüketici (producer-consumer) akışı kurma
- [ ] Paket kaybı (drop) sayaçlarının izlenmesi (metrik olarak dışa açılmalı)

### 3.2 — Protokol Ayrıştırma
- [ ] Ethernet → IP → TCP/UDP/ICMP katmanlarının ayrıştırılması
- [ ] Temel uygulama katmanı ayrıştırma: DNS, HTTP (en azından header/method seviyesi)
- [ ] Malformed/bozuk paketlerin izole edilip ayrı sayaçla loglanması (sistemi
      çökertmeden)

### 3.3 — Event Dönüşümü
- [ ] Ayrıştırılmış paket verisinin `core.Event` modeline map edilmesi
- [ ] Gereksiz/aşırı büyük payload'ların kırpılması (metadata boyut sınırı)

### 3.4 — Temel Ağ Metrikleri (Anomali motoru için ön hazırlık)
- [ ] IP başına paket/saniye sayacı
- [ ] Port bazlı bağlantı sayacı (port tarama tespiti için altyapı)

## Neden Bu Sıra?

- Önce ham yakalama + temel ayrıştırma sağlamlaştırılmalı (paket kaybı olmadan
  çalıştığı kanıtlanmalı) — bunun üzerine kurulacak her şey (tespit, korelasyon) bu
  temelin güvenilirliğine bağımlı.
- Malformed paket izolasyonu erken ele alınmazsa, ileride tek bir bozuk paket tüm
  servisi çökertebilir (panic → tüm sistem down).

## Test Kriterleri

- [ ] Bilinen bir pcap dosyası (test fixture) ile ayrıştırma sonuçları elle doğrulanmış
      beklenen değerlerle karşılaştırılmalı (unit test)
- [ ] Yapay olarak bozuk/kısa paket verildiğinde panic OLMAMALI, hata olarak
      yakalanmalı
- [ ] Yük testi: sentetik trafik (örn. `tcpreplay` ile) altında paket kaybı oranı
      ölçülmeli
- [ ] Panelde (Frontend Faz 1'de kurulan Live Feed) gerçek yakalanan paketlerin
      Event olarak göründüğü gözle teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Paket kaybı oranı (orta yük, örn. 1000 pps) | < %0.1 |
| Malformed paket nedeniyle çökme | 0 vaka |
| Unit test coverage | ≥ %75 |
| CPU kullanımı (boşta, sadece dinleme) | Makul seviyede (referans: tek çekirdek %5 altı) |
| Panelde canlı görünürlük | Yakalanan paket 1sn içinde panelde görünmeli |

## Commit Checklist

- [ ] `feat(nids): temel paket yakalama (gopacket/libpcap)`
- [ ] `feat(nids): ethernet/ip/tcp/udp protokol ayrıştırma`
- [ ] `feat(nids): event modeline dönüşüm`
- [ ] `fix(nids): malformed paket izolasyonu (panic-safe parsing)`
- [ ] `test(nids): pcap fixture testleri`
- [ ] `feat(nids): panel ile canlı entegrasyon doğrulandı`
