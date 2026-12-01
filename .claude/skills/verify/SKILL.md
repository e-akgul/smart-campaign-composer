---
name: verify
description: Faz sonu doğrulaması. make lint, make test, yığını başlatıp servislerin health durumu ve örnek brief'le API smoke testi ve tarayıcı testi sırayla çalışır; ilk hatada durur ve sonucu kısa bir tabloyla raporlar. Claude Code'un yerleşik /verify komutunun yerine geçer.
disable-model-invocation: true
allowed-tools: Bash(make verify)
---

# verify

Kullanım: `/verify`, her fazın sonunda ve faz kapanışından önce.

## Adımlar

1. `make verify` komutunu Bash'te `run_in_background: true` ile çalıştır ve bitiş bildirimini bekle; ara çıktıyı okuma. Komut `scripts/verify.sh`'yi çalıştırır. Betik beş adımı sırayla koşar ve ilk hatada durur:
   1. **lint**: `make lint`
   2. **test**: `make test`
   3. **stack**: `make up` (`docker compose up -d --build --wait`), her servisin health durumu ve `make smoke` kontrolleri
   4. **api-smoke**: örnek brief'le API düzeyinde smoke testi (`scripts/api-smoke.sh`); betik henüz yoksa "yok"
   5. **e2e**: örnek brief'in tarayıcıda yeni kampanya sayfasından biten gönderime kadar Playwright testi ve send-check (`scripts/e2e.sh`); betik yoksa "yok"
2. Sonucu `.cache/verify/summary.txt` dosyasından oku ve şu tabloyla raporla:

   | Adım | Sonuç | Süre | Not |
   |---|---|---|---|

   Sonuç karşılıkları: PASS → geçti, FAIL → başarısız, SKIPPED → çalışmadı, NONE → yok. Not sütununa betiğin `detail` alanını Türkçeleştirerek yaz.
3. Bir adım başarısızsa: tablonun altında `.cache/verify/error.txt` içeriğini (başarısız adımın log'unun son 40 satırı) kod bloğunda göster ve tam log'un yolunu yaz. Hatayı düzeltmeye girişme; nasıl devam edileceğini kullanıcıya sor.
4. Hepsi geçtiyse tek cümleyle bitir: yığın açık kalır, `make down` ile kapanır.

## Kurallar

- Adım ekleme, atlama ya da sırasını değiştirme; doğrulama için başka komut çalıştırma.
- Tablodaki her değer betiğin çıktısından gelir; tahmin yazma.
- "yok" başarısızlık değildir: o adımın testi henüz yazılmadı (örnek brief akışı: R42c, R43a). Test yazıldığında `scripts/api-smoke.sh` adıyla eklenir ve bu adım kendiliğinden çalışır.
