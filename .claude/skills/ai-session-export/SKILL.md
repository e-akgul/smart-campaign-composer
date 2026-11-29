---
name: ai-session-export
description: Bir Claude oturum dışa aktarımını temizleyip ai-sessions/ klasörüne ekler ve listeyi günceller (R50). Kullanıcı /export çıktısını ai-sessions/.raw/ altına koyduktan sonra çağırır.
disable-model-invocation: true
argument-hint: <faz numarası> <kısa konu>
---

# ai-session-export

Amaç: Case teslimindeki `ai-sessions/` klasörüne, API key, şifre ve kişisel bilgi içermeyen oturum kayıtları eklemek (R50a, R50b, R50d).

## Adımlar

1. `ai-sessions/.raw/` altındaki dosyaları listele. Bu klasör git dışıdır. Dosya yoksa kullanıcıdan Claude Code'da `/export` çıktısını (ya da claude.ai paylaşım linkini içeren bir not dosyasını) oraya koymasını iste ve dur.
2. Hedef adı belirle: `ai-sessions/YYYY-MM-DD-faz-N-konu.md`. Faz ve konu argümanlardan gelir; tarih oturumun tarihidir. Konu küçük harf, Türkçe karaktersiz ve tirelidir.
3. Kişisel değerleri **çalışma anında** oku ve değiştir. Bu değerleri sohbete, dosyaya ya da repoya yazma:

   ```bash
   python3 - ai-sessions/.raw/KAYNAK.md ai-sessions/HEDEF.md <<'PY'
   import os, pathlib, subprocess, sys
   src, dst = sys.argv[1], sys.argv[2]
   text = pathlib.Path(src).read_text(encoding="utf-8")
   def run(*cmd):
       return subprocess.run(cmd, capture_output=True, text=True).stdout.strip()
   for value, placeholder in [
       (os.path.expanduser("~"), "~"),
       (run("git", "config", "user.email"), "<e-posta>"),
       (run("git", "config", "user.name"), "<git-kullanici>"),
       (run("whoami"), "<kullanici>"),
   ]:
       if len(value) > 2:
           text = text.replace(value, placeholder)
   pathlib.Path(dst).write_text(text, encoding="utf-8")
   print("written", dst)
   PY
   ```

4. `make scrub-check` çalıştır. Bulgular maskelenmiş gelir (dosya:satır, kural).
   - Gerçek bir gizli bilgi ya da kişisel veriyse ilgili satırı hedef dosyada `<redacted>` ile değiştir.
   - Proje yer tutucusuysa (ör. `demo-only-` ile başlayan değer) ve yine de yakalandıysa, scrub kuralını düzeltmeyi kullanıcıya öner.
   - 0 bulgu olana kadar tekrarla.
5. `ai-sessions/README.md` tablosuna bir satır ekle: sıra, faz, tarih, araç (Claude Code ya da claude.ai), dosya bağlantısı, kısa not.
6. Ham dosyayı silme ve commit yapma; ikisi de kullanıcının kararıdır.

## Doğrulama

- `make scrub-check` → `scrub: 0 findings`.
- README tablosunda yeni satır var; bağlantı dosyayı açıyor.
- `git status` ham dosyayı göstermiyor (`.raw/` git dışı).
