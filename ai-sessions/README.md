# AI oturum kayıtları

Bu klasör, case boyunca Claude ile yapılan çalışma oturumlarının dışa aktarımlarını tutar (R50).

- Ham dışa aktarımlar önce `ai-sessions/.raw/` klasörüne konur. Bu klasör git dışındadır.
- `ai-session-export` skill'i ham dosyayı temizleyip buraya taşır: yerel yollar, kullanıcı adı, e-posta ve gizli bilgi desenleri değiştirilir.
- Commit'ten önce `make scrub-check` 0 bulgu vermelidir.

## Oturumlar

| # | Faz | Tarih | Araç | Dosya | Not |
|---|---|---|---|---|---|
