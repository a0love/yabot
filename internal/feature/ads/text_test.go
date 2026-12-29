package ads

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-telegram/bot/models"
)

func TestTextOfEveryKindOfMessage(t *testing.T) {
	for name, test := range map[string]struct{ message, want string }{
		"text":    {`{"text":"hello"}`, "hello"},
		"caption": {`{"caption":"hello","caption_entities":[{"type":"text_link","url":"https://a.example"}],"photo":[]}`, "hello\nhttps://a.example"},
		"nothing": {`{"photo":[],"location":{"latitude":1,"longitude":1}}`, ""},
		"link": {`{"text":"hello https://a.example","entities":[{"type":"text_link","url":"https://b.example/"},{"type":"bold"},
			{"type":"text_link","url":"https://b.example/"},{"type":"text_link","url":"https://a.example"}]}`,
			"hello https://a.example\nhttps://b.example/"},
		"checklist": {`{"checklist":{"title":"Title","tasks":[{"id":1,"text":"one","text_entities":[{"type":"text_link","url":"https://a.example"}]},
			{"id":2,"text":"two"}]}}`, "Title\none\ntwo\nhttps://a.example"},
		"added task": {`{"checklist_tasks_added":{"checklist_message":{"text":"old"},"tasks":[{"id":3,"text":"three"}]}}`, "three"},
		"poll": {`{"poll":{"question":"Why?","description":"Details","options":[{"text":"one"},{"text":"two"}],"explanation":"Because"}}`,
			"Why?\nDetails\none\ntwo\nBecause"},
		"added option": {`{"poll_option_added":{"option_persistent_id":"3","option_text":"three"}}`, "three"},
		"venue":        {`{"venue":{"title":"Shop","address":"Street 1"},"location":{"latitude":1,"longitude":1}}`, "Shop\nStreet 1"},
		"game":         {`{"game":{"title":"Game","description":"About","text":"Scores"}}`, "Game\nAbout\nScores"},
		"giveaway":     {`{"giveaway":{"chats":[],"prize_description":"Prize"}}`, "Prize"},
		"invoice":      {`{"invoice":{"title":"Goods","description":"Cheap"}}`, "Goods\nCheap"},
		"story":        {`{"story":{"chat":{"id":-1001,"type":"channel","title":"Shop"},"id":1}}`, "Shop"},
		"buttons": {`{"text":"hello","reply_markup":{"inline_keyboard":[[{"text":"Join","url":"https://a.example"}],[{"text":"More","callback_data":"x"}]]}}`,
			"hello\nJoin\nMore\nhttps://a.example"},
		"quote from elsewhere": {`{"text":"up","external_reply":{"origin":{"type":"channel","date":1,"chat":{"id":-1001,"type":"channel"},"message_id":1},
			"poll":{"question":"Why?","options":[]}},"quote":{"text":"quoted","position":0,"entities":[{"type":"text_link","url":"https://a.example"}]}}`,
			"up\nquoted\nWhy?\nhttps://a.example"},
		"rich quote from elsewhere": {`{"text":"up","external_reply":{"origin":{"type":"hidden_user","date":1,"sender_user_name":"x"}},
			"quote":{"text":"","position":0,"rich_texts":["quoted ",{"type":"bold","text":"part"}]}}`, "up\nquoted part"},
		"quote from the group": {`{"text":"up","reply_to_message":{"message_id":1,"date":1,"chat":{"id":1,"type":"group"},"text":"old"},"quote":{"text":"old","position":0}}`, "up"},
		"quote from another topic": {`{"text":"is this spam?","chat":{"id":-1001,"type":"supergroup"},"external_reply":{"origin":{"type":"user","date":1,
			"sender_user":{"id":5}},"chat":{"id":-1001,"type":"supergroup"},"poll":{"question":"Why?","options":[]}},"quote":{"text":"quoted","position":0}}`,
			"is this spam?"},
		"options of others": {`{"from":{"id":1},"poll":{"question":"Why?","options":[{"text":"one"},{"text":"mine","added_by_user":{"id":1}},
			{"text":"theirs","added_by_user":{"id":2}},{"text":"of a channel","added_by_user":{"id":1},"added_by_chat":{"id":-1,"type":"channel"}}]}}`,
			"Why?\none\nmine"},
		"options of others, forwarded": {`{"from":{"id":1},"forward_origin":{"type":"hidden_user","date":1,"sender_user_name":"x"},
			"poll":{"question":"Why?","options":[{"text":"theirs","added_by_user":{"id":2}}]}}`, "Why?\ntheirs"},
		"options of others, from elsewhere": {`{"from":{"id":1},"text":"up","external_reply":{"origin":{"type":"hidden_user","date":1,"sender_user_name":"x"},
			"poll":{"question":"Why?","options":[{"text":"theirs","added_by_user":{"id":2}}]}}}`, "up\nWhy?\ntheirs"},
		"giveaway winners": {`{"giveaway_winners":{"winners":[],"prize_description":"Prize"}}`, "Prize"},
		"text to copy":     {`{"text":"hello","reply_markup":{"inline_keyboard":[[{"text":"Copy","copy_text":{"text":"@shop"}}]]}}`, "hello\nCopy\n@shop"},
		"rich text to copy": {`{"rich_message":{"blocks":[{"type":"buttons","buttons":[{"text":"Copy","copy_text":{"text":"@shop"}}],"align":"left"}]}}`,
			"Copy\n@shop"},
		"rich": {`{"rich_message":{"blocks":[
			{"type":"heading","text":"Title","size":1},
			{"type":"paragraph","text":["plain ",{"type":"bold","text":["bold ",{"type":"url","text":"link","url":"https://a.example"}]}," end"]},
			{"type":"divider"},
			{"type":"list","items":[{"label":"1","blocks":[{"type":"paragraph","text":"item"}]}]},
			{"type":"table","cells":[[{"text":"cell","align":"left","valign":"top"}]],"caption":"table"},
			{"type":"buttons","buttons":[{"text":"Join","url":"https://b.example"}],"align":"left"}]}}`,
			"Title\nplain bold link end\nitem\ncell\ntable\nJoin\nhttps://a.example\nhttps://b.example"},
		"too long": {`{"text":"` + strings.Repeat("价", maxTextRunes+1) + `"}`, strings.Repeat("价", maxTextRunes)},
		"too long with a link": {`{"text":"` + strings.Repeat("价", maxTextRunes) + `","entities":[{"type":"text_link","url":"https://a.example"}]}`,
			strings.Repeat("价", maxTextRunes-18) + "\nhttps://a.example"},
	} {
		t.Run(name, func(t *testing.T) {
			var m models.Message
			if err := json.Unmarshal([]byte(test.message), &m); err != nil {
				t.Fatal(err)
			}
			if got := textOf(&m); got != test.want {
				t.Errorf("text = %q, want %q", got, test.want)
			}
		})
	}
}

