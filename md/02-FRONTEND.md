# Faz 1 — Frontend / Panel (Dashboard)

**Durum:** ✅ Tamamlandı (mock veriyle; teknoloji: Vue 3 + Vite, Go backend)
**Bağımlılık:** Faz 0

## Amaç

Sistemin görsel iskeletini erken kurmak. Backend modülleri geliştikçe (NIDS, HIDS,
tespit motoru vb.) her birinin çıktısını bu panelde canlı olarak izleyip doğrulayabilmek
için önce panel var olmalı. Bu, "kör backend geliştirip sona bırakılan entegrasyon"
riskini ortadan kaldırır.

## Kapsam (Bu Fazda Ne Yapılmaz)

Bu fazda gerçek veri **yok** — sahte/mock veriyle panel iskeleti kurulur. Gerçek veri
akışı, ilgili backend modülü tamamlandıkça (Faz 3+) panele bağlanır.

## Yapılacaklar

### 1.1 — Panel İskeleti
- [ ] Teknoloji seçimi netleştirilecek (öneri: React + Vite, hafif ve hızlı; ya da
      basitlik isteniyorsa saf HTML/HTMX + Go template)
- [ ] Temel sayfa yapısı: `Dashboard`, `Alerts`, `Events (Live Feed)`, `Rules`, `Settings`
- [ ] Navigasyon / layout bileşeni
- [ ] Mock veri ile her sayfanın iskeletini doldurma

### 1.2 — Dashboard Sayfası
- [ ] Genel durum kartları: aktif sensör sayısı, son 24 saatteki alarm sayısı,
      severity dağılımı (grafik)
- [ ] Trafik özet grafiği (zaman serisi — mock veriyle)

### 1.3 — Live Event Feed
- [ ] Gerçek zamanlı akan olay listesi (ileride WebSocket/SSE ile bağlanacak, şimdilik
      mock interval ile simüle edilir)
- [ ] Filtreleme (kaynak IP, tip, severity)

### 1.4 — Alerts Sayfası
- [ ] Alarm listesi, detay görünümü (hangi event'lerden korelasyonla oluştu)
- [ ] Severity bazlı renk kodlama ve sıralama

### 1.5 — Rules / Config Sayfası
- [ ] Aktif imza/kural listesi görüntüleme (salt okunur başlangıç için yeterli)
- [ ] İleride: kural ekleme/düzenleme formu

### 1.6 — Backend Bağlantı Katmanı (API İskeleti)
- [ ] Go tarafında basit bir HTTP API iskeleti (`/api/events`, `/api/alerts`,
      `/api/status`) — şimdilik mock JSON dönebilir
- [ ] WebSocket veya SSE endpoint iskeleti (canlı veri için, içi boş/mock)

## Neden Bu Sıra ve Yaklaşım?

- Panel önce **mock veriyle** kurulursa, backend modülü bittiğinde tek yapılacak şey
  mock veri kaynağını gerçek API çağrısıyla değiştirmektir — UI mantığı zaten test
  edilmiş olur.
- API sözleşmesi (event JSON şeması) bu fazda netleşirse, backend modülleri bu şemaya
  göre geliştirilir — "önce şema, sonra implementasyon" prensibi entegrasyon
  sürtünmesini azaltır.
- SSE (Server-Sent Events), tek yönlü canlı veri akışı için WebSocket'ten daha basittir
  ve bu projede (sunucudan panele tek yönlü event akışı) genelde yeterlidir — gereksiz
  karmaşıklıktan kaçınmak için önerilir.

## Test Kriterleri

- [ ] Panel tarayıcıda hatasız açılıyor, konsol hatası yok
- [ ] Tüm sayfalar arası navigasyon çalışıyor
- [ ] Mock veri ile tüm bileşenler (grafik, liste, kart) doğru render oluyor
- [ ] Responsive kontrolü (en azından masaüstü + tablet genişliği)
- [ ] API iskelet endpoint'leri `curl` ile test edilip beklenen mock JSON'u dönüyor

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Konsol hataları | 0 |
| Sayfa yüklenme süresi (mock veriyle) | < 1sn |
| Lighthouse erişilebilirlik skoru (opsiyonel) | 90+ |
| API iskelet endpoint yanıt süresi | < 100ms (mock data) |
| Tüm sayfalar linkli/erişilebilir | Evet |

## Commit Checklist (Panel Panel İlerleme)

Kullanıcının belirttiği "panel panel test edip onaylaya onaylaya commitleme" akışı:

```bash
# Her alt panel için ayrı commit
git commit -m "feat(frontend): dashboard sayfası iskeleti"
git commit -m "feat(frontend): live event feed mock veriyle"
git commit -m "feat(frontend): alerts sayfası ve detay görünümü"
git commit -m "feat(frontend): rules sayfası salt okunur görünüm"
git commit -m "feat(api): mock JSON döndüren API iskeleti"
git commit -m "test(frontend): temel render ve navigasyon testleri"
```

Her commit öncesi: panel tarayıcıda açılıp gözle kontrol edilecek, konsolda hata
olmadığı teyit edilecek — **onaylanmadan bir sonraki panele geçilmeyecek.**
