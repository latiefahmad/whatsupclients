package command

import (
	"strings"
	"testing"

	"github.com/latiefahmad/whatsupclients/internal/mock"
	"github.com/latiefahmad/whatsupclients/internal/model"
)

// snippetHost is the Host saveSnippet needs: notes are kept, Do runs
// synchronously, the rest is ignored.
type snippetHost struct {
	notes   []*Note
	changed int
	edited  int64
	// What FillSnippet last put in the composer.
	filled  string
	fillVar map[string]string
	sent    []*model.Message
}

func (h *snippetHost) Note(n *Note)                                     { h.notes = append(h.notes, n) }
func (h *snippetHost) Dismiss(*Note)                                    {}
func (h *snippetHost) Group(model.GroupRequest, func(model.GroupEvent)) {}
func (h *snippetHost) Do(work func() func())                            { work()() }
func (h *snippetHost) Copy(string)                                      {}
func (h *snippetHost) Confirm(_, _, _ string, _ bool, run func())       { run() }
func (h *snippetHost) PickImage(func(string))                           {}
func (h *snippetHost) PickFile(string, func(model.Attachment))          {}
func (h *snippetHost) LookupPhone(string, func(model.PhoneEvent))       {}
func (h *snippetHost) Online() bool                                     { return true }
func (h *snippetHost) Sent(m *model.Message)                            { h.sent = append(h.sent, m) }
func (h *snippetHost) Draft(string) model.Draft                         { return model.Draft{} }
func (h *snippetHost) FillSnippet(body string, vars map[string]string, _ *model.Message) {
	h.filled, h.fillVar = body, vars
}
func (h *snippetHost) SetGhost(bool) {}
func (h *snippetHost) SnippetVars(string, *model.Message) map[string]string {
	return map[string]string{"name": "Citra"}
}
func (h *snippetHost) SnippetsChanged()        { h.changed++ }
func (h *snippetHost) EditSnippet(id int64)    { h.edited = id }
func (h *snippetHost) ShowPayload(_, _ string) {}

func TestSnippetSaveText(t *testing.T) {
	b, h := mock.New(), &snippetHost{}
	c := &Context{Input: "/snippet save hello there", Backend: b, Chat: &model.Chat{ID: "citra"}, Host: h}
	if err := saveSnippet(c, "hello there"); err != nil {
		t.Fatalf("saveSnippet: %v", err)
	}
	if len(h.notes) != 1 || !strings.Contains(h.notes[0].Text, "Saved as Snippet 1") {
		t.Fatalf("notes: %+v", h.notes)
	}
	if h.changed != 1 {
		t.Errorf("SnippetsChanged %d times; want once", h.changed)
	}
	if len(h.notes[0].Buttons) != 1 || h.notes[0].Buttons[0].Label != "Edit in Settings" {
		t.Fatalf("buttons: %+v", h.notes[0].Buttons)
	}
	h.notes[0].Buttons[0].Run()
	if h.edited != 1 {
		t.Errorf("edited %d; want EditSnippet(1)", h.edited)
	}
	items, err := b.Snippets()
	if err != nil || len(items) != 1 || items[0].Name != "Snippet 1" {
		t.Fatalf("snippets: %+v, %v", items, err)
	}
	s, err := b.Snippet(items[0].ID)
	if err != nil || s.Body != "hello there" {
		t.Fatalf("saved body: %+v, %v", s, err)
	}
}

func TestSnippetSaveNeedsTextOrReply(t *testing.T) {
	b, h := mock.New(), &snippetHost{}
	c := &Context{Input: "/snippet save", Backend: b, Chat: &model.Chat{ID: "citra"}, Host: h}
	err := saveSnippet(c, "")
	if err == nil || !strings.Contains(err.Error(), "Reply to a message") {
		t.Fatalf("saveSnippet without reply or text: %v", err)
	}
	if items, _ := b.Snippets(); len(items) != 0 {
		t.Fatalf("nothing to save, but stored: %+v", items)
	}
}

func TestSnippetSaveReply(t *testing.T) {
	b, h := mock.New(), &snippetHost{}
	chats := b.Chats()
	if len(chats) == 0 {
		t.Skip("demo backend has no chats")
	}
	msgs := b.Messages(chats[0].ID, 1)
	if len(msgs) == 0 || msgs[0].Text == "" {
		t.Skip("demo backend has no text message")
	}
	reply := msgs[0]
	c := &Context{Input: "/snippet save", Backend: b, Chat: &model.Chat{ID: reply.ChatID}, Reply: reply, Host: h}
	if err := saveSnippet(c, ""); err != nil {
		t.Fatalf("saveSnippet: %v", err)
	}
	items, err := b.Snippets()
	if err != nil || len(items) != 1 || items[0].Name != "Snippet 1" {
		t.Fatalf("snippets: %+v, %v", items, err)
	}
	s, err := b.Snippet(items[0].ID)
	if err != nil || s.Body != reply.Text {
		t.Fatalf("saved body %q, want %q", s.Body, reply.Text)
	}
}

// runSnippetLine runs line as /snippet through the parsed command, as the
// UI does.
func runSnippetLine(t *testing.T, line string, b model.Backend, h *snippetHost, reply *model.Message) {
	t.Helper()
	in, ok := Parse(line, len([]rune(line)), nil, nil)
	if !ok {
		t.Fatalf("Parse(%q) isn't a command", line)
	}
	c := &Context{Cmd: in.Cmd, Input: line, Values: in.Values, Backend: b, Reply: reply, Host: h,
		Chat: &model.Chat{ID: "citra"}}
	if err := in.Cmd.Run(c); err != nil {
		t.Fatalf("run %q: %v", line, err)
	}
}

func TestSnippetFill(t *testing.T) {
	b, h := mock.New(), &snippetHost{}
	if _, err := b.SaveSnippet(model.Snippet{Name: "Greeting", Body: "Hello {name}"}); err != nil {
		t.Fatal(err)
	}
	runSnippetLine(t, "/snippet Greeting", b, h, nil)
	// The command hands the raw body and the variables to the UI, which
	// expands them into the message box.
	if h.filled != "Hello {name}" || h.fillVar["name"] != "Citra" {
		t.Fatalf("the message box got %q with vars %v", h.filled, h.fillVar)
	}
	if len(h.sent) != 0 {
		t.Errorf("filling sent %d message(s); it must not send", len(h.sent))
	}
	if len(h.notes) != 0 {
		t.Errorf("filling showed %d note(s)", len(h.notes))
	}
}

func TestSnippetFillMediaOffersSend(t *testing.T) {
	b, h := mock.New(), &snippetHost{}
	if _, err := b.SaveSnippet(model.Snippet{Name: "Photo", Payload: true, Body: `{"conversation":"hi"}`}); err != nil {
		t.Fatal(err)
	}
	runSnippetLine(t, "/snippet Photo", b, h, nil)
	if h.filled != "" {
		t.Fatalf("a media snippet filled the message box with %q", h.filled)
	}
	if len(h.notes) != 1 || len(h.notes[0].Buttons) != 1 || h.notes[0].Buttons[0].Label != "Send it" {
		t.Fatalf("notes: %+v", h.notes)
	}
	h.notes[0].Buttons[0].Run()
	if len(h.sent) != 1 {
		t.Fatalf("Send it sent %d message(s), want one", len(h.sent))
	}
}
