package wa

import (
	"context"
	"testing"
	"time"

	"github.com/latiefahmad/whatsupclients/internal/model"
)

// A message deleted for me must not come back through a history sync or a
// re-delivery: putMessage refuses its ID once it is tombstoned, under any
// of the chat's identities.
func TestDeletedMessageStaysDeleted(t *testing.T) {
	ctx := context.Background()
	s, db := testStore(t)
	chat, alias := "42@lid", "628@s.whatsapp.net"
	if err := s.ensureChat(ctx, db, chat, false, "Ana"); err != nil {
		t.Fatal(err)
	}
	msg := func(c, id, text string) *model.Message {
		return &model.Message{ID: id, ChatID: c, Time: time.Unix(1000, 0), Kind: model.KindText, Text: text}
	}
	if err := s.putMessage(ctx, db, storedMsg{Message: msg(chat, "m1", "hello")}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.deleteMessageEvery(ctx, []string{chat, alias}, "m1"); err != nil || n != 1 {
		t.Fatalf("delete: %d, %v", n, err)
	}
	for _, c := range []string{chat, alias} {
		if err := s.putMessage(ctx, db, storedMsg{Message: msg(c, "m1", "hello again")}); err != nil {
			t.Fatal(err)
		}
	}
	var gone int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM wz_messages WHERE id = 'm1'`).Scan(&gone); err != nil {
		t.Fatal(err)
	}
	if gone != 0 {
		t.Errorf("a deleted message came back: %d row(s)", gone)
	}

	// A message that was never deleted still stores, and updates in place.
	if err := s.putMessage(ctx, db, storedMsg{Message: msg(chat, "m2", "hi")}); err != nil {
		t.Fatal(err)
	}
	if err := s.putMessage(ctx, db, storedMsg{Message: msg(chat, "m2", "hi again")}); err != nil {
		t.Fatal(err)
	}
	var text string
	if err := db.QueryRowContext(ctx, `SELECT text FROM wz_messages WHERE chat = ? AND id = 'm2'`, chat).Scan(&text); err != nil {
		t.Fatal(err)
	}
	if text != "hi again" {
		t.Errorf("upsert text %q, want %q", text, "hi again")
	}
}
