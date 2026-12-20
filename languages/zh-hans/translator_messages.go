package translator

import (
	"Badelgram/model"
	"strings"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*Translator) Welcome() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()
	builder.Textln("你好!")
	builder.EOL()
	builder.Textln("你可以使用此 Bot 与我们联系")

	return builder.Build()
}

func (*Translator) Captcha(description *formatter.Builder) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicln("我们怀疑您可能是机器人, 请证明您是人类")
	builder.EOL()
	builder.AppendBuilder(description)

	return builder.Build()
}

func (*Translator) CaptchaNotCompleted() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("您没有完成验证码 (或验证失败)")
	builder.Textln("无法继续和我们对话")
	builder.Text("如有疑问请联系管理员")

	return builder.Build()
}

func (*Translator) CaptchaFailed() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("验证过期或失败")
	builder.Italic("如有疑问请联系管理员")

	return builder.Build()
}

func (*Translator) CaptchaCompleted() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("验证通过")
	builder.Italic("请重新发送最后一条消息")

	return builder.Build()
}

func (*Translator) Banned() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("你已被永久封禁")

	return builder.Build()
}

func (*Translator) Terminated() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("管理员已终止会话")
	builder.Text("你可以发送新消息来创建新会话")

	return builder.Build()
}

func (*Translator) Sender(user *botapi.User, chat *botapi.ChatFullInfo) (text string, entities []botapi.MessageEntity, markup any) {
	name := user.FirstName
	if user.LastName != "" {
		name += " " + user.LastName
	}

	builder := formatter.NewBuilder()

	builder.Textln("个人资料")
	builder.Text("用户ID ").Codeln(user.ID)
	builder.Text("昵称 ").Codeln(name)
	if chat.EmojiStatusCustomEmojiID != "" {
		builder.Text("状态 ").CustomEmojiln(chat.EmojiStatusCustomEmojiID, "￼")
	}
	if len(chat.ActiveUsernames) > 0 {
		usernames := make([]string, 0, len(chat.ActiveUsernames))
		for _, username := range chat.ActiveUsernames {
			usernames = append(usernames, "@"+username)
		}

		builder.Textln("用户名 ", strings.Join(usernames, " "))
	}
	if chat.Bio != "" {
		builder.Textln("简介").Preln(chat.Bio)
	}
	if chat.BusinessOpeningHours != nil {
		builder.Text("时区 ").Codeln(chat.BusinessOpeningHours.TimeZoneName)
	}
	if chat.PersonalChat != nil {
		builder.Text("频道 ").Linkfln(formatter.ChatURL(chat.PersonalChat), "%s (@%s)", chat.PersonalChat.Title, chat.PersonalChat.UserName)
	}
	if user.IsPremium {
		builder.Text("大会员 ").Codeln("是")
	}
	if chat.HasRestrictedVoiceAndVideoMessages {
		builder.Text("语音/视频类消息 ").Codeln("不允许")
	}

	text, entities = builder.Build()
	if !chat.HasPrivateForwards {
		markup = botapi.NewInlineKeyboardMarkup(
			botapi.NewInlineKeyboardRow(
				botapi.NewInlineKeyboardButtonURL("个人资料", formatter.UserURL(user)),
			),
		)
	}
	return
}

func (*Translator) Success() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("操作成功")

	return builder.Build()
}

func (*Translator) CaptchaNotify() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicln("此用户正在进行人机验证")
	builder.Italicln("验证成功后, 系统将发送通知")
	builder.EOL()
	builder.Italicln("如果长时间没有收到通知, 则表示验证失败")
	builder.Italicln("您可以使用 /terminate 命令终止当前聊天")
	builder.EOL()
	builder.Italic("回复此聊天将自动标记该用户为已通过验证")

	return builder.Build()
}

func (translator *Translator) CaptchaCompletedNotify(method model.VerificationMethod) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicf("此用户已通过验证（%s）", translator.VerificationMethod(method))

	return builder.Build()
}

func (*Translator) VerificationMethod(method model.VerificationMethod) string {
	switch method {
	case model.VerificationMethodMath:
		return "私聊数学题"
	case model.VerificationMethodSudoku:
		return "Mini App 数独"
	case model.VerificationMethodTurnstile:
		return "Mini App Cloudflare Turnstile"
	case model.VerificationMethodBiometrics:
		return "Mini App 生物识别"
	case model.VerificationMethodReviewButton:
		return "管理员审核卡片放行"
	case model.VerificationMethodReviewCommand:
		return "管理员 /approve 放行"
	case model.VerificationMethodAdminReply:
		return "管理员回复放行"
	}
	return "未知方式"
}

func (translator *Translator) ReviewCard(card model.ReviewCard) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	switch card.Status {
	case model.ReviewStatusPending:
		builder.Text("待审核")
	case model.ReviewStatusSaveFailed:
		builder.Text("保存失败，请用 ").Codef("/approve %d", card.UserId)
	case model.ReviewStatusPassed:
		builder.Textf("已通过（%s）", translator.VerificationMethod(card.Method))
	case model.ReviewStatusRechallenged:
		builder.Text("已重新出题")
	case model.ReviewStatusExpired:
		builder.Text("已超时，仍可审批")
	case model.ReviewStatusFailed:
		builder.Text("验证未通过，仍可审批")
	case model.ReviewStatusBanned:
		builder.Text("已封禁")
	}

	reason := "首次验证"
	if card.RiskTerm != "" {
		reason = "命中高风险词「" + card.RiskTerm + "」"
		reason += wordReason(card.RiskReason)
	}
	name := card.Name
	if name == "" {
		name = "未知"
	}
	username := "未设置或不可用"
	if card.Username != "" {
		username = "@" + card.Username
	}
	builder.Textf(" · %s\n昵称：%s\n用户名：%s\n用户 ID %d", reason, name, username, card.UserId)

	return builder.Build()
}

func (*Translator) ReviewApproveButton() string {
	return "✓ 通过"
}

func (*Translator) ReviewProfileButton() string {
	return "查看用户"
}

func (*Translator) Blocked(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("用户 ").Code(user_id).Text(" 已屏蔽此 Bot")

	return builder.Build()
}

func (*Translator) BanUser(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("用户 ").Code(user_id).Text(" 已被永久封禁")

	return builder.Build()
}

func (*Translator) UnbanUser(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("用户 ").Code(user_id).Text(" 已被解封")

	return builder.Build()
}
