package i18n

import (
	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func (*DefaultTranslator) Welcome(isPro bool, ad string) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()
	
	builder.Textln("Hello!")
	builder.EOL()
	builder.Textln("You can contact us using this bot")

	if !isPro {
		builder.EOL()
		builder.Italicln("This bot was made by @TopicgramMessager")

		if ad != "" {
			builder.Textln("────────────")
			builder.Italicln("Advertise:")
			builder.Italic(ad)
		}
	}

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

func (*DefaultTranslator) Sender(user *botapi.User) (text string, entities []botapi.MessageEntity) {
	name := user.FirstName
	if user.LastName != "" {
		name += " " + user.LastName
	}

	builder := formatter.NewBuilder()

	builder.Textln("Sender")
	builder.Text("UserID ").Codeln(user.ID)
	builder.Text("Name ").Codeln(name)
	if user.UserName != "" {
		builder.Textfln("Username @%s", user.UserName)
	}

	return builder.Build()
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
