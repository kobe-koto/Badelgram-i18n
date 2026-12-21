package translator

import (
	"Badelgram/model"
	"time"

	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*Translator) CaptchaMath(duration time.Duration, problem string) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Italicfln("请在 %d 秒内完成以下数学问题并选择正确的答案:", duration/time.Second)
	builder.Italic(problem)

	return builder
}

func (*Translator) CaptchaRiskNotice(contentRisk bool) string {
	if contentRisk {
		return "由于聊天内容触发风控规则，需要完成验证后才能继续对话。"
	}
	return "由于账号特征触发风控规则，需要完成验证后才能继续对话。"
}

func (*Translator) CaptchaMiniApp(seconds int) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Textf("请选择任意可用方式，在 %d 秒内完成验证。超时后发送 ", seconds)
	builder.Code("/retry").Text(" 可重试。")

	return builder
}

func (*Translator) CaptchaMiniAppButton() string {
	return "打开验证"
}

func (*Translator) CaptchaRetry(failed bool) *formatter.Builder {
	builder := formatter.NewBuilder()

	if failed {
		builder.Text("验证失败或已超时，发送 ").Code("/retry").Text(" 或重发消息即可重新验证。")
	} else {
		builder.Text("请先完成验证。超时后可发送 ").Code("/retry").Text(" 重新验证。")
	}

	return builder
}

func (*Translator) BanNotice(reason model.BanReason) string {
	switch reason {
	case model.BanReasonContent:
		return "由于聊天内容触发风控规则，你已被封禁。"
	case model.BanReasonAdmin:
		return "你已被管理员封禁。"
	}
	return "由于聊天内容或账号特征触发风控规则，你已被封禁。"
}

func (*Translator) Unbanned() string {
	return "管理员已解除你的封禁，你可以重新发送消息了。"
}
