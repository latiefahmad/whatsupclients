package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/latiefahmad/whatsupclients/internal/mock"
	"github.com/latiefahmad/whatsupclients/internal/model"
)

// TestOpenChatStaysRead checks that messages arriving in the open chat
// don't leave an unread badge, unless the window is away.
func TestOpenChatStaysRead(t *testing.T) {
	u := New(mock.New())
	u.Start(func() {})
	u.SelectID("citra")
	var ops op.Ops
	frame := func() {
		ops.Reset()
		u.Layout(layout.Context{Ops: &ops, Now: testNow(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1100, 700))})
	}
	frame()
	arrive := func(n int) *model.Chat {
		// The backend's chat update, counted before the chat was marked read.
		c := *u.selected
		c.Unread = n
		u.upsertChat(&c)
		frame()
		return u.chatByID(c.ID)
	}
	if c := arrive(2); c.Unread != 0 {
		t.Errorf("open chat shows %d unread", c.Unread)
	}
	u.away = true
	if c := arrive(1); c.Unread != 1 {
		t.Errorf("away: open chat shows %d unread, want 1", c.Unread)
	}
	u.away = false
	frame()
	if c := u.chatByID("citra"); c.Unread != 0 {
		t.Errorf("back: open chat shows %d unread", c.Unread)
	}
}

// TestOpenChannelStaysRead checks the same for a channel, whose open chat
// is a copy of the channel.
func TestOpenChannelStaysRead(t *testing.T) {
	u := New(mock.New())
	u.Start(func() {})
	u.page = pageChannels
	u.applyEvents()
	if len(u.channels) == 0 {
		t.Skip("no demo channels")
	}
	ch := u.channels[0]
	u.open(channelChat(ch))
	ch.Unread = 3 // a new post arrived
	u.markSeen()
	if ch.Unread != 0 {
		t.Errorf("open channel shows %d unread", ch.Unread)
	}
}

// TestUnreadDivider checks that opening a chat with unread messages puts
// "N unread messages" above the first of them and scrolls there, and that
// sending a message takes it away.
func TestUnreadDivider(t *testing.T) {
	u := New(mock.New())
	u.Start(func() {})
	u.SelectID("work") // 3 unread
	c := u.selected
	rows := u.rows(c)
	at := -1
	for i, r := range rows {
		if r.kind == rowUnread {
			at = i
		}
	}
	if at < 0 || at+1 >= len(rows) {
		t.Fatal("no divider")
	}
	if u.conv.unread.n != 3 {
		t.Errorf("divider counts %d, want 3", u.conv.unread.n)
	}
	// The newest 3 incoming messages are below it.
	in := 0
	for _, r := range rows[at+1:] {
		if r.kind == rowMessage && !r.msg.FromMe {
			in++
		}
	}
	if in != 3 || !rows[at+1].first {
		t.Errorf("%d incoming messages below the divider (first %v), want 3", in, rows[at+1].first)
	}
	if p := u.conv.scrollTo; p == nil || p.First != at {
		t.Errorf("scrolls to %+v, want row %d", p, at)
	}

	u.upsertMessage(u.backend.Send(c.ID, model.Draft{Text: "on it"}))
	for _, r := range u.rows(c) {
		if r.kind == rowUnread {
			t.Error("the divider stayed after sending")
		}
	}

	u.SelectID("arman") // nothing unread
	for _, r := range u.rows(u.selected) {
		if r.kind == rowUnread {
			t.Error("a divider in a read chat")
		}
	}
}

// TestUnreadThousands opens a chat with thousands unread and checks the
// divider lands on the first unread message and its mention is found.
// Adapted from upstream: this fork's backend is synchronous (PagesAsync
// false), so there is no gate/wake timing to test — the load runs inline.
func TestUnreadThousands(t *testing.T) {
	const all, unread = 5000, 4000
	b := &longChat{Backend: mock.New(), id: "work"}
	for i := range all {
		m := &model.Message{ID: "m" + itoa(i), ChatID: b.id, Text: "message " + itoa(i), Time: testNow().Add(time.Duration(i-all) * time.Minute)}
		if i == all-unread+300 {
			m.Text = string(model.MentionNotifies) + "@You\u2069 look"
		}
		b.msgs = append(b.msgs, m)
	}
	u := New(b)
	u.Start(func() {})
	c := u.chatByID(b.id)
	if c == nil {
		u.applyEvents()
		c = u.chatByID(b.id)
	}
	var ops op.Ops
	frame := func() {
		ops.Reset()
		u.Layout(layout.Context{Ops: &ops, Now: testNow(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1100, 700))})
	}
	c.Unread = unread
	u.open(c)
	frame()
	frame()
	first := "m" + itoa(all-unread)
	divider := -1
	for i, r := range u.rows(u.selected) {
		if r.kind == rowUnread {
			divider = i
			break
		}
	}
	if divider < 0 || u.conv.unread.id != first || u.conv.unread.n != unread {
		t.Errorf("divider at row %d, %+v", divider, u.conv.unread)
	} else if p := u.conv.list.Position; divider < p.First || divider >= p.First+p.Count {
		t.Errorf("the divider at row %d isn't on screen (%d and on)", divider, p.First)
	}
	if m := u.conv.float.mentions; len(m) != 1 || m[0] != "m"+itoa(all-unread+300) {
		t.Errorf("mentions %q", m)
	}
}
