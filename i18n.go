package i18n

import (
	"Badelgram/model"
	"strings"
	"sync"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

type (
	LanguageCode = string

	Translator interface {
		embeddedCheck()

		CommandDescription_Ban() string
		CommandDescription_Unban() string
		CommandDescription_Terminate() string

		CommandUsage_Ban() (text string, entities []botapi.MessageEntity)
		CommandUsage_Unban() (text string, entities []botapi.MessageEntity)
		CommandUsage_Terminate() (text string, entities []botapi.MessageEntity)

		Error() (text string, entities []botapi.MessageEntity)
		Error_Database() (text string, entities []botapi.MessageEntity)
		Error_TopicRequired() (text string, entities []botapi.MessageEntity)
		Error_UnknwonCommand() (text string, entities []botapi.MessageEntity)
		Error_UnsupportedMessage() (text string, entities []botapi.MessageEntity)
		Error_ForwardForbidden() (text string, entities []botapi.MessageEntity)
		Error_FailedToCreateTopic(forUser bool) (text string, entities []botapi.MessageEntity)
		Error_FailedToEdit() (text string, entities []botapi.MessageEntity)

		Welcome() (text string, entities []botapi.MessageEntity)
		Captcha(description *formatter.Builder) (text string, entities []botapi.MessageEntity)
		CaptchaNotCompleted() (text string, entities []botapi.MessageEntity)
		CaptchaFailed() (text string, entities []botapi.MessageEntity)
		CaptchaCompleted() (text string, entities []botapi.MessageEntity)
		Banned() (text string, entities []botapi.MessageEntity)
		Terminated() (text string, entities []botapi.MessageEntity)

		Sender(user *botapi.User, chat *botapi.ChatFullInfo) (text string, entities []botapi.MessageEntity, markup any)
		CaptchaNotify() (text string, entities []botapi.MessageEntity)
		CaptchaCompletedNotify(method model.VerificationMethod) (text string, entities []botapi.MessageEntity)
		VerificationMethod(method model.VerificationMethod) string
		Success() (text string, entities []botapi.MessageEntity)
		Blocked(user_id int64) (text string, entities []botapi.MessageEntity)
		BanUser(user_id int64) (text string, entities []botapi.MessageEntity)
		UnbanUser(user_id int64) (text string, entities []botapi.MessageEntity)

		/* For captcha */
		CaptchaMath(duration time.Duration, problem string) *formatter.Builder
	}
)

var (
	mutex       sync.RWMutex
	translators = make(map[LanguageCode]Translator)
)

func RegisterTranslator(code LanguageCode, translator Translator) {
	mutex.Lock()
	defer mutex.Unlock()

	translators[code] = translator
}

func GetOrDefault(code LanguageCode) Translator {
	mutex.RLock()
	defer mutex.RUnlock()

	if translator, ok := translators[code]; ok {
		return translator
	}

	if strings.Contains(code, "-") {
		code, _, _ = strings.Cut(code, "-")

		if translator, ok := translators[code]; ok {
			return translator
		}
	}

	return defaultTranslator
}

func Range(f func(code LanguageCode, translator Translator)) {
	f("", defaultTranslator)

	mutex.RLock()
	defer mutex.RUnlock()

	for code, translator := range translators {
		f(code, translator)
	}
}
