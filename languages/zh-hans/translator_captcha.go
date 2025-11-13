package translator

import (
	"time"

	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*Translator) CaptchaMath(duration time.Duration, problem string) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Italicfln("请在 %d 秒内完成以下数学问题并选择正确的答案:", duration/time.Second)
	builder.Italic(problem)

	return builder
}
