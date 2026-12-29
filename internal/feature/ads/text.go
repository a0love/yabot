package ads

import (
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-telegram/bot/models"
)

const (
	// maxTextRunes is the length of the longest plain message. Other kinds can be longer.
	maxTextRunes = 4096
	// maxLinks bounds the work for a message, and maxLinkRunes leaves room for its text.
	maxLinks     = 20
	maxLinkRunes = maxTextRunes / 4
)

// textOf returns all that the sender says in a message, one thing per line, with the addresses behind its links and
// buttons at the end.
func textOf(m *models.Message) string {
	var t texts
	t.addBody(m)
	if m.ReplyMarkup != nil {
		for _, row := range m.ReplyMarkup.InlineKeyboard {
			for _, button := range row {
				t.add(button.Text, nil)
				if button.CopyText != nil {
					t.add(button.CopyText.Text, nil)
				}
				t.addLink(button.URL)
			}
		}
	}
	// What is quoted from the same group, which includes its other topics, was checked when it was sent.
	if from := m.ExternalReply; from != nil && (from.Chat == nil || from.Chat.ID != m.Chat.ID) {
		if quote := m.Quote; quote != nil {
			t.add(quote.Text, quote.Entities)
			if quote.Text == "" {
				t.addRich(quote.RichTexts)
			}
		}
		t.addBody(&models.Message{
			Checklist: from.Checklist, Poll: from.Poll, Venue: from.Venue, Game: from.Game, Giveaway: from.Giveaway,
			GiveawayWinners: from.GiveawayWinners, Invoice: from.Invoice, Story: from.Story,
		})
	}
	return t.join()
}

// bodyOf leaves out buttons, quotes and the addresses behind links.
func bodyOf(m *models.Message) string {
	var t texts
	t.addBody(m)
	t.links = nil
	return t.join()
}

type texts struct{ lines, links []string }

func (t *texts) join() string {
	text := strings.Join(t.lines, "\n")
	var hidden strings.Builder
	for _, link := range t.links {
		if !strings.Contains(text, link) {
			hidden.WriteString("\n" + link)
		}
	}
	links := truncate(hidden.String(), maxLinkRunes)
	return strings.TrimSpace(truncate(text, maxTextRunes-utf8.RuneCountInString(links)) + links)
}

func (t *texts) add(text string, entities []models.MessageEntity) {
	if strings.TrimSpace(text) != "" {
		t.lines = append(t.lines, text)
	}
	for _, entity := range entities {
		t.addLink(entity.URL)
	}
}

func (t *texts) addLink(url string) {
	if url != "" && len(t.links) < maxLinks && !slices.Contains(t.links, url) {
		t.links = append(t.links, url)
	}
}

func (t *texts) addBody(m *models.Message) {
	t.add(m.Text, m.Entities)
	t.add(m.Caption, m.CaptionEntities)
	if m.RichMessage != nil {
		t.addRich(m.RichMessage.Blocks)
	}
	if list := m.Checklist; list != nil {
		t.add(list.Title, list.TitleEntities)
		t.addTasks(list.Tasks)
	}
	if m.ChecklistTasksAdded != nil {
		t.addTasks(m.ChecklistTasksAdded.Tasks)
	}
	if poll := m.Poll; poll != nil {
		t.add(poll.Question, poll.QuestionEntities)
		t.add(poll.Description, poll.DescriptionEntities)
		for _, option := range poll.Options {
			if !isAddedByOther(option, m) {
				t.add(option.Text, option.TextEntities)
			}
		}
		t.add(poll.Explanation, poll.ExplanationEntities)
	}
	if option := m.PollOptionAdded; option != nil {
		t.add(option.OptionText, option.OptionTextEntities)
	}
	if m.Venue != nil {
		t.add(m.Venue.Title, nil)
		t.add(m.Venue.Address, nil)
	}
	if game := m.Game; game != nil {
		t.add(game.Title, nil)
		t.add(game.Description, nil)
		t.add(game.Text, game.TextEntities)
	}
	if m.Giveaway != nil {
		t.add(m.Giveaway.PrizeDescription, nil)
	}
	if m.GiveawayWinners != nil {
		t.add(m.GiveawayWinners.PrizeDescription, nil)
	}
	if m.Invoice != nil {
		t.add(m.Invoice.Title, nil)
		t.add(m.Invoice.Description, nil)
	}
	if m.Story != nil {
		t.add(m.Story.Chat.Title, nil)
	}
}

// isAddedByOther reports whether someone other than the author added the option to a poll of the group itself. It was
// checked as theirs then. Nobody has checked the options of a poll from elsewhere.
func isAddedByOther(option models.PollOption, m *models.Message) bool {
	if m.From == nil || m.ForwardOrigin != nil {
		return false
	}
	return option.AddedByChat != nil || option.AddedByUser != nil && option.AddedByUser.ID != m.From.ID
}

func (t *texts) addTasks(tasks []models.ChecklistTask) {
	for _, task := range tasks {
		t.add(task.Text, task.TextEntities)
	}
}

// addRich takes any part of a rich message.
func (t *texts) addRich(part any) {
	var b strings.Builder
	t.walkRich(&b, reflect.ValueOf(part))
	for line := range strings.Lines(b.String()) {
		t.add(strings.TrimSpace(line), nil)
	}
}

// walkRich relies on the regular structure of the dozens of rich types, all of which have names that start with Rich.
// The other types in them are media, users and the like.
func (t *texts) walkRich(b *strings.Builder, v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			t.walkRich(b, v.Elem())
		}
	case reflect.Slice:
		for i := range v.Len() {
			t.walkRich(b, v.Index(i))
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[models.CopyTextButton]() {
			b.WriteString("\n" + v.FieldByName("Text").String())
			return
		}
		name := v.Type().Name()
		if !strings.HasPrefix(name, "Rich") {
			return
		}
		isInline := strings.HasPrefix(name, "RichText")
		if !isInline {
			b.WriteByte('\n')
		}
		for i := range v.NumField() {
			field := v.Field(i)
			if field.Kind() != reflect.String {
				t.walkRich(b, field)
				continue
			}
			switch fieldName := v.Type().Field(i).Name; {
			case fieldName == "URL":
				t.addLink(field.String())
			case slices.Contains([]string{"PlainText", "AlternativeText", "Expression"}, fieldName):
				b.WriteString(field.String())
			}
		}
		if !isInline {
			b.WriteByte('\n')
		}
	}
}