func TestChecklistsAreChecked(t *testing.T) {
	f := newFixture(t)
	f.send(group, newcomer, models.Message{Checklist: &models.Checklist{Title: "Today", Tasks: []models.ChecklistTask{{ID: 1, Text: "buy here"}}}})
	f.settle()
	requireEqual(t, "records", f.rows(`SELECT content || ' ' || kind || ' ' || text FROM ad_records`), []string{"text ad Today\nbuy here"})
}

func TestBodyLeavesOutLinksAndButtons(t *testing.T) {
	m := models.Message{
		Text: "hello", Entities: []models.MessageEntity{{URL: "https://a.example"}},
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{{Text: "Join"}}}},
	}
	if got := bodyOf(&m); got != "hello" {
		t.Errorf("body = %q, want only the text", got)
	}
}

func TestLinksAreBounded(t *testing.T) {
	m := models.Message{Text: "hello"}
	for i := range 3000 {
		m.Entities = append(m.Entities, models.MessageEntity{URL: fmt.Sprintf("https://%d.example/%s", i, strings.Repeat("x", 2000))})
	}
	text := textOf(&m)
	if n := utf8.RuneCountInString(text); n > maxTextRunes || !strings.HasPrefix(text, "hello\nhttps://0.example/") {
		t.Errorf("%d characters, starting with %.30q", n, text)
	}
}

func TestStickersAndContactsAreCheckedWithTheirButtons(t *testing.T) {
	button := &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{{Text: "buy here", URL: "https://a.example"}}}}
	for name, test := range map[string]struct {
		message models.Message
		want    string
	}{
		"sticker":                  {models.Message{Sticker: &models.Sticker{SetName: "cats"}, ReplyMarkup: button}, "sticker ad Title of cats\nbuy here\nhttps://a.example"},
		"sticker of a deleted set": {models.Message{Sticker: &models.Sticker{SetName: "gone"}, ReplyMarkup: button}, "sticker ad buy here\nhttps://a.example"},
		"lone sticker":             {models.Message{Sticker: &models.Sticker{}, ReplyMarkup: button}, "text ad buy here\nhttps://a.example"},
		"contact":                  {models.Message{Contact: &models.Contact{FirstName: "Mika"}, ReplyMarkup: button}, "contact ad Mika\nbuy here\nhttps://a.example"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.telegram.titles = map[string]string{"cats": "Title of cats"}
			f.send(group, newcomer, test.message)
			f.settle()
			requireEqual(t, "records", f.rows(`SELECT content || ' ' || kind || ' ' || text FROM ad_records`), []string{test.want})
		})
	}
}

func TestAddedOptionsAreHeldAgainstWhoAddedThem(t *testing.T) {
	f := newFixture(t)
	f.send(group, newcomer, models.Message{PollOptionAdded: &models.PollOptionAdded{OptionText: "buy here"}})
	f.send(group, regular, models.Message{Poll: &models.Poll{Question: "Why?", Options: []models.PollOption{{Text: "buy here", AddedByUser: user(newcomer)}}}})
	f.settle()
	requireEqual(t, "records", f.rows(`SELECT user_id || ' ' || kind || ' ' || text FROM ad_records`), []string{"7001 ad buy here"})
}
