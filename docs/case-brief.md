# Case Brief — Smart Campaign Composer

> Bu dosya, sonraki fazların okuyacağı kaynak metinleri içerir. **Metinler özetlenmedi**; yalnızca Markdown biçimine dönüştürüldü.
>
> - Case dokümanı: <https://claude.ai/artifact/Vdtq1yNTx4buTo9A1jTvmj> (erişim: 2026-11-28)
> - Doğrulama: §1, artifact sayfasından çıkarılan metinle bölüm bölüm karşılaştırıldı; içerik birebir aynı.
> - Biçim dönüşümleri: İçindekiler'deki bağlantılar (oturuma özgü frame URL'leri) düz listeye çevrildi. Akış adımlarında başlıklar kalın yazıldı. Değerlendirme ağırlıkları tabloya alındı ("Kriter / Ağırlık" başlıkları eklendi). Etiketler kalın, komut ve dosya adları `kod` biçiminde gösterildi.
> - Bölümler: §1 case dokümanı (**C**), §2 aday beklentileri ve teknik değerlendirme kriterleri (**B**), §3 proje kısıtları ve kuralları (**B**), §4 Faz 1 kapanış notları (**B**). Gereksinim analizi: [requirements.md](requirements.md).

---

## 1. Case dokümanı (Insider One)

INSIDER ONE · AI DEVELOPER CASE STUDY · 2026

### Smart Campaign Composer

Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem kuracaksın.

- **Frontend** Vue.js
- **Backend** Go veya PHP
- **LLM** Claude API
- **Teslim** 7 gün içinde

İçindekiler:

1. İş bağlamı
2. Kullanıcı akışı
3. Fonksiyonel gereksinimler
4. AI gereksinimleri
5. Kaynaklar
6. Teknoloji
7. Teslim edilecekler
8. Bonus
9. AI araçları kullanımı
10. Değerlendirme
11. Sonraki adım

#### İş bağlamı

Insider One müşterileri her gün milyonlarca kişiye SMS ve email gönderiyor. Bir kampanya hazırlamak için kitleyi tanımlamak, her kanal için metin yazmak ve karakter limitlerine uymak gerekiyor. Bu case'te pazarlamacının yalnızca ne istediğini yazdığı, gerisini Claude'un önerdiği ve son kararı insanın verdiği bir araç kurmanı istiyoruz.

#### Kullanıcı akışı

**ÖRNEK BRIEF**

“Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.”

1. **Kitle çıkarılır**\
   Claude brief'ten bir segment kuralı üretir, arayüz kaç kişiye gideceğini gösterir.
2. **Mesajlar üretilir**\
   SMS ve email içeriği ekrana stream edilerek akar.
3. **İnsan onaylar**\
   Pazarlamacı önizler, gerekirse düzenler ve onaylar.
4. **Gönderilir**\
   Mesajlar kuyruk üzerinden mock provider'a gönderilir.
5. **Canlı izlenir**\
   Dashboard gönderim durumunu gösterir.

Gerçek kimseye mesaj gitmez. Alıcılar senin oluşturacağın sahte kullanıcılardır, gönderim de senin yazacağın mock provider'a yapılır.

#### Fonksiyonel gereksinimler

##### Kitle

- Claude'un ürettiği segment kuralı backend'de doğrulanır; LLM çıktısı doğrudan SQL olarak çalıştırılmaz.
- İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez.

##### İçerik

