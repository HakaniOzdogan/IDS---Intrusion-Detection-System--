# IDS Projesi — Yapım Sırası (Roadmap)

## Genel Prensip

Bu proje **faz faz** ilerler. Her faz şu döngüyü takip eder:

```
[Geliştir] → [Test Et] → [Kalite Kontrolden Geçir] → [Commit At] → [Sıradaki Faza Geç]
```

Bir fazın kalite kontrol parametreleri geçilmeden bir sonraki faza **geçilmez**. Her fazın
kendi MD dosyasında (bu klasörde) detaylı görev listesi, teknik notlar, test kriterleri ve
commit checklist'i bulunur.

## Neden Bu Sıra?

- **Frontend önce**: Görsel/panel iskeleti erken kurulursa, backend modülleri geliştikçe
  sonuçları anında panelde görüp doğrulayabiliriz. "Kör backend" geliştirmek yerine her
  modülü ekleme yaptıkça gözle test edebiliriz.
- **Çekirdek altyapı (config, logging, event modeli) frontend'den hemen sonra**: Çünkü
  her modül bu ortak temele bağımlı. Önce temel atılmazsa sonraki modüller birbirini
  bozar.
- **NIDS → HIDS → Detection → Correlation → Alerting → Storage sırası**: Veri akışının
  doğal sırasını takip eder (önce veri toplanır, sonra analiz edilir, sonra ilişkilendirilir,
  sonra bildirilir, sonra kalıcı hale getirilir). Her modül bir öncekinin ürettiği veriye
  bağımlı olduğu için bu sıra dışına çıkmak entegrasyon karmaşasına yol açar.
- **Test ve commit her fazda ayrı ayrı**: Büyük, tek seferlik bir commit yerine küçük,
  doğrulanmış adımlar — bir şey bozulduğunda hangi fazda bozulduğu hemen anlaşılır
  (bisect edilebilir).

## Faz Sırası

| Faz | Modül | Dosya | Bağımlılık |
|-----|-------|-------|------------|
| 0 | Proje İskeleti & Ortak Standartlar | `01-PROJE-ISKELETI.md` | - |
| 1 | Frontend / Panel (Dashboard) | `02-FRONTEND.md` | Faz 0 |
| 2 | Çekirdek Event Modeli & Config Sistemi | `03-CORE-EVENT-CONFIG.md` | Faz 0 |
| 3 | NIDS Modülü (Paket Yakalama & Parse) | `04-NIDS-MODULE.md` | Faz 2 |
| 4 | HIDS Modülü (Log & Dosya İzleme) | `05-HIDS-MODULE.md` | Faz 2 |
| 5 | Tespit Motoru (İmza + Anomali) | `06-DETECTION-ENGINE.md` | Faz 3, 4 |
| 6 | Correlation & Scoring | `07-CORRELATION-ENGINE.md` | Faz 5 |
| 7 | Alerting / Bildirim Katmanı | `08-ALERTING.md` | Faz 6 |
| 8 | Storage / Kalıcı Depolama | `09-STORAGE.md` | Faz 2 (paralel götürülebilir) |
| 9 | Entegrasyon Testleri & Uçtan Uca Doğrulama | `10-INTEGRATION-TESTING.md` | Tüm fazlar |
| 10 | Deployment & CI/CD | `11-DEPLOYMENT-CICD.md` | Faz 9 |

> Not: Faz 8 (Storage) teknik olarak Faz 3-7 ile paralel geliştirilebilir çünkü diğer
> modüllerin çoğu ona yazma yapar ama onun üzerinden veri okumaz (Faz 9'a kadar). İsterseniz
> Faz 2'den hemen sonra, Faz 3 ile birlikte de yürütebilirsiniz.

## Her Faz İçin Ortak Kalite Kapısı (Quality Gate)

Bir faz "tamamlandı" sayılmadan önce şunlar sağlanmalı:

1. **Derleme/Build**: `go build ./...` hatasız geçmeli.
2. **Statik analiz**: `go vet ./...` ve `golangci-lint run` temiz olmalı.
3. **Birim testleri**: İlgili modülün unit test coverage'ı en az %70 (kritik mantık
   içeren fonksiyonlarda %90+).
4. **Manuel/gözle doğrulama**: Frontend'de ilgili panelde sonucun göründüğü teyit edilmeli.
5. **Regresyon kontrolü**: Önceki fazların testleri hâlâ geçiyor mu (`go test ./...` tüm proje).
6. **Commit mesajı standardı**: `<faz-no>: <kısa açıklama>` formatında, Conventional
   Commits (`feat:`, `fix:`, `test:`, `refactor:`) kurallarına uygun.
7. **Dokümantasyon güncel**: İlgili modülün MD dosyasındaki "Durum" bölümü güncellenmeli.

## Genel Commit Akışı (Her Faz İçin)

```bash
# 1. Feature branch aç
git checkout -b feat/faz-N-modul-adi

# 2. Küçük, mantıksal commit'ler at (tüm fazı tek commit'te atma)
git add <ilgili dosyalar>
git commit -m "feat(faz-N): <ne yapıldı>"

# 3. Testleri çalıştır, geçmeden ilerleme
go test ./... -v
go vet ./...

# 4. Faz tamamlanınca ana branch'e merge
git checkout main
git merge --no-ff feat/faz-N-modul-adi

# 5. Faz MD dosyasında "Durum: ✅ Tamamlandı" olarak işaretle, onu da commitle
git add ids-plan/0X-modul.md
git commit -m "docs(faz-N): durum güncellendi - tamamlandı"
```

## Dosya Listesi (Bu Klasörde Oluşturulacaklar)

- `00-ROADMAP.md` (bu dosya)
- `01-PROJE-ISKELETI.md`
- `02-FRONTEND.md`
- `03-CORE-EVENT-CONFIG.md`
- `04-NIDS-MODULE.md`
- `05-HIDS-MODULE.md`
- `06-DETECTION-ENGINE.md`
- `07-CORRELATION-ENGINE.md`
- `08-ALERTING.md`
- `09-STORAGE.md`
- `10-INTEGRATION-TESTING.md`
- `11-DEPLOYMENT-CICD.md`
