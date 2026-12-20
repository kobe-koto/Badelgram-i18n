package translator

import (
	"Badelgram/model"
	"fmt"

	botapi "github.com/OvyFlash/telegram-bot-api"
	formatter "gitlab.com/CoiaPrant/telegram-bot-formatter"
)

func wordListName(kind model.WordList) string {
	if kind == model.WordListBan {
		return "封禁词"
	}
	return "高风险词"
}

func wordReason(reason string) string {
	if reason == "" {
		return ""
	}
	return " · 原因「" + reason + "」"
}

func (*Translator) CommandDescription_WordList(kind model.WordList) string {
	return wordListName(kind) + "列表"
}

func (*Translator) CommandDescription_WordAdd(kind model.WordList) string {
	return "添加" + wordListName(kind) + "或更新原因 · 词组 | 原因"
}

func (*Translator) CommandDescription_WordDel(kind model.WordList) string {
	return "删除" + wordListName(kind)
}

func (*Translator) CommandDescription_TopicId() string {
	return "查看当前话题 ID"
}

func (*Translator) CommandDescription_Approve() string {
	return "通过待审核验证"
}

func (*Translator) Management_AdminOnly() string {
	return "仅群主或管理员可用，请使用个人身份操作。"
}

func (*Translator) Management_TopicId(threadID int) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textf("当前话题 ID 为 %d。请使用独立话题作为审核区。", threadID)

	return builder.Build()
}

func (*Translator) Management_ApproveUsage() (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Text("请在审核话题使用 ").Code("/approve 用户ID").Text("，或直接点击审核卡片。")

	return builder.Build()
}

func (*Translator) Management_AutoBanned(term string, reason string, userID int64) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textfln("已自动封禁 · 命中封禁词「%s」%s", term, wordReason(reason))
	builder.Textfln("用户 ID %d", userID)
	builder.Text("如需解封，请在常规话题发送 ").Codef("/unban %d", userID)

	return builder.Build()
}

func (*Translator) Review_AdminOnly() string {
	return "仅管理员可审核。"
}

func (*Translator) Review_InvalidCard() string {
	return "无效的审核卡片。"
}

func (*Translator) Review_LoadFailed() string {
	return "无法读取验证，请稍后重试。"
}

func (*Translator) Review_NotPending() string {
	return "没有对应的待审核验证。"
}

func (*Translator) Review_SaveFailed() string {
	return "保存失败，请稍后重试。"
}

func (*Translator) Review_Approved(userID int64) string {
	return fmt.Sprintf("已通过用户 %d 的验证。", userID)
}

func (*Translator) WordList_Page(kind model.WordList, prefix string, words []model.Word, page int, pages int, total int) (text string, entities []botapi.MessageEntity) {
	builder := formatter.NewBuilder()

	builder.Textfln("%s · 共 %d 个 · 第 %d/%d 页", wordListName(kind), total, page, pages)
	for _, word := range words {
		builder.Textf("\n• %s%s", word.Term, wordReason(word.Reason))
	}
	builder.EOL().EOL()
	builder.Codef("/%sadd 词组 | 原因", prefix).Textln("（选填）")
	builder.Codefln("/%sdel 词组", prefix)
	builder.Codef("/%slist 页码", prefix)

	return builder.Build()
}

func (*Translator) WordList_InvalidTerm() string {
	return "请提供单行词组，最多 100 个字符。"
}

func (*Translator) WordList_ReasonTooLong() string {
	return "原因最多 200 个字符。"
}

func (*Translator) WordList_NotFound() string {
	return "未找到该词。"
}

func (*Translator) WordList_DeleteFailed() string {
	return "删除失败，请检查数据库。"
}

func (*Translator) WordList_Deleted(kind model.WordList) string {
	return "已删除" + wordListName(kind) + "。"
}

func (*Translator) WordList_Exists() string {
	return "该词已在列表中。"
}

func (*Translator) WordList_UpdateFailed() string {
	return "更新失败，请检查数据库。"
}

func (*Translator) WordList_ReasonUpdated(kind model.WordList) string {
	return "已更新" + wordListName(kind) + "的原因。"
}

func (*Translator) WordList_AddFailed() string {
	return "添加失败，请检查数据库。"
}

func (*Translator) WordList_Added(kind model.WordList) string {
	return "已添加" + wordListName(kind) + "。"
}
