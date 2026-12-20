package i18n

import (
	"Badelgram/model"
	"fmt"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func defaultWordListName(kind model.WordList) string {
	if kind == model.WordListBan {
		return "ban words"
	}
	return "risk words"
}

func defaultWordReason(reason string) string {
	if reason == "" {
		return ""
	}
	return " · Reason \"" + reason + "\""
}

func (*DefaultTranslator) CommandDescription_WordList(kind model.WordList) string {
	if kind == model.WordListBan {
		return "List ban words"
	}
	return "List risk words"
}

func (*DefaultTranslator) CommandDescription_WordAdd(kind model.WordList) string {
	if kind == model.WordListBan {
		return "Add ban word or update reason · term | reason"
	}
	return "Add risk word or update reason · term | reason"
}

func (*DefaultTranslator) CommandDescription_WordDel(kind model.WordList) string {
	if kind == model.WordListBan {
		return "Remove ban word"
	}
	return "Remove risk word"
}

func (*DefaultTranslator) CommandDescription_TopicId() string {
	return "Show current topic ID"
}

func (*DefaultTranslator) CommandDescription_Approve() string {
	return "Approve pending verification"
}

func (*DefaultTranslator) Management_AdminOnly() string {
	return "Only the group owner or administrators can use this. Please act under your personal identity."
}

func (*DefaultTranslator) Management_TopicId(threadID int) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textf("Current topic ID is %d. Use a dedicated topic as the review area.", threadID)

	return builder.Build()
}

func (*DefaultTranslator) Management_ApproveUsage() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("Use ").Code("/approve <user_id>").Text(" in the review topic, or tap the review card.")

	return builder.Build()
}

func (*DefaultTranslator) Management_AutoBanned(term string, reason string, userID int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textfln("Auto banned · Matched ban word \"%s\"%s", term, defaultWordReason(reason))
	builder.Textfln("User ID %d", userID)
	builder.Text("To unban, send ").Codef("/unban %d", userID).Text(" in the General topic")

	return builder.Build()
}

func (*DefaultTranslator) Review_AdminOnly() string {
	return "Only administrators can review."
}

func (*DefaultTranslator) Review_InvalidCard() string {
	return "Invalid review card."
}

func (*DefaultTranslator) Review_LoadFailed() string {
	return "Unable to load the verification, please try again later."
}

func (*DefaultTranslator) Review_NotPending() string {
	return "No matching pending verification."
}

func (*DefaultTranslator) Review_SaveFailed() string {
	return "Failed to save, please try again later."
}

func (*DefaultTranslator) Review_Approved(userID int64) string {
	return fmt.Sprintf("Approved verification of user %d.", userID)
}

func (*DefaultTranslator) WordList_Page(kind model.WordList, prefix string, words []model.Word, page int, pages int, total int) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	title := "Risk words"
	if kind == model.WordListBan {
		title = "Ban words"
	}
	builder.Textfln("%s · %d total · Page %d/%d", title, total, page, pages)
	for _, word := range words {
		builder.Textf("\n• %s%s", word.Term, defaultWordReason(word.Reason))
	}
	builder.EOL().EOL()
	builder.Codef("/%sadd term | reason", prefix).Textln(" (reason optional)")
	builder.Codefln("/%sdel term", prefix)
	builder.Codef("/%slist page", prefix)

	return builder.Build()
}

func (*DefaultTranslator) WordList_InvalidTerm() string {
	return "Please provide a single-line term of at most 100 characters."
}

func (*DefaultTranslator) WordList_ReasonTooLong() string {
	return "Reason must be at most 200 characters."
}

func (*DefaultTranslator) WordList_NotFound() string {
	return "Term not found."
}

func (*DefaultTranslator) WordList_DeleteFailed() string {
	return "Failed to delete, please check the database."
}

func (*DefaultTranslator) WordList_Deleted(kind model.WordList) string {
	return "Removed from " + defaultWordListName(kind) + "."
}

func (*DefaultTranslator) WordList_Exists() string {
	return "The term is already in the list."
}

func (*DefaultTranslator) WordList_UpdateFailed() string {
	return "Failed to update, please check the database."
}

func (*DefaultTranslator) WordList_ReasonUpdated(kind model.WordList) string {
	return "Updated the reason in " + defaultWordListName(kind) + "."
}

func (*DefaultTranslator) WordList_AddFailed() string {
	return "Failed to add, please check the database."
}

func (*DefaultTranslator) WordList_Added(kind model.WordList) string {
	return "Added to " + defaultWordListName(kind) + "."
}
