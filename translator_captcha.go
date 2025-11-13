package i18n

import (
	"time"

	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*DefaultTranslator) CaptchaMath(duration time.Duration, problem string) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Italicfln("Please complete the following math problem and select the correct answer within %d seconds:", duration/time.Second)
	builder.Italic(problem)

	return builder
}
