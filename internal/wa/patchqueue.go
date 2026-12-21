package wa

import (
	"encoding/json"
	"sync"

	"github.com/polymorfa/hypermeow/appstate"
	"google.golang.org/protobuf/proto"

	waSyncAction "github.com/polymorfa/hypermeow/proto/waSyncAction"
)

// A change made here that the phone refused is kept and sent again, instead
// of being dropped. Before this, a delete was applied to this device's store
// and then its app state patch was sent once: when the patch failed — a
// collection whose hash no longer verified, which stays broken for a while —
// the message stayed deleted here and stayed on the phone, and nothing ever
// sent the change again. The two devices disagreed from then on, whichever
// side the change was made on.
//
// pendingPatch is one mutation that could not be sent yet.
type pendingPatch struct {
	Name    string   `json:"name"`
	Index   []string `json:"index"`
	Version int32    `json:"version"`
	// The value as the protobuf it was built from, so sending it again sends
	// the very same change.
	Value []byte `json:"value,omitempty"`
}

// maxPendingPerCollection bounds what one collection may keep, in
// mutations. A collection whose snapshot never verifies can't accept a
// single patch, so without a bound every delete and edit piles up for as
// long as the app runs, and the queue is rewritten in full each time. The
// bound is generous on purpose: deletions now travel batched (100 per
// patch), and a bulk delete of a few thousand messages must fit whole —
// at the old bound of 200, everything past the first 200 deletions of a
// bulk delete was silently dropped while the phone kept its copies.
const maxPendingPerCollection = 10000

// drainBatchSize bounds one patch when the queue is resent, so a long
// backlog goes out as a few patches instead of one enormous one.
const drainBatchSize = 200

// patchQueue keeps the changes a send refused, oldest first, and sends them
// once their collection syncs again.
type patchQueue struct {
	mu      sync.Mutex
	pending []pendingPatch
}

// enqueuePatch records the mutations of a patch that failed, unless the same
// change is already waiting.
func (b *Backend) enqueuePatch(p appstate.PatchInfo) {
	if len(p.Mutations) == 0 {
		return
	}
	b.patches.mu.Lock()
	before := 0
	for _, q := range b.patches.pending {
		if q.Name == string(p.Type) {
			before++
		}
	}
	added := 0
	for _, m := range p.Mutations {
		dup := false
		for _, have := range b.patches.pending {
			if have.Name == string(p.Type) && sameIndex(have.Index, m.Index) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		q := pendingPatch{Name: string(p.Type), Index: m.Index, Version: m.Version}
		if m.Value != nil {
			if raw, err := proto.Marshal(m.Value); err == nil {
				q.Value = raw
			}
		}
		b.patches.pending = append(b.patches.pending, q)
		added++
	}
	trimmed := trimCollection(b.patches.pending, string(p.Type), maxPendingPerCollection)
	b.patches.pending = trimmed
	n := 0
	for _, q := range trimmed {
		if q.Name == string(p.Type) {
			n++
		}
	}
	b.patches.mu.Unlock()
	b.savePatches()
	if dropped := before + added - n; dropped > 0 {
		b.log.Warnf("app state %s pending queue full: dropped %d oldest change(s)", p.Type, dropped)
	}
	b.log.Infof("kept app state change for later: %s (%d waiting)", p.Type, n)
}

// queueFull reports whether a collection already holds as many changes as it
// may keep, which means nothing more can be done for it until it syncs.
func (b *Backend) queueFull(name string) bool {
	b.patches.mu.Lock()
	defer b.patches.mu.Unlock()
	n := 0
	for _, q := range b.patches.pending {
		if q.Name == name {
			n++
		}
	}
	return n >= maxPendingPerCollection
}

// trimCollection drops the oldest changes of one collection past a limit,
// leaving the others alone. A collection that can't be sent keeps the newest
// changes, which are the ones whose order still matches what the chat shows.
func trimCollection(all []pendingPatch, name string, limit int) []pendingPatch {
	count := 0
	for _, q := range all {
		if q.Name == name {
			count++
		}
	}
	if count <= limit {
		return all
	}
	drop := count - limit
	out := all[:0]
	for _, q := range all {
		if q.Name == name && drop > 0 {
			drop--
			continue
		}
		out = append(out, q)
	}
	return out
}

// forgetPatch drops the mutations of a patch that reached the phone, so a
// drain or the next connection doesn't send them again.
func (b *Backend) forgetPatch(p appstate.PatchInfo) {
	if len(p.Mutations) == 0 {
		return
	}
	b.patches.mu.Lock()
	changed := false
	var keep []pendingPatch
	for _, have := range b.patches.pending {
		drop := false
		for _, m := range p.Mutations {
			if have.Name == string(p.Type) && sameIndex(have.Index, m.Index) {
				drop = true
				break
			}
		}
		if drop {
			changed = true
			continue
		}
		keep = append(keep, have)
	}
	b.patches.pending = keep
	b.patches.mu.Unlock()
	if changed {
		b.savePatches()
	}
}

// drainPatches sends the changes kept for name again. It runs when that
// collection syncs, which is the moment WhatsApp starts accepting them.
func (b *Backend) drainPatches(name appstate.WAPatchName) {
	b.patches.mu.Lock()
	var send, rest []pendingPatch
	for _, p := range b.patches.pending {
		if p.Name == string(name) {
			send = append(send, p)
		} else {
			rest = append(rest, p)
		}
	}
	b.patches.pending = rest
	b.patches.mu.Unlock()
	if len(send) == 0 {
		return
	}
	b.savePatches()

	muts := make([]appstate.MutationInfo, 0, len(send))
	for _, p := range send {
		m := appstate.MutationInfo{Index: p.Index, Version: p.Version}
		if len(p.Value) > 0 {
			v := &waSyncAction.SyncActionValue{}
			if proto.Unmarshal(p.Value, v) == nil {
				m.Value = v
			}
		}
		muts = append(muts, m)
	}
	b.log.Infof("resending %d app state change(s) for %s", len(muts), name)
	// In chunks, not one enormous patch: a long backlog (a bulk delete
	// made while the collection was broken) goes out as a few sends the
	// server can take, each one re-queued on its own if it fails.
	for len(muts) > 0 {
		n := min(len(muts), drainBatchSize)
		b.sendAppState(appstate.PatchInfo{Type: name, Mutations: muts[:n]})
		muts = muts[n:]
	}
}

// savePatches stores the queue, so a change survives a restart.
func (b *Backend) savePatches() {
	b.patches.mu.Lock()
	data, err := json.Marshal(b.patches.pending)
	empty := len(b.patches.pending) == 0
	b.patches.mu.Unlock()
	if err != nil {
		return
	}
	raw := string(data)
	if empty {
		raw = ""
	}
	_ = b.store.setMetaValue(b.ctx, pendingPatchKey, raw)
}

const pendingPatchKey = "appstate_pending"

// loadPatches reads the queue saved by an earlier run.
func (b *Backend) loadPatches() {
	raw := b.store.meta(b.ctx, pendingPatchKey)
	if raw == "" {
		return
	}
	var p []pendingPatch
	if json.Unmarshal([]byte(raw), &p) != nil {
		return
	}
	b.patches.mu.Lock()
	b.patches.pending = p
	b.patches.mu.Unlock()
	if len(p) > 0 {
		b.log.Infof("%d app state change(s) still waiting to be sent", len(p))
	}
}

func sameIndex(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
