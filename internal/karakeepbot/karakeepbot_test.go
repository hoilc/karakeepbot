package karakeepbot

import (
	"context"
	"strings"
	"testing"

	"github.com/Madh93/karakeepbot/internal/config"
	"github.com/Madh93/karakeepbot/internal/logging"
	"github.com/go-telegram/bot/models"
)

func newTestKarakeepBot() *KarakeepBot {
	return &KarakeepBot{
		logger: logging.New(&config.LoggingConfig{Level: "error", Format: "text", Output: "stdout"}),
	}
}

func forwardedChannelMessage(text string, entities ...models.MessageEntity) TelegramMessage {
	return TelegramMessage{
		Text:     text,
		Entities: entities,
		Chat:     models.Chat{ID: -100, Title: "Chat"},
		Date:     1700000000,
		ForwardOrigin: &models.MessageOrigin{
			Type: models.MessageOriginTypeChannel,
			MessageOriginChannel: &models.MessageOriginChannel{
				Chat: models.Chat{
					ID:       -1001,
					Type:     models.ChatTypeChannel,
					Username: "testchannel",
					Title:    "Test Channel",
				},
				MessageID: 42,
			},
		},
	}
}

func TestParseMessageForwardedChannelText(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("Hello world\nsecond line")

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if tb.Text != msg.Text {
		t.Errorf("expected text %q, got %q", msg.Text, tb.Text)
	}
	if tb.SourceUrl == nil || *tb.SourceUrl != "https://t.me/testchannel/42" {
		t.Errorf("expected source URL https://t.me/testchannel/42, got %v", tb.SourceUrl)
	}
	if tb.Note != "" {
		t.Errorf("expected empty note, got %q", tb.Note)
	}
}

func TestParseMessageForwardedChannelTextWithEntityURL(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("Read this post", models.MessageEntity{
		Type: models.MessageEntityTypeTextLink,
		URL:  "https://example.com/article",
	})

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if !strings.Contains(tb.Note, "Links:\nhttps://example.com/article") {
		t.Errorf("expected note to contain the text_link URL, got %q", tb.Note)
	}
}

func TestParseMessageForwardedChannelURLText(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("https://example.com/article")

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	lb, ok := b.(*LinkBookmark)
	if !ok {
		t.Fatalf("expected *LinkBookmark, got %T", b)
	}
	if lb.URL != "https://example.com/article" {
		t.Errorf("expected URL https://example.com/article, got %s", lb.URL)
	}
}

func TestParseMessageForwardedChannelWithoutText(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("")

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	lb, ok := b.(*LinkBookmark)
	if !ok {
		t.Fatalf("expected *LinkBookmark, got %T", b)
	}
	if lb.URL != "https://t.me/testchannel/42" {
		t.Errorf("expected URL https://t.me/testchannel/42, got %s", lb.URL)
	}
}

func TestParseMessageForwardedChannelDocument(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("")
	msg.Caption = "这是说明文本"
	msg.Document = &models.Document{
		FileID:   "doc-1",
		FileName: "novel.txt",
		MimeType: "text/plain",
		FileSize: 2048,
	}

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if expected := "novel.txt (2.0 KB)\n\n这是说明文本"; tb.Text != expected {
		t.Errorf("expected text %q, got %q", expected, tb.Text)
	}
	if tb.SourceUrl == nil || *tb.SourceUrl != "https://t.me/testchannel/42" {
		t.Errorf("expected source URL https://t.me/testchannel/42, got %v", tb.SourceUrl)
	}
	if tb.Note != "" {
		t.Errorf("expected empty note, got %q", tb.Note)
	}
}

func TestParseMessageForwardedChannelDocumentWithoutCaption(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := forwardedChannelMessage("")
	msg.Document = &models.Document{
		FileID:   "doc-1",
		FileName: "novel.txt",
		MimeType: "text/plain",
	}

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if tb.Text != "novel.txt" {
		t.Errorf("expected text novel.txt, got %q", tb.Text)
	}
}

func TestParseMessageDirectDocumentHasNoSourceURL(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := TelegramMessage{
		Caption:  "说明文本",
		Document: &models.Document{FileID: "doc-1", FileName: "notes.txt"},
	}

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if expected := "notes.txt\n\n说明文本"; tb.Text != expected {
		t.Errorf("expected text %q, got %q", expected, tb.Text)
	}
	if tb.SourceUrl != nil {
		t.Errorf("expected no source URL, got %v", tb.SourceUrl)
	}
}

func TestReplyText(t *testing.T) {
	msg := TelegramMessage{Text: "original text"}

	if got := replyText(NewTextBookmark("saved text"), msg); got != "saved text" {
		t.Errorf("expected text bookmark content, got %q", got)
	}
	if got := replyText(NewLinkBookmark("https://example.com"), msg); got != "original text" {
		t.Errorf("expected original message text, got %q", got)
	}
}

func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		size     int64
		expected string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{2048, "2.0 KB"},
		{321695, "314.2 KB"},
		{5 * 1024 * 1024, "5.0 MB"},
		{2 * 1024 * 1024 * 1024, "2.0 GB"},
	}

	for _, tt := range tests {
		if got := formatFileSize(tt.size); got != tt.expected {
			t.Errorf("formatFileSize(%d) = %q, expected %q", tt.size, got, tt.expected)
		}
	}
}

func TestParseMessageDirectTextHasNoSourceURL(t *testing.T) {
	bot := newTestKarakeepBot()
	msg := TelegramMessage{Text: "just a plain message"}

	b, err := bot.parseMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("parseMessage returned an error: %v", err)
	}

	tb, ok := b.(*TextBookmark)
	if !ok {
		t.Fatalf("expected *TextBookmark, got %T", b)
	}
	if tb.SourceUrl != nil {
		t.Errorf("expected no source URL, got %v", tb.SourceUrl)
	}
}
