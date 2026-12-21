package karakeepbot

import "context"

// enrichBookmark adds hashtags found in the message text or photo caption to a
// newly created bookmark. Non-fatal on failure.
func (kb *KarakeepBot) enrichBookmark(ctx context.Context, msg TelegramMessage, bookmark *KarakeepBookmark) {
	tags := msg.Hashtags()
	if len(tags) == 0 {
		return
	}

	if err := kb.karakeep.AddTags(ctx, bookmark.Id, tags); err != nil {
		kb.logger.Warn("Failed to add tags", "bookmark_id", bookmark.Id, "tags", tags, "error", err)
	}
}
