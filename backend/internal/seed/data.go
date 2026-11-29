package seed

// Static inputs of the generator. Names are common Turkish names; nothing here
// identifies a real person. E-mail domains are reserved by RFC 2606.

type cityWeight struct {
	city   City
	weight int
}

var cityTable = []cityWeight{
	{City{Code: "istanbul", Display: "İstanbul", Aliases: []string{"Istanbul"}}, 30},
	{City{Code: "ankara", Display: "Ankara", Aliases: []string{}}, 15},
	{City{Code: "izmir", Display: "İzmir", Aliases: []string{"Izmir"}}, 12},
	{City{Code: "bursa", Display: "Bursa", Aliases: []string{}}, 7},
	{City{Code: "antalya", Display: "Antalya", Aliases: []string{}}, 7},
	{City{Code: "adana", Display: "Adana", Aliases: []string{}}, 5},
	{City{Code: "konya", Display: "Konya", Aliases: []string{}}, 5},
	{City{Code: "gaziantep", Display: "Gaziantep", Aliases: []string{"Antep"}}, 4},
	{City{Code: "kayseri", Display: "Kayseri", Aliases: []string{}}, 4},
	{City{Code: "eskisehir", Display: "Eskişehir", Aliases: []string{"Eskisehir"}}, 4},
	{City{Code: "trabzon", Display: "Trabzon", Aliases: []string{}}, 4},
	{City{Code: "diyarbakir", Display: "Diyarbakır", Aliases: []string{"Diyarbakir"}}, 3},
}

var firstNames = []string{
	"Ayşe", "Fatma", "Emine", "Zeynep", "Elif", "Merve", "Büşra", "Esra", "Selin", "Deniz",
	"Ece", "Gizem", "İrem", "Özge", "Şule", "Cansu", "Derya", "Pınar", "Sevgi", "Hülya",
	"Mehmet", "Mustafa", "Ahmet", "Ali", "Hüseyin", "Hasan", "İbrahim", "Murat", "Emre", "Burak",
	"Can", "Kerem", "Oğuz", "Serkan", "Tolga", "Uğur", "Çağrı", "Barış", "Onur", "Yusuf",
}

var lastNames = []string{
	"Yılmaz", "Kaya", "Demir", "Şahin", "Çelik", "Yıldız", "Yıldırım", "Öztürk", "Aydın", "Özdemir",
	"Arslan", "Doğan", "Kılıç", "Aslan", "Çetin", "Kara", "Koç", "Kurt", "Özkan", "Şimşek",
	"Polat", "Korkmaz", "Güneş", "Tekin", "Aksoy", "Bulut", "Ünal", "Keskin", "Özer", "Taş",
	"Acar", "Turan", "Uysal", "Bozkurt", "Ateş", "Kaplan", "Güler", "Işık", "Erdem", "Karaca",
}

var emailDomains = []string{"example.com", "example.org", "example.net"}

// LongFirstName has exactly 40 code points (R10e, R19e).
const LongFirstName = "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem"

var asciiFold = map[rune]string{
	'ç': "c", 'Ç': "c", 'ğ': "g", 'Ğ': "g", 'ı': "i", 'İ': "i",
	'ö': "o", 'Ö': "o", 'ş': "s", 'Ş': "s", 'ü': "u", 'Ü': "u",
}
