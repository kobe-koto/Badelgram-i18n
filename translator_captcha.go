package i18n

import (
	"Badelgram/model"
	"time"

	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*DefaultTranslator) CaptchaMath(duration time.Duration, problem string) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Italicfln("Please complete the following math problem and select the correct answer within %d seconds:", duration/time.Second)
	builder.Italic(problem)

	return builder
}

func (*DefaultTranslator) CaptchaRiskNotice(contentRisk bool) string {
	if contentRisk {
		return "Your chat content triggered risk control rules. Please complete verification to continue the conversation."
	}
	return "Your account characteristics triggered risk control rules. Please complete verification to continue the conversation."
}

func (*DefaultTranslator) CaptchaMiniApp(seconds int) *formatter.Builder {
	builder := formatter.NewBuilder()

	builder.Textf("Verify within %d seconds using any available method. Send ", seconds)
	builder.Code("/retry").Text(" after expiry.")

	return builder
}

func (*DefaultTranslator) CaptchaMiniAppButton() string {
	return "Open verification"
}

func (*DefaultTranslator) CaptchaRetry(failed bool) *formatter.Builder {
	builder := formatter.NewBuilder()

	if failed {
		builder.Text("Verification failed or expired. Send ").Code("/retry").Text(" or resend your message to try again.")
	} else {
		builder.Text("Please finish verification first. Send ").Code("/retry").Text(" once the challenge expires.")
	}

	return builder
}

func (*DefaultTranslator) BanNotice(reason model.BanReason) string {
	switch reason {
	case model.BanReasonContent:
		return "You have been banned because your chat content triggered risk control rules."
	case model.BanReasonAdmin:
		return "You have been banned by the administrator."
	}
	return "You have been banned because your chat content or account characteristics triggered risk control rules."
}

func (*DefaultTranslator) Unbanned() string {
	return "The administrator has unbanned you. You can send messages again."
}
