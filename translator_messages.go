package i18n

import (
	"Badelgram/model"
	"strings"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*DefaultTranslator) Welcome() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("Hello!")
	builder.EOL()
	builder.Textln("You can contact us using this bot")

	return builder.Build()
}

func (*DefaultTranslator) Captcha(description *formatter.Builder) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicln("Are you a human?")
	builder.EOL()
	builder.AppendBuilder(description)

	return builder.Build()
}

func (*DefaultTranslator) CaptchaNotCompleted() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("You have not completed the CAPTCHA (or the verification failed)")
	builder.Textln("Unable to continue the conversation with us")
	builder.Text("If you have any questions, please contact the administrator")

	return builder.Build()
}

func (*DefaultTranslator) CaptchaFailed() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("Verification expired or failed")
	builder.Italic("If you have any questions, please contact the administrator")

	return builder.Build()
}

func (*DefaultTranslator) CaptchaCompleted() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("Verification passed")
	builder.Italic("Please resend the last message")

	return builder.Build()
}

func (*DefaultTranslator) Banned() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("You have been banned forever")

	return builder.Build()
}

func (*DefaultTranslator) Terminated() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textln("The administrator terminated the session")
	builder.Text("You can send a new message to create a new session")

	return builder.Build()
}

func (*DefaultTranslator) Sender(user *botapi.User, chat *botapi.ChatFullInfo) (text string, entities []botapi.MessageEntity, markup any) {
	name := user.FirstName
	if user.LastName != "" {
		name += " " + user.LastName
	}

	builder := formatter.NewBuilder()

	builder.Textln("Profile")
	builder.Text("UserID ").Codeln(user.ID)
	builder.Text("Name ").Codeln(name)
	if chat.EmojiStatusCustomEmojiID != "" {
		builder.Text("Status ").CustomEmojiln(chat.EmojiStatusCustomEmojiID, "￼")
	}
	if len(chat.ActiveUsernames) > 0 {
		usernames := make([]string, 0, len(chat.ActiveUsernames))
		for _, username := range chat.ActiveUsernames {
			usernames = append(usernames, "@"+username)
		}

		builder.Textln("Username ", strings.Join(usernames, " "))
	}
	if chat.Bio != "" {
		builder.Textln("Bio").Preln(chat.Bio)
	}
	if chat.BusinessOpeningHours != nil {
		builder.Text("Timezone ").Codeln(chat.BusinessOpeningHours.TimeZoneName)
	}
	if chat.PersonalChat != nil {
		builder.Text("Channel ").Linkfln(formatter.ChatURL(chat.PersonalChat), "%s (@%s)", chat.PersonalChat.Title, chat.PersonalChat.UserName)
	}
	if user.IsPremium {
		builder.Text("Premium ").Codeln("Yes")
	}
	if chat.HasRestrictedVoiceAndVideoMessages {
		builder.Text("Voice/Video Messages ").Codeln("Disallowed")
	}

	text, entities = builder.Build()
	if !chat.HasPrivateForwards {
		markup = botapi.NewInlineKeyboardMarkup(
			botapi.NewInlineKeyboardRow(
				botapi.NewInlineKeyboardButtonURL("Full Profile", formatter.UserURL(user)),
			),
		)
	}
	return
}

func (*DefaultTranslator) CaptchaNotify() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicln("This user is undergoing human verification.")
	builder.Italicln("The system will send a notification upon successful verification.")
	builder.EOL()
	builder.Italicln("If there is no notification for a long time, the verification has failed.")
	builder.Italicln("You can use /terminate to terminate current chat.")
	builder.EOL()
	builder.Italic("Replying to this chat will automatically mark the user as verified.")

	return builder.Build()
}

func (translator *DefaultTranslator) CaptchaCompletedNotify(method model.VerificationMethod) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Italicf("User passed the verification via %s.", translator.VerificationMethod(method))

	return builder.Build()
}

func (*DefaultTranslator) VerificationMethod(method model.VerificationMethod) string {
	switch method {
	case model.VerificationMethodMath:
		return "math captcha"
	case model.VerificationMethodSudoku:
		return "Mini App sudoku"
	case model.VerificationMethodTurnstile:
		return "Mini App Cloudflare Turnstile"
	case model.VerificationMethodBiometrics:
		return "Mini App biometrics"
	case model.VerificationMethodReviewButton:
		return "admin approval (review card)"
	case model.VerificationMethodReviewCommand:
		return "admin approval (/approve)"
	case model.VerificationMethodAdminReply:
		return "admin reply"
	}
	return "unknown method"
}

func (translator *DefaultTranslator) ReviewCard(card model.ReviewCard) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	switch card.Status {
	case model.ReviewStatusPending:
		builder.Text("Pending review")
	case model.ReviewStatusSaveFailed:
		builder.Text("Failed to save, please use ").Codef("/approve %d", card.UserId)
	case model.ReviewStatusPassed:
		builder.Textf("Passed (%s)", translator.VerificationMethod(card.Method))
	case model.ReviewStatusRechallenged:
		builder.Text("New challenge issued")
	case model.ReviewStatusExpired:
		builder.Text("Expired, can still be approved")
	case model.ReviewStatusFailed:
		builder.Text("Verification failed, can still be approved")
	case model.ReviewStatusBanned:
		builder.Text("Banned")
	}

	reason := "First verification"
	if card.RiskTerm != "" {
		reason = "Matched risk word \"" + card.RiskTerm + "\""
		reason += defaultWordReason(card.RiskReason)
	}
	name := card.Name
	if name == "" {
		name = "Unknown"
	}
	username := "Not set or unavailable"
	if card.Username != "" {
		username = "@" + card.Username
	}
	builder.Textf(" · %s\nName: %s\nUsername: %s\nUser ID %d", reason, name, username, card.UserId)

	return builder.Build()
}

func (*DefaultTranslator) ReviewApproveButton() string {
	return "✓ Approve"
}

func (*DefaultTranslator) ReviewProfileButton() string {
	return "Profile"
}

func (*DefaultTranslator) Success() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("Success")

	return builder.Build()
}

func (*DefaultTranslator) Blocked(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("Bot has been blocked by User ").Code(user_id)

	return builder.Build()
}

func (*DefaultTranslator) BanUser(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("User ").Code(user_id).Text(" has been banned forever")

	return builder.Build()
}

func (*DefaultTranslator) UnbanUser(user_id int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("User ").Code(user_id).Text(" has been unbanned")

	return builder.Build()
}