- İçerik kanal limitlerine uymalı: SMS en fazla 160 karakter, email konusu en fazla 80 karakter.
- `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir.

##### Gönderim

- Asenkron kuyruk, kanal başına saniyede en fazla 100 mesaj.
- Aynı kişiye aynı mesaj iki kez gitmez. Retry stratejisini sen tasarla.

##### Takip

- Canlı gönderim durumu, metrics ve health check endpoint'leri.

#### AI gereksinimleri

Case'in en önemli kısmı. Claude'u çağırmak yeterli değil; çıktısını güvenilir hale getirmeni bekliyoruz.

- **Doğrulama:** Claude'un çıktısı yapılandırılmış (JSON) olmalı ve backend'de kontrol edilmeli.
- **Test edilebilirlik:** testler gerçek API key olmadan, mock bir LLM ile çalışmalı.

#### Kaynaklar

**Claude API key:** Uygulama key'i `.env` dosyasındaki `ANTHROPIC_API_KEY` değişkeninden okumalı; repoya bir `.env.example` ekle. Geliştirme sırasında mock bir LLM ile çalışabilir, gerçek modelle denemek istersen [Claude Console](https://platform.claude.com/)'dan kendi API key'ini alabilirsin.

Aşağıdakileri de kendin hazırlayacaksın:

- **Sahte kullanıcı verisi:** birkaç bin kullanıcılık bir seed. Hangi alanlara ihtiyaç olduğuna (ad, email, telefon, şehir, alışveriş geçmişi, kanal izinleri gibi) sen karar ver.
- **Mock SMS/email provider:** gerçek bir servisi taklit eden basit bir servis. Retry ve rate limit mantığını gerçekten test edebilmek için zaman zaman hata, gecikme ve 429 döndürmeli.

#### Teknoloji

Frontend Vue.js, backend Go veya PHP. Veritabanı, kuyruk ve kütüphaneler senin seçimin.

#### Teslim edilecekler

- GitHub veya GitLab repository
- `docker compose up` ile tek komutla kurulum (seed verisi ve mock provider dahil)
- `make test` ile çalışan testler
- `README.md`: kurulum ve kısa mimari özeti
- `DECISIONS.md`: önemli kararların ve nedenleri
- `ai-sessions/`: Claude session export'ların (aşağıya bakın)

**Kapsam notu:** Her şeyi yapmak yerine çekirdek akışı sağlam yapmanı tercih ederiz. Yetiştiremediklerini README'de belirtmen yeterli.

#### Bonus (isteğe bağlı)

- Zamanlanmış gönderim
- A/B varyantları
- Kullanıcının diline göre içerik
- CI pipeline

#### AI araçları kullanımı

Claude Code, Cursor gibi araçları kullanman serbest, hatta bekleniyor. Önemli olan üretilen kodu anlaman ve sahiplenmen.

Case boyunca Claude ile yaptığın tüm çalışma session'larının export'larını repodaki `ai-sessions/` klasörüne ekle (Claude Code'da `/export`, claude.ai'da paylaşım linki). Göndermeden önce API key ve kişisel bilgileri temizle.

**Neden istiyoruz:** Kayıtları ne kadar AI kullandığına göre puanlamıyoruz. Problemi nasıl ele aldığını ve AI çıktısını nasıl doğruladığını görmek istiyoruz.

#### Değerlendirme

| Kriter | Ağırlık |
|---|---|
| LLM entegrasyonu | %25 |
| Mimari ve kararlar | %20 |
| Backend güvenilirliği | %20 |
| Frontend | %20 |
| Test ve kod kalitesi | %15 |

#### Sonraki adım

Projen incelenip olumlu bulunduğu takdirde seninle 30 dakikalık bir review görüşmesi yapacağız. Görüşmede çözümünü ve verdiğin kararları birlikte konuşacağız. Soruların olursa veya ek süreye ihtiyacın olursa bize yazman yeterli.

Insider One · AI Developer Case Study · 2026

---

## 2. Aday beklentileri ve teknik değerlendirme kriterleri

Aşağıda beklentilerim ve teknik değerlendirme kriterleri var. Bir kısmı case dokümanıyla örtüşüyor, bir kısmı dokümanda yok.

**Beklenen sistem:** Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitle segmentine ve SMS/e-posta içeriğine dönüştüren, içeriği kullanıcı onayına sunan, gönderim sürecini yöneten ve sonuçların canlı takibini sağlayan uçtan uca bir sistem.

**Teslim edilecekler:**

- GitHub veya GitLab reposu
- `docker compose up` ile tek komutla kurulum (seed verisi ve mock provider dahil)
- `make test` ile çalıştırılabilir testler
- `README.md`: kurulum adımları ve kısa mimari özeti
- `DECISIONS.md`: önemli teknik kararlar, alternatifler ve tercih nedenleri
- `ai-sessions/`: Claude oturumlarının export'ları (ayrıntı aşağıda)

**Mimari ve kararlar:**

- Mimari tercihler problemin ihtiyaçlarıyla uyumlu olmalı.
- Bileşenler arasındaki sorumluluklar net ayrılmalı.
- Güvenlik, ölçeklenebilirlik ve sürdürülebilirlik düşünülmeli.
- Gereksiz karmaşıklık yaratmadan doğru teknik çözümler seçilmeli.
- Alternatif yaklaşımlar ve trade-off'lar değerlendirilmeli.
- Teknoloji seçimleri dahil her önemli kararın nedeni açık olmalı. `DECISIONS.md` yalnızca neyin yapıldığını değil, neden öyle yapıldığını da anlatmalı.

**Güvenilirlik:** Yalnızca ideal senaryoda (happy path) çalışmak yeterli değil; sistem beklenmeyen durumlarda da kontrollü ve öngörülebilir davranmalı. Özellikle dikkat edilecekler:

- AI çıktılarının doğruluğu ve güvenli işlenmesi
- Veri doğrulama ve kullanıcı izinleri
- Eşzamanlı işlemler ve tekrar eden isteklerin yönetimi
- Hata durumları, retry mekanizmaları ve sistemin dayanıklılığı
- Mesaj gönderim sürecinin güvenilirliği
- Temel kullanıcı akışının uçtan uca çalışması

**Test ve doğrulama:** Çözümün çalıştığı varsayılmamalı; nasıl doğrulandığı gösterilmeli.

- Temel akışlar ve kritik senaryolar test edilmeli; olumlu ve olumsuz senaryolar birlikte.
- Testler çalıştırılabilir, sonuçları doğrulanabilir olmalı.
- Uygulama README'deki adımlar izlenerek ek müdahale olmadan kurulabilmeli.
- Mock servislerle API key olmadan test edilebilmeli.
- Frontend ile backend arasındaki akış bütünlüklü çalışmalı.

**Proje yapısı ve dokümantasyon:** Proje yalnızca bugün çalışmakla kalmamalı; yarın başka bir geliştirici ya da bir AI coding agent tarafından kolayca anlaşılıp geliştirilebilmeli.

- Proje yapısı anlaşılır ve modüler olmalı.
- README ve teknik dokümantasyon güncel ve doğru olmalı.
- AI araçları için yazılan yönergeler projeye özgü ve uygulanabilir olmalı.
- `CLAUDE.md`, rules, skills ve hooks gibi yapılandırmalar kullanılırsa projeyi gerçekten desteklemeli; yalnızca kullanmış olmak için eklenmemeli.
- Dokümantasyonda geçen komutlar ve süreçler gerçekten çalışmalı.

**Kapsam ve önceliklendirme:**

- Her şeyin yetişmesi beklenmiyor. Bonusların tamamı yerine temel gereksinimlerin doğru ve güvenilir tamamlanması tercih ediliyor; bonuslar tamamen isteğe bağlı.
- Önce core akış; geliştirilen her özellik uçtan uca tamamlanmalı.
- Yetişmeyen ya da bilinçli olarak kapsam dışı bırakılan noktalar, bilinen sınırlamalar ve geliştirme fırsatları README'de açıkça yazılmalı.

**AI oturum kayıtları:**

- Case boyunca Claude ile yapılan tüm çalışma oturumlarının export'ları `ai-sessions/` klasörüne girecek (Claude Code'da `/export`, claude.ai'da paylaşım linki).
- Başka AI araçları kullanılırsa bunlar ve ilgili çalışma kayıtları da belirtilmeli.
- Göndermeden önce API key'ler, şifreler ve kişisel bilgiler temizlenmeli.

---

## 3. Proje kısıtları ve kuralları

Insider One'ın AI Software Engineer pozisyonu için bir case study üzerinde çalışıyorum: Smart Campaign Composer. Backend Go, frontend Vue.js; Bu sohbette işi fazlara bölerek ilerleyeceğiz; her fazın başında hedefi yazacağım.

**Kısıtlar ve kurallar:**

- Claude API key'im yok. Geliştirme ve testler mock LLM ile yürüyecek; gerçek modelle canlı doğrulama yapamayacağız.
- Dil: dokümanlar (README, DECISIONS.md, docs/) ve arayüz metinleri Türkçe; kod, log ve commit mesajları İngilizce.

**Case dokümanı:** <https://claude.ai/artifact/Vdtq1yNTx4buTo9A1jTvmj> (bu dosyada §1). Bağlamın, fonksiyonel gereksinimlerin, teknoloji tercihlerinin ve teknik değerlendirme kriterlerinin asıl kaynağı bu doküman.

---

## 4. Faz 1 kapanış notları (2026-11-28)

Kontrol ettim; Faz 1'i kapatmadan önce birkaç eksik var:

- Ton: brief'teki ton ("samimi ama kısa") prompt'a taşınsın. Tonu otomatik ölçmüyoruz; son kontrol insan onayında. Bunu R7'ye ya da Varsayımlar'a yaz.
- R12'ye brief'te olmayan tarih ve son gün ifadelerini de ekle (ör. "31 Aralık'a kadar").
- E-posta gövdesinin sonuna abonelikten çıkma satırını LLM değil sistem eklesin; R9'a yaz.
- R48b'yi MVP'ye al: hook, skill ve subagent'ları FAZ 3'te kuracağız.
- R tablolarına bir Durum sütunu ekle (hepsi "açık"); faz kapanışlarında güncelleyeceğiz.
