package wa

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow/appstate"

	"github.com/latiefahmad/whatsupclients/internal/model"
)

// waitPending polls until n changes are queued: sends run on goroutines.
func waitPending(t *testing.T, b *Backend, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if b.pendingLen() == n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("pending: %d, want %d", b.pendingLen(), n)
}

func putTestMessage(t *testing.T, b *Backend, chat, id string) *model.Message {
	t.Helper()
	m := &model.Message{ID: id, ChatID: chat, Time: time.Unix(1000, 0), Kind: model.KindText, Text: "hi " + id}
	if err := b.store.putMessage(b.ctx, b.db, storedMsg{Message: m}); err != nil {
		t.Fatal(err)
	}
	return m
}

// A bulk delete for me, with no client connected, still deletes here and
// queues every deletion for the next connection. Before, Delete refused
// outright while offline and each message was its own patch.
func TestDeleteManyOfflineQueues(t *testing.T) {
	b := testBackend(t) // no client: offline
	chat := "42@lid"
	if err := b.store.ensureChat(b.ctx, b.db, chat, false, "Ana"); err != nil {
		t.Fatal(err)
	}
	var msgs []*model.Message
	for _, id := range []string{"m1", "m2", "m3"} {
		msgs = append(msgs, putTestMessage(t, b, chat, id))
	}
	b.DeleteMany(msgs, false)
	waitPending(t, b, 3)

	var stored, tombstoned int
	if err := b.db.QueryRowContext(b.ctx, `SELECT count(*) FROM wz_messages WHERE chat = ?`, chat).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if err := b.db.QueryRowContext(b.ctx, `SELECT count(*) FROM wz_deleted WHERE chat = ?`, chat).Scan(&tombstoned); err != nil {
		t.Fatal(err)
	}
	if stored != 0 || tombstoned != 3 {
		t.Errorf("stored %d, tombstoned %d; want 0 and 3", stored, tombstoned)
	}
	b.patches.mu.Lock()
	kinds := map[string]int{}
	for _, p := range b.patches.pending {
		kinds[p.Index[0]]++
	}
	b.patches.mu.Unlock()
	if kinds[appstate.IndexDeleteMessageForMe] != 3 {
		t.Errorf("queued kinds: %v, want 3 deletions for me", kinds)
	}
}

// TestDeleteManyBatches checks that a bulk delete goes out as a few
// batched patches (100 deletions, 100, then the rest), not one send per
// message: competing per-message sends are what broke the collection.
func TestDeleteManyBatches(t *testing.T) {
	s, db := testStore(t)
	log := &captureLogger{}
	b := &Backend{store: *s, ctx: context.Background(), log: log, db: db}
	b.cli = clientWithStore(t, db) // real store, but no state for regular_high
	chat := "42@lid"
	if err := s.ensureChat(b.ctx, db, chat, false, "Ana"); err != nil {
		t.Fatal(err)
	}
	var msgs []*model.Message
	for i := 0; i < 250; i++ {
		msgs = append(msgs, putTestMessage(t, b, chat, fmt.Sprintf("m%d", i)))
	}
	b.DeleteMany(msgs, false)
	waitPending(t, b, 250)

	count := func(sub string) int {
		n := 0
		for _, line := range log.snapshot() {
			if strings.Contains(line, sub) {
				n++
			}
		}
		return n
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if count("has no state; kept 100 change(s)") == 2 && count("has no state; kept 50 change(s)") == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("batched sends: 100-change x%d, 50-change x%d; want 2 and 1; log: %q",
		count("has no state; kept 100 change(s)"), count("has no state; kept 50 change(s)"), log.snapshot())
}

// A clear made offline used to be dropped entirely: the chat was cleared
// here and the phone kept everything. It queues like a deletion now.
func TestClearChatOfflineQueues(t *testing.T) {
	b := testBackend(t) // no client: offline
	chat := "42@lid"
	if err := b.store.ensureChat(b.ctx, b.db, chat, false, "Ana"); err != nil {
		t.Fatal(err)
	}
	putTestMessage(t, b, chat, "m1")
	b.ClearChat(chat)
	waitPending(t, b, 1)

	b.patches.mu.Lock()
	first := b.patches.pending[0].Index[0]
	b.patches.mu.Unlock()
	if first != appstate.IndexClearChat {
		t.Errorf("queued change is %q, want a clear chat", first)
	}
}
