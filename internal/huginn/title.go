package huginn

import (
	"fmt"
	"path/filepath"
	"strings"
)

// canonicalizeTitle builds a stable display title from doc_type + extracted
// fields so identical document layouts get consistent naming.
func canonicalizeTitle(docType, language, modelTitle string, extracted map[string]string) string {
	lang := primaryLang(language, modelTitle, extracted)
	switch docType {
	case "invoice":
		return invoiceTitle(lang, extracted, modelTitle)
	case "receipt":
		return receiptTitle(lang, extracted, modelTitle)
	case "contract":
		return labeledTitle(lang, "contract", extracted["vendor"], extracted["customer"], modelTitle)
	case "letter":
		return firstNonEmpty(cleanTitle(modelTitle), labelFor(lang, "letter"))
	case "email":
		return firstNonEmpty(cleanTitle(modelTitle), labelFor(lang, "email"))
	case "id":
		return firstNonEmpty(cleanTitle(modelTitle), labelFor(lang, "id"))
	case "bank":
		return labeledTitle(lang, "bank", extracted["vendor"], "", modelTitle)
	case "recruiting":
		return labeledTitle(lang, "recruiting", firstNonEmpty(extracted["customer"], extracted["vendor"]), "", modelTitle)
	case "tax":
		return firstNonEmpty(cleanTitle(modelTitle), labelFor(lang, "tax"))
	default:
		return firstNonEmpty(cleanTitle(modelTitle), labelFor(lang, "document"))
	}
}

// titleFromFilename turns "Stromnetzbetreiber_20230725.xlsx" into a readable fallback.
func titleFromFilename(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.Join(strings.Fields(name), " ")
	return strings.TrimSpace(name)
}

func isGenericTitle(title string) bool {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "", "dokument", "document", "documento", "other", "unbekannt", "unknown",
		"invoice", "rechnung", "receipt", "beleg", "contract", "vertrag",
		"letter", "brief", "email", "e-mail",
		"bank", "kontoauszug", "bank statement",
		"recruiting", "bewerbung", "lebenslauf", "cv",
		"tax", "steuer", "steuern",
		"документ", "文書", "文档", "문서", "दस्तावेज़", "कागजात":
		return true
	default:
		return false
	}
}

