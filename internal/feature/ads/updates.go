package ads

import (
	"cmp"
	"strings"
	"time"

	"github.com/go-telegram/bot/models"

	"github.com/a0love/yabot/internal/tenant/peerlist"
)

func joinedOrLeft(change *models.ChatMemberUpdated) bool {
	return isGroup(change.Chat.Type) && memberOf(change) != nil && isPresent(&change.OldChatMember) != isPresent(&change.NewChatMember)
}

func isGroup(t models.ChatType) bool {
	return t == models.ChatTypeGroup || t == models.ChatTypeSupergroup
}

func isPresent(m *models.ChatMember) bool {
	switch m.Type {
	case models.ChatMemberTypeOwner, models.ChatMemberTypeAdministrator, models.ChatMemberTypeMember:
		return true
	case models.ChatMemberTypeRestricted:
		return m.Restricted.IsMember
	default:
		return false
	}
}

type content string

const (
	plainText    content = "text" // Whatever else a message can say.
	stickerTitle content = "sticker"
	contactName  content = "contact"
)

// message holds what a check needs, so that the update is not kept while it waits.
type message struct {
	chatID, userID int64
	id             int
	sentAt         time.Time
	editedAt       int64 // Unix time, or zero.
	name, username string
	content        content
	text           string // For a sticker, the name of its set until the title is looked up.
	more           string // For a sticker, what else the message says.
}

func messageOf(m *models.Message) message {
	content, text, more := contentOf(m)
	return message{
		chatID: m.Chat.ID, userID: m.From.ID, id: m.ID, sentAt: time.Unix(int64(m.Date), 0), editedAt: int64(m.EditDate),
		name: strings.TrimSpace(m.From.FirstName + " " + m.From.LastName), username: m.From.Username, content: content, text: text, more: more,
	}
}

// contentOf leaves out the phone number of a contact, which may be anyone's.
func contentOf(m *models.Message) (kind content, text, more string) {
	text = textOf(m)
	if m.Sticker != nil && m.Sticker.SetName != "" {
		return stickerTitle, m.Sticker.SetName, text
	}
	if m.Contact != nil {
		if name := strings.TrimSpace(m.Contact.FirstName + " " + m.Contact.LastName); name != "" {
			return contactName, strings.TrimSpace(name + "\n" + text), ""
		}
	}
	return plainText, text, ""
}

func messageIn(u *models.Update) *models.Message {
	return cmp.Or(u.Message, u.EditedMessage)
}

// isCheckable leaves out messages sent as a channel or as the group itself, which have no person to check.
func isCheckable(m *models.Message) bool {
	if m == nil || !isGroup(m.Chat.Type) || m.From == nil || m.From.IsBot || m.SenderChat != nil {
		return false
	}
	_, text, _ := contentOf(m)
	return text != ""
}

func memberOf(change *models.ChatMemberUpdated) *models.User {
	return peerlist.MemberUser(&change.NewChatMember)
}
