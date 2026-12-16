package translator

import (
	"Badelgram/i18n"
	translator "Badelgram/i18n/languages/zh-hans"
)

func init() {
	i18n.RegisterTranslator("zh", &translator.Translator{})
}
