# Faz 7 — Alerting / Bildirim Katmanı

**Durum:** ✅ Tamamlandı — Faz 9'da idsd main.go'ya bağlandı (console her zaman
aktif, webhook config'den; SSENotifier henüz panelin kendi mock SSE'siyle
birleştirilmedi)
**Bağımlılık:** Faz 6

## Amaç

Üretilen `Alert`'leri yapılandırılabilir kanallara (panel/SSE, log dosyası, webhook,
e-posta) iletmek; gürültüyü (duplicate/flood) kontrol altında tutmak.

## Yapılacaklar

### 7.1 — Notifier Implementasyonları
- [ ] `ConsoleNotifier` (stdout/log dosyası)
- [ ] `WebhookNotifier` (Slack/Discord/genel HTTP webhook)
- [ ] `SSENotifier` (panele canlı akış — Faz 1'de kurulan iskeletle birleşir)
- [ ] (Opsiyonel) `EmailNotifier`

### 7.2 — Deduplication & Rate Limiting
- [ ] Alarm içeriğinden fingerprint/hash üretme (kaynak IP + kural ID + hedef)
- [ ] Kısa zaman penceresinde tekrar eden alarmların bastırılması (suppress) ve
      sayaç olarak özetlenmesi
- [ ] Token bucket ile bildirim kanalı bazlı rate limiting (özellikle webhook için —
      dış servisleri flood etmemek adına)

### 7.3 — Yönlendirme Kuralları
- [ ] Severity seviyesine göre farklı kanallara yönlendirme (örn. critical → webhook +
      panel, low → sadece log)
- [ ] Kanal yapılandırmasının config'den okunması

## Neden Bu Şekilde Tasarlanmalı?

- Notifier'ların interface üzerinden soyutlanması, yeni bir bildirim kanalı eklemenin
  (örn. Telegram) mevcut kodu bozmadan yapılabilmesini sağlar.
- Deduplication olmadan, tek bir saldırı yüzlerce ayrı bildirim üretebilir — bu hem
  webhook'ları flood eder hem de operatörün asıl önemli alarmı gözden kaçırmasına
  neden olur (alert fatigue, bu projede en çok kaçınılması gereken durumlardan biri).

## Test Kriterleri

- [ ] Aynı fingerprint'e sahip alarm kısa sürede tekrar tetiklendiğinde tek bildirim +
      sayaç güncellemesi olduğu doğrulanmalı
- [ ] Rate limit aşıldığında bildirimlerin kuyruğa alındığı veya düşürüldüğü (config'e
      göre) doğrulanmalı, hata fırlatmadan
- [ ] Webhook endpoint'i mock sunucuyla test edilip doğru payload formatının gittiği
      doğrulanmalı
- [ ] Panelde SSE üzerinden gelen alarmın gerçek zamanlı göründüğü teyit edilmeli

## Kalite Kontrol Parametreleri

| Parametre | Hedef |
|-----------|-------|
| Deduplication doğruluğu | Test senaryosunda %100 (yanlış birleştirme/ayırma 0) |
| Bildirim gecikmesi (alert üretimi → kanal) | < 1sn (webhook/SSE) |
| Rate limit ihlali | 0 (dış servis flood edilmemeli) |
| Unit test coverage | ≥ %75 |

## Commit Checklist

- [ ] `feat(alerting): notifier interface implementasyonları (console/webhook/sse)`
- [ ] `feat(alerting): deduplication ve fingerprint mekanizması`
- [ ] `feat(alerting): token bucket rate limiting`
- [ ] `feat(alerting): severity bazlı kanal yönlendirme`
- [ ] `test(alerting): dedup, rate limit ve webhook testleri`
- [ ] `feat(alerting): panel SSE canlı bildirim entegrasyonu doğrulandı`
