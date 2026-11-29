---
name: phase-close
description: Bir fazı kapatır. Kanıt toplar, bağımsız denetimi çalıştırır, requirements.md §8 kaydını ve Durum güncellemesini taslak olarak hazırlar; commit, faz-N tag'i ve push'u kullanıcı onayıyla yapar.
disable-model-invocation: true
argument-hint: <faz numarası>
---

# phase-close

Kullanım: `/phase-close 3`. Faz 1 kapanışında elle yapılan adımların tekrarlanabilir hâli.

## Kurallar

- Kararları kullanıcı verir. Bu skill taslak hazırlar; dosyaya yazmadan önce gösterir.
- "tamam" yalnızca bir test ya da komut çıktısı kanıtıyla yazılır; kanıt yoksa "kısmi" ya da "açık".
- Commit, tag ve push ayrı ayrı onay ister. Commit mesajı İngilizce ve ASCII'dir.

## Adımlar

1. **Kapsam:** Fazın hedefini (kullanıcının faz mesajı), `docs/requirements.md` §8'deki önceki kayıtları ve DECISIONS.md'de faz boyunca eklenen ya da revize edilen kararları oku.
2. **Kanıt topla** ve çıktıların özetini sakla:
   - `make verify`: lint, test, yığının sağlığı ve API smoke testi; ilk hatada durur. Tablosu kayda girer;
   - kod varsa `make test` iki kez daha, süreleriyle (üç ardışık koşu: R43e, R43f);
   - `make docs-check`, `make scrub-check` ve `make secrets-scan`.
3. **Bağımsız denetim:**
   - `requirements-auditor` subagent'ını fazın kapsadığı R kimlikleriyle çalıştır. Bulgularını kanıtlarla birlikte özetle.
   - Faz 4'ten itibaren `code-reviewer` subagent'ını fazın değişen kod dosyalarıyla çalıştır. Listeyi önceki faz tag'inden bu yana `git diff --name-only` ile çıkar ve görev mesajına koy; agent komut çalıştıramaz. Bulgularını önem sırasıyla kayda geçir. Kritik ve yüksek bulgular için kapanıştan önce kullanıcıya ne yapılacağını sor; agent düzeltme yapmaz.
4. **Taslaklar:**
   - §8'e "Faz N" kaydı: yapılanlar, açık kalanlar, kanıtlar, kullanıcı kararları.
   - Durum sütunu önerileri: R kimliği, eski durum → yeni durum, kanıt.
   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
5. **Onayla uygula:** Her adım için ayrı onay al.
   - Dokümanları güncelle, commit mesajı öner ve commit et.
   - Kod ya da build dosyası değiştiyse commit'ten sonra `sh scripts/clean-clone-check.sh` çalıştır (R49c). Betik commit edilmiş hâli klonladığı için commit'ten önce koşmak anlamsızdır. Başarısızsa düzelt, yeni commit at ve tekrar koş.
   - Temiz klon sonucunu §8 kaydına ekleyen doküman commit'ini at; `git tag faz-N` bu commit'e konur, ardından push.

## Doğrulama

- Kanıt komutlarının çıkış kodları ve süreleri kayıtta.
- `make docs-check` ve `make scrub-check` 0 bulgu.
- Temiz klon kontrolü, tag'lenen commit'in kodu üzerinde geçti.
- Tag, commit'i gösteriyor: `git show faz-N --stat`.
