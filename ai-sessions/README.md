# AI oturum kayıtları

Bu klasör, case boyunca Claude ile yapılan çalışma oturumlarının dışa aktarımlarını tutar (R50).

- Ham dışa aktarımlar önce `ai-sessions/.raw/` klasörüne konur. Bu klasör git dışındadır.
- `ai-session-export` skill'i ham dosyayı temizleyip buraya taşır: yerel yollar, kullanıcı adı, e-posta ve gizli bilgi desenleri değiştirilir.
- Commit'ten önce `make scrub-check` 0 bulgu vermelidir.

## Oturumlar

| # | Faz | Tarih | Araç | Dosya | Not |
|---|---|---|---|---|---|
| 1 | 1–6 | 2026-11-28 – 2026-12-02 | Claude Code (masaüstü uygulaması) | [2026-11-28-faz-1-6-teslim.md](2026-11-28-faz-1-6-teslim.md) | Case'in tamamı tek oturumda: gereksinimler, mimari, iskelet, uçtan uca akış, dayanıklılık ve bonuslar, teslim, Faz 6 kapanışı ve sonrası. 57 ajan dökümü [subagents/](subagents/), görüntüler [attachments/](attachments/) altında |

## Dökümün biçimi

- **Kaynak:** Claude Code masaüstü uygulamasının oturum dışa aktarımı (JSON satırları), sırasıyla ve kırpılmadan Markdown'a çevrildi.
- **Ana döküm şunları içerir:**
  - kullanıcı mesajları (Claude çalışırken yazılanlar dahil) ve Claude'un yanıtları;
  - metni olan düşünme blokları (katlanır);
  - araç çağrıları ve sonuçları (ayrı kaydedilen uzun çıktılar dahil);
  - eklenen ve plan dosyaları, çağrılan skill'ler, yüklenen CLAUDE.md, hook çıktıları;
  - dosya değişikliği bildirimleri, API hataları ve bağlam sıkıştırma sınırları.
- **Ajanlar:** Her ajan çağrısının altında o ajanın dökümüne bağlantı var.
- **Ajan dosyalarının adı:** `<başlangıç tarihi>-<sıra>-<ajan türü>-<kimlik>.md`. Türler: code-reviewer 19, Plan 10, general-purpose 10, Explore 10, requirements-auditor 6, web-fetch 1, claude-code-guide 1.
- **Dışarıda bırakılanlar:** uygulamanın sistem prompt kopyaları, kimlik ve kuruluş kayıtları, iç işleyiş kayıtları (araç ve ajan listeleri, ortam, oturum durumu).
- **Temizlik:**
  - Ev dizini, git e-postası ve adı ile kullanıcı adı çalışma anında yer tutucuyla değiştirildi (`~`, `<e-posta>`, `<git-kullanici>`, `<kullanici>`).
  - `make scrub-check` ve gitleaks'in işaretlediği örnek ve yer tutucu değerler `<redacted>` yapıldı. Bunlar scrub'ın test vektörleri, belge örnekleri ve demo parolalarıydı.
  - Sonuç: `make scrub-check` 0 bulgu, `make secrets-scan` sızıntı yok.
- **Diğer AI araçları:** Case boyunca Claude Code dışında bir AI aracı kullanılmadı.

## Dökümün kesildiği an

- **Kesilme anı:** Döküm 2026-12-02 14:07'de (İstanbul saati, UTC+3) alındı. Son mesaj, kullanıcının bu son dışa aktarımı istediği mesajdır.
- **Sonraki iş:** Dökümün kapsamadığı tek şey bu dökümü repoya ekleyen commit'tir: bu dosyayı en son değiştiren commit.
- **Kapsam:** O commit yalnızca `ai-sessions/` klasörüne dokunur; kod, test, yapılandırma ya da doküman değişmez. Ondan sonra commit atılmadı.
- **Doğrulama:**

  ```bash
  git log -1 --format='%h %ad' -- ai-sessions/README.md
  git show --stat <bu commit>
  git log --oneline <bu commit>..HEAD
  ```

  İkinci komut yalnızca `ai-sessions/` altındaki dosyaları listeler. Üçüncüsü boş döner.
