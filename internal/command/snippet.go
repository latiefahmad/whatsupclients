package command

import (
	"errors"
	"strings"

	"github.com/latiefahmad/whatsupclients/internal/model"
)

func runSnippet(c *Context) error {
	if c.Chat == nil {
		return errors.New("Open a chat first.")
	}
	v := strings.TrimSpace(c.Text("snippet"))
	switch c.Text("action") {
	case "save":
		return saveSnippet(c, v)
	case "send":
		if v == "" {
			return errors.New("Pick a snippet to send.")
		}
		return sendSnippet(c, v)
	}
	if v == "" {
		return listSnippets(c)
	}
	return fillSnippet(c, v)
}

// findSnippet returns the saved snippet called name, its body included.
// A media snippet's body is a whole message, so it is left out.
func findSnippet(b model.Backend, name string) (model.Snippet, error) {
	items, err := b.Snippets()
	if err != nil {
		return model.Snippet{}, err
	}
	for _, s := range items {
		if strings.EqualFold(s.Name, name) {
			if s.Payload {
				return s, nil
			}
			return b.Snippet(s.ID)
		}
	}
	return model.Snippet{}, errors.New("There's no snippet called " + name + ". Add one in Settings > Extra features > Snippets.")
}

// sendSnippet sends the snippet called name.
func sendSnippet(c *Context, name string) error {
	chat, reply := c.Chat.ID, c.Reply
	vars := c.SnippetVars(chat, reply)
	c.Do(func() func() {
		s, err := findSnippet(c.Backend, name)
		return func() {
			if err != nil {
				fail(c.note(), err.Error())
				return
			}
			m, err := c.Backend.SendSnippet(chat, s.ID, reply, vars)
			if err != nil {
				fail(c.note(), err.Error())
				return
			}
			c.Sent(m)
		}
	})
	return nil
}

// fillSnippet puts the snippet called name in the composer, for the user
// to edit and send. A media one can't be typed, so it shows a note that
// offers to send it instead.
func fillSnippet(c *Context, name string) error {
	chat, reply := c.Chat.ID, c.Reply
	vars := c.SnippetVars(chat, reply)
	c.Do(func() func() {
		s, err := findSnippet(c.Backend, name)
		return func() {
			if err != nil {
				fail(c.note(), err.Error())
				return
			}
			if s.Payload {
				mediaSnippetNote(c, s)
				return
			}
			c.FillSnippet(s.Body, vars, reply)
		}
	})
	return nil
}

// mediaSnippetNote says a media snippet can't go in the composer, and
// offers to send it.
func mediaSnippetNote(c *Context, s model.Snippet) {
	n := c.note()
	n.Text = s.Name + " is a picture or a file, so it can't go in the message box."
	chat, reply := c.Chat.ID, c.Reply
	vars := c.SnippetVars(chat, reply)
	n.Buttons = []Button{{Label: "Send it", Run: func() {
		n.Busy = true
		c.Do(func() func() {
			m, err := c.Backend.SendSnippet(chat, s.ID, reply, vars)
			return func() {
				n.Busy = false
				if err != nil {
					fail(n, err.Error())
					return
				}
				c.Dismiss(n)
				c.Sent(m)
			}
		})
	}}}
}

// listSnippets shows the saved snippets, for /snippet without a name.
func listSnippets(c *Context) error {
	c.Do(func() func() {
		items, err := c.Backend.Snippets()
		return func() {
			if err != nil {
				fail(c.note(), err.Error())
				return
			}
			if len(items) == 0 {
				c.Note(&Note{Title: c.Input, Text: "No saved snippets yet. Reply to a message and use /snippet save, or add one in Settings > Extra features > Snippets."})
				return
			}
			names := make([]string, 0, len(items))
			for i, s := range items {
				if i == 20 {
					names = append(names, "…")
					break
				}
				names = append(names, s.Name)
			}
			c.Note(&Note{Title: c.Input, Text: "Saved snippets: " + strings.Join(names, ", ") + ". Type /snippet <name> to put one in the message box."})
		}
	})
	return nil
}

// note shows a new note for the command, to fail.
func (c *Context) note() *Note {
	n := &Note{Title: c.Input}
	c.Note(n)
	return n
}

func saveSnippet(c *Context, name string) error {
	if c.Reply == nil {
		// Without a reply there is no message to save: keep the text
		// itself as a new snippet, under a generated name.
		if name == "" {
			return errors.New("Reply to a message, then use /snippet save — or type the text to save after it.")
		}
		n := busy(c, "Saving snippet…")
		c.Do(func() func() {
			s, err := c.Backend.SaveSnippet(model.Snippet{Body: name})
			return savedNote(c, n, s, err)
		})
		return nil
	}
	chat, id := c.Reply.ChatID, c.Reply.ID
	n := busy(c, "Saving snippet…")
	c.Do(func() func() {
		s, err := c.Backend.SaveMessageSnippet(chat, id, name)
		return savedNote(c, n, s, err)
	})
	return nil
}

// savedNote reports a snippet save: the snippet with an Edit button, or
// the error.
func savedNote(c *Context, n *Note, s model.Snippet, err error) func() {
	return func() {
		if err != nil {
			fail(n, err.Error())
			return
		}
		c.SnippetsChanged()
		n.Busy = false
		n.Text = "Saved as " + s.Name + ". Send it with /snippet send " + s.Name + "."
		n.Buttons = []Button{{Label: "Edit in Settings", Run: func() { c.EditSnippet(s.ID) }}}
	}
}

func runCatch(c *Context) error {
	if c.Reply == nil {
		return errors.New("Reply to a message, then use /catch.")
	}
	c.ShowPayload(c.Reply.ChatID, c.Reply.ID)
	return nil
}
