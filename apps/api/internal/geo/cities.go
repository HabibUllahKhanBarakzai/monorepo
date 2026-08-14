// Package geo holds Pakistan's place vocabulary.
//
// The city list is a typed registry rather than free text: it is the join key
// between seller signup, courier serviceability and search filters, and three
// spellings of "Rawalpindi" is a data problem nobody unwinds later.
package geo

// Coverage sets delivery expectations at signup. It never blocks signup —
// acquisition targets Lahore and Karachi, but national shipping exists from
// launch, so an Abbottabad seller is told what to expect rather than turned away.
type Coverage string

const (
	NextDay  Coverage = "next_day"
	Standard Coverage = "standard"
	Extended Coverage = "extended"
)

type Province string

const (
	Punjab      Province = "punjab"
	Sindh       Province = "sindh"
	KPK         Province = "kpk"
	Balochistan Province = "balochistan"
	GilgitB     Province = "gb"
	AJK         Province = "ajk"
	Islamabad   Province = "ict"
)

type City struct {
	Code     string
	NameEn   string
	NameUr   string
	Province Province
	Coverage Coverage
}

// Cities is the single source of truth. Order is deliberate: the two
// acquisition cities lead, then the rest by size, because a select rendered in
// registry order puts the common answer first without any client-side sorting.
var Cities = []City{
	{"lahore", "Lahore", "لاہور", Punjab, NextDay},
	{"karachi", "Karachi", "کراچی", Sindh, NextDay},
	{"islamabad", "Islamabad", "اسلام آباد", Islamabad, NextDay},
	{"rawalpindi", "Rawalpindi", "راولپنڈی", Punjab, NextDay},
	{"faisalabad", "Faisalabad", "فیصل آباد", Punjab, Standard},
	{"multan", "Multan", "ملتان", Punjab, Standard},
	{"gujranwala", "Gujranwala", "گوجرانوالہ", Punjab, Standard},
	{"peshawar", "Peshawar", "پشاور", KPK, Standard},
	{"sialkot", "Sialkot", "سیالکوٹ", Punjab, Standard},
	{"hyderabad", "Hyderabad", "حیدرآباد", Sindh, Standard},
	{"quetta", "Quetta", "کوئٹہ", Balochistan, Extended},
	{"bahawalpur", "Bahawalpur", "بہاولپور", Punjab, Standard},
	{"sargodha", "Sargodha", "سرگودھا", Punjab, Standard},
	{"sukkur", "Sukkur", "سکھر", Sindh, Extended},
	{"abbottabad", "Abbottabad", "ایبٹ آباد", KPK, Extended},
	{"mardan", "Mardan", "مردان", KPK, Extended},
	{"gujrat", "Gujrat", "گجرات", Punjab, Standard},
	{"sahiwal", "Sahiwal", "ساہیوال", Punjab, Standard},
	{"okara", "Okara", "اوکاڑہ", Punjab, Standard},
	{"larkana", "Larkana", "لاڑکانہ", Sindh, Extended},
	{"muzaffarabad", "Muzaffarabad", "مظفرآباد", AJK, Extended},
	{"gilgit", "Gilgit", "گلگت", GilgitB, Extended},
}

var byCode = func() map[string]City {
	index := make(map[string]City, len(Cities))
	for _, c := range Cities {
		index[c.Code] = c
	}
	return index
}()

// FindCity reports whether a code is one this platform ships from.
func FindCity(code string) (City, bool) {
	c, ok := byCode[code]
	return c, ok
}