func invoiceTitle(lang string, extracted map[string]string, fallback string) string {
	nr := strings.TrimSpace(extracted["invoice_number"])
	vendor := strings.TrimSpace(extracted["vendor"])
	customer := strings.TrimSpace(extracted["customer"])
	label := labelFor(lang, "invoice")
	to := toWord(lang)

	switch {
	case nr != "" && vendor != "" && customer != "":
		return fmt.Sprintf("%s %s – %s %s %s", label, nr, vendor, to, customer)
	case nr != "" && vendor != "":
		return fmt.Sprintf("%s %s – %s", label, nr, vendor)
	case nr != "" && customer != "":
		return fmt.Sprintf("%s %s – %s", label, nr, customer)
	case nr != "":
		return fmt.Sprintf("%s %s", label, nr)
	case vendor != "" && customer != "":
		return fmt.Sprintf("%s – %s %s %s", label, vendor, to, customer)
	case vendor != "":
		return fmt.Sprintf("%s – %s", label, vendor)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func receiptTitle(lang string, extracted map[string]string, fallback string) string {
	vendor := strings.TrimSpace(extracted["vendor"])
	amount := strings.TrimSpace(extracted["amount"])
	label := labelFor(lang, "receipt")
	switch {
	case vendor != "" && amount != "":
		return fmt.Sprintf("%s – %s (%s)", label, vendor, amount)
	case vendor != "":
		return fmt.Sprintf("%s – %s", label, vendor)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func labeledTitle(lang, kind, a, b, fallback string) string {
	label := labelFor(lang, kind)
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	switch {
	case a != "" && b != "":
		return fmt.Sprintf("%s – %s / %s", label, a, b)
	case a != "":
		return fmt.Sprintf("%s – %s", label, a)
	default:
		return firstNonEmpty(cleanTitle(fallback), label)
	}
}

func primaryLang(language, title string, extracted map[string]string) string {
	lang := strings.ToLower(strings.TrimSpace(language))
	if i := strings.IndexAny(lang, "-_"); i > 0 {
		lang = lang[:i]
	}
	switch lang {
	case "de", "en", "es", "pt", "fr", "it", "nl", "da", "pl", "ru", "cs", "hu", "zh", "ja", "ko", "hi", "ne", "el",
		"tr", "uk", "ro", "sv", "ar":
		return lang
	}
	blob := strings.ToLower(title + " " + extracted["vendor"] + " " + extracted["customer"])
	for _, w := range []string{"rechnung", "beleg", "vertrag", "gmbh", " ag ", " ug "} {
		if strings.Contains(blob, w) {
			return "de"
		}
	}
	for _, w := range []string{"invoice", "receipt", "contract", "ltd", "llc", "inc"} {
		if strings.Contains(blob, w) {
			return "en"
		}
	}
	return "en"
}

var titleLabels = map[string]map[string]string{
	"invoice": {
		"de": "Rechnung", "en": "Invoice", "es": "Factura", "pt": "Fatura", "fr": "Facture",
		"it": "Fattura", "nl": "Factuur", "da": "Faktura", "pl": "Faktura", "ru": "Счёт",
		"cs": "Faktura", "hu": "Számla", "zh": "发票", "ja": "請求書", "ko": "송장", "hi": "चालान", "ne": "इनभ्वाइस",
		"el": "Τιμολόγιο", "tr": "Fatura", "uk": "Рахунок", "ro": "Factură", "sv": "Faktura", "ar": "فاتورة",
	},
	"receipt": {
		"de": "Beleg", "en": "Receipt", "es": "Recibo", "pt": "Recibo", "fr": "Reçu",
		"it": "Ricevuta", "nl": "Bon", "da": "Kvittering", "pl": "Paragon", "ru": "Чек",
		"cs": "Účtenka", "hu": "Nyugta", "zh": "收据", "ja": "領収書", "ko": "영수증", "hi": "रसीद", "ne": "रसिद",
		"el": "Απόδειξη", "tr": "Fiş", "uk": "Квитанція", "ro": "Chitanță", "sv": "Kvitto", "ar": "إيصال",
	},
	"contract": {
		"de": "Vertrag", "en": "Contract", "es": "Contrato", "pt": "Contrato", "fr": "Contrat",
		"it": "Contratto", "nl": "Contract", "da": "Kontrakt", "pl": "Umowa", "ru": "Договор",
		"cs": "Smlouva", "hu": "Szerződés", "zh": "合同", "ja": "契約", "ko": "계약", "hi": "अनुबंध", "ne": "सम्झौता",
		"el": "Σύμβαση", "tr": "Sözleşme", "uk": "Договір", "ro": "Contract", "sv": "Kontrakt", "ar": "عقد",
	},
	"letter": {
		"de": "Brief", "en": "Letter", "es": "Carta", "pt": "Carta", "fr": "Lettre",
		"it": "Lettera", "nl": "Brief", "da": "Brev", "pl": "List", "ru": "Письмо",
		"cs": "Dopis", "hu": "Levél", "zh": "信函", "ja": "手紙", "ko": "편지", "hi": "पत्र", "ne": "पत्र",
		"el": "Επιστολή", "tr": "Mektup", "uk": "Лист", "ro": "Scrisoare", "sv": "Brev", "ar": "رسالة",
	},
	"email": {
		"de": "E-Mail", "en": "Email", "es": "Correo", "pt": "E-mail", "fr": "E-mail",
		"it": "E-mail", "nl": "E-mail", "da": "E-mail", "pl": "E-mail", "ru": "Письмо",
		"cs": "E-mail", "hu": "E-mail", "zh": "邮件", "ja": "メール", "ko": "이메일", "hi": "ईमेल", "ne": "इमेल",
		"el": "Email", "tr": "E-posta", "uk": "Ел. пошта", "ro": "E-mail", "sv": "E-post", "ar": "بريد",
	},
	"id": {
		"de": "Ausweis", "en": "ID document", "es": "Documento de identidad", "pt": "Documento de identidade",
		"fr": "Pièce d'identité", "it": "Documento d'identità", "nl": "Identiteitsbewijs", "da": "ID-dokument",
		"pl": "Dokument tożsamości", "ru": "Удостоверение", "cs": "Průkaz", "hu": "Igazolvány",
		"zh": "证件", "ja": "身分証", "ko": "신분증", "hi": "पहचान पत्र", "ne": "परिचय पत्र",
		"el": "Ταυτότητα", "tr": "Kimlik belgesi", "uk": "Посвідчення", "ro": "Act de identitate",
		"sv": "ID-handling", "ar": "وثيقة هوية",
	},
	"bank": {
		"de": "Kontoauszug", "en": "Bank statement", "es": "Extracto bancario", "pt": "Extrato bancário",
		"fr": "Relevé bancaire", "it": "Estratto conto", "nl": "Rekeningafschrift", "da": "Kontoudtog",
		"pl": "Wyciąg bankowy", "ru": "Выписка", "cs": "Výpis z účtu", "hu": "Bankkivonat",
		"zh": "银行对账单", "ja": "取引明細書", "ko": "은행명세서", "hi": "बैंक स्टेटमेंट", "ne": "बैंक स्टेटमेन्ट",
		"el": "Τραπεζικό αντίγραφο", "tr": "Hesap özeti", "uk": "Виписка", "ro": "Extras de cont",
		"sv": "Kontoutdrag", "ar": "كشف حساب",
	},
	"recruiting": {
		"de": "Bewerbung", "en": "Recruiting", "es": "Reclutamiento", "pt": "Recrutamento",
		"fr": "Recrutement", "it": "Recruiting", "nl": "Werving", "da": "Rekruttering",
		"pl": "Rekrutacja", "ru": "Рекрутинг", "cs": "Nábor", "hu": "Toborzás",
		"zh": "招聘", "ja": "採用", "ko": "채용", "hi": "भर्ती", "ne": "भर्ती",
		"el": "Στελέχωση", "tr": "İşe alım", "uk": "Рекрутинг", "ro": "Recrutare",
		"sv": "Rekrytering", "ar": "توظيف",
	},
	"tax": {
		"de": "Steuer", "en": "Tax", "es": "Impuesto", "pt": "Imposto",
		"fr": "Fiscal", "it": "Fiscale", "nl": "Belasting", "da": "Skat",
		"pl": "Podatek", "ru": "Налог", "cs": "Daně", "hu": "Adó",
		"zh": "税务", "ja": "税務", "ko": "세금", "hi": "कर", "ne": "कर",
		"el": "Φορολογία", "tr": "Vergi", "uk": "Податок", "ro": "Fiscal",
		"sv": "Skatt", "ar": "ضريبة",
	},
	"document": {
		"de": "Dokument", "en": "Document", "es": "Documento", "pt": "Documento", "fr": "Document",
		"it": "Documento", "nl": "Document", "da": "Dokument", "pl": "Dokument", "ru": "Документ",
		"cs": "Dokument", "hu": "Dokumentum", "zh": "文档", "ja": "文書", "ko": "문서", "hi": "दस्तावेज़", "ne": "कागजात",
		"el": "Έγγραφο", "tr": "Belge", "uk": "Документ", "ro": "Document", "sv": "Dokument", "ar": "مستند",
	},
}

func labelFor(lang, kind string) string {
	if m := titleLabels[kind]; m != nil {
		if v := m[lang]; v != "" {
			return v
		}
		if v := m["en"]; v != "" {
			return v
		}
	}
	return kind
}

func toWord(lang string) string {
	switch lang {
	case "de":
		return "an"
	case "es", "pt":
		return "a"
	case "fr":
		return "à"
	case "it":
		return "a"
	case "nl":
		return "aan"
	case "da":
		return "til"
	case "pl":
		return "dla"
	case "ru":
		return "для"
	case "cs":
		return "pro"
	case "hu":
		return "–"
	case "zh":
		return "致"
	case "ja":
		return "宛"
	case "ko":
		return "→"
	case "el":
		return "προς"
	case "tr":
		return "→"
	case "uk":
		return "для"
	case "ro":
		return "către"
	case "sv":
		return "till"
	case "ar":
		return "إلى"
	case "hi", "ne":
		return "→"
	default:
		return "to"
	}
}

func cleanTitle(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
