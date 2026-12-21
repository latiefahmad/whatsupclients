package wa

import (
	"github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/appstate"

	"github.com/latiefahmad/whatsupclients/internal/model"
)

// RepairChatSync forgets this device's local chat-sync (app state) data
// for the collection chat deletions and cleared chats travel in, and asks
// the phone for a fresh copy, the way WhatsApp's own linked devices do.
//
// A collection whose hash stops verifying never accepts a change sent to
// it ("mismatching LTHash"), so a message deleted on either device stops
// reaching the other, and a later history sync can put a locally deleted
// message back. The app asks for a repair on its own when a sync fails,
// once an hour; this is the same thing on the user's command, without the
// wait. The phone must be online and unlocked to answer.
func (b *Backend) RepairChatSync() {
	cli := b.client()
	if cli == nil || cli.Store == nil || cli.Store.AppState == nil {
		b.emit(model.NoticeEvent{Text: "Connect to WhatsApp first."})
		return
	}
	name := appstate.WAPatchRegularHigh
	if err := cli.Store.AppState.DeleteAppStateVersion(b.ctx, string(name)); err != nil {
		b.log.Warnf("repair chat sync: reset %s: %v", name, err)
		b.emit(model.NoticeEvent{Text: "Couldn't repair chat sync. Try again later."})
		return
	}
	// The user asked, so let the automatic recovery and resync run at once
	// rather than after their own gaps.
	_ = b.store.setMetaValue(b.ctx, "appstate_recovery:"+string(name), "")
	_ = b.store.setMetaValue(b.ctx, "appstate_resync:"+string(name), "")
	_ = b.store.setMetaValue(b.ctx, appStateResyncKey+":"+string(name), "")
	b.emit(model.NoticeEvent{Text: "Repairing chat sync. Keep your phone online and unlocked."})
	go func() {
		// A refetch starts from the server's snapshot; if its hash is the
		// broken one, only the phone's copy can heal the collection. Try
		// the snapshot first, and ask the phone only if this device still
		// holds no state afterwards, so a snapshot refetch and the phone's
		// recovery copy never race to overwrite each other.
		if err := cli.FetchAppState(b.ctx, name, true, false); err != nil {
			b.log.Warnf("repair chat sync: refetch %s: %v", name, err)
		}
		if v, _, err := cli.Store.AppState.GetAppStateVersion(b.ctx, string(name)); err == nil && v != 0 {
			return
		}
		if _, err := cli.SendPeerMessage(b.ctx, whatsmeow.BuildAppStateRecoveryRequest(name)); err != nil {
			b.log.Warnf("repair chat sync: ask the phone for %s: %v", name, err)
			return
		}
		b.log.Infof("repair chat sync: asked the phone for %s", name)
	}()
}
