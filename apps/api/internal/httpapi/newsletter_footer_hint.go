package httpapi

import "newsletter/api/internal/model"

// newsletterHTMLFallbackHint is the localized footer sentence pointing readers
// to the public HTML version of a newsletter. The sentence is Before + Link +
// After, where Link is the clickable part.
type newsletterHTMLFallbackHint struct {
	Before        string
	Link          string
	After         string
	TextSeparator string
}

var newsletterHTMLFallbackHints = map[model.LanguageCode]newsletterHTMLFallbackHint{
	model.LanguageEnglish: {
		Before:        "If the content of this email is not displayed properly, click ",
		Link:          "here",
		TextSeparator: ": ",
	},
	model.LanguageFrench: {
		Before:        "Si le contenu de cet e-mail ne s'affiche pas correctement, cliquez ",
		Link:          "ici",
		TextSeparator: " : ",
	},
	model.LanguageGerman: {
		Before:        "Wenn der Inhalt dieser E-Mail nicht richtig angezeigt wird, klicken Sie ",
		Link:          "hier",
		TextSeparator: ": ",
	},
	model.LanguageSpanish: {
		Before:        "Si el contenido de este correo no se muestra correctamente, haga clic ",
		Link:          "aquí",
		TextSeparator: ": ",
	},
	model.LanguageItalian: {
		Before:        "Se il contenuto di questa email non viene visualizzato correttamente, clicca ",
		Link:          "qui",
		TextSeparator: ": ",
	},
	model.LanguageJapanese: {
		Before:        "このメールの内容が正しく表示されない場合は、",
		Link:          "こちら",
		After:         "をクリックしてください。",
		TextSeparator: " ",
	},
	model.LanguageChinese: {
		Before:        "如果此邮件内容显示不正常，请点击",
		Link:          "这里",
		After:         "。",
		TextSeparator: " ",
	},
}

func newsletterHTMLFallbackHintFor(language model.LanguageCode) newsletterHTMLFallbackHint {
	if hint, ok := newsletterHTMLFallbackHints[language]; ok {
		return hint
	}
	return newsletterHTMLFallbackHints[model.LanguageEnglish]
}
