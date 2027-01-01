# AGENTS.md

Guidance for AI coding agents (and humans) working on this repository.

## Project

WhatsUpClients is a lightweight, native WhatsApp desktop client written in Go.

- **UI:** [Gio](https://gioui.org) (`gioui.org`), an immediate-mode GPU UI toolkit.
  Its text library `github.com/go-text/typesetting` is patched to use less memory:
  `patches/apply.sh` builds the patched copy in `third_party/typesetting` (not checked in;
  run it after cloning). See `patches/README.md`.
- **WhatsApp protocol:** [`github.com/polymorfa/hypermeow`](https://github.com/polymorfa/hypermeow),
  branch `main`. It is a performance-focused fork of `tulir/whatsmeow` that keeps the
  upstream package names. Install it with `go get github.com/polymorfa/hypermeow@main`
  (tagged versions are retracted on purpose), then run `patches/apply.sh`: it's patched
  too (`patches/hypermeow.patch`, into `third_party/hypermeow`). Do **not** use upstream
  `go.mau.fi/whatsmeow`.
- **Goal:** look and feel as close to the official WhatsApp Desktop app as possible, while
  using a small fraction of its memory (no WebView, no Electron).

## Rule #1: read the docs before you write code

Gio is still pre-1.0. Its API changes between minor releases, and a lot of what you
remember (blog posts, old examples, training data) is **outdated or removed**. For example,
the event model moved from `gtx.Events(tag)`/`pointer.InputOp` to `gtx.Event(filters...)`/`event.Op`,
and `app.NewWindow()` became a zero-value `app.Window`.

**Every time you write or change code**, first check the current documentation for the
APIs you are about to use:

1. The version pinned in `go.mod` is the source of truth. Read the actual source in the
   module cache when you're unsure:
   `$(go env GOMODCACHE)/gioui.org@<version>/...`. go-text is `third_party/typesetting`
   (upstream plus `patches/typesetting.patch`). Change go-text through the patch, not in
   `third_party`, which `apply.sh` overwrites.
2. API reference: https://pkg.go.dev/gioui.org (pick the version that matches `go.mod`).
3. Guides:
   - Learn: https://gioui.org/doc/learn/get-started, https://gioui.org/doc/learn/split-widget,
     https://gioui.org/doc/learn/common-errors
   - Architecture: https://gioui.org/doc/architecture/window, `/drawing`, `/input`,
     `/widget`, `/layout`, `/theme`, `/units`, `/text`, `/color`
4. Official examples: https://git.sr.ht/~eliasnaur/gio-example

The same applies to hypermeow: check its source, README, and the
[pkg.go.dev reference](https://pkg.go.dev/github.com/polymorfa/hypermeow) instead of assuming
upstream whatsmeow behavior. The fork adds and changes APIs (LID-first identities, and more).

Gotchas already found in the pinned version (v0.10.x):

- `layout.N`/`layout.S` clear only `Min.Y` and `layout.E`/`layout.W` only `Min.X`. Only
  `Center` and the corners clear both. Reset `Min` yourself if the child must shrink-wrap.
- Gio blends colors in linear space, so a translucent overlay looks much stronger than the
  same alpha in CSS. For subtle tints (wallpaper doodles), pre-mix an opaque sRGB color.
- The wallpaper's doodles (`wallpaper.go`) are Material Symbols in five sizes, each in
  the weight whose line is about 1 dp at that size (`icon.DoodlesBig` to
  `DoodlesMicro`, generated), packed at random on a 480 dp tile with rings and
  sparkles in the gaps, like WhatsApp's pattern; never bundle WhatsApp's own. A box
  that stands for a chat's background (the theme page's tiles, the member tag's
  preview) draws it with `wallBox`, so it shows the chat's doodles.
- `widget.Icon` caches only its last size and color. Icons come from `internal/ui/icon`
  instead, which caches a rasterized image per size and color.
- If a dependency fails to compile in a way upstream can't (e.g. an import cycle), run
  `go mod verify`. The module cache was once modified locally (probably by an IDE
  auto-import); delete that module version from `GOMODCACHE`, re-download it, and
  `go clean -cache`.
- A name in a chat (and a quote of it) takes one of 17 colors that chat gives its
  members, like WhatsApp Web's `WAWebChatParticipantColor`: each new author gets the
  first color nobody there has, then the one fewest have, so a person's color differs
  per group. The colors are the device's own, kept in the prefs (`memberColors`,
  `sendercolor.go`). WhatsApp's newer scheme, the last digit of the LID
  (`useWAWebDefaultProfileColors`, behind the `wa_web_default_profile_pics` A/B flag,
  off on the accounts we compared with), still colors initials and a group's placeholder
  (`personTint`).
- Text rendering supports bitmap color-emoji fonts (CBDT/sbix) but not COLR fonts such as
  Windows' Segoe UI Emoji, which renders monochrome.
- The shaper never switches fonts for a space, so a space after an emoji takes the emoji
  font's (very wide) advance. `narrowEmojiSpaces` in `internal/ui/fonts.go` patches the
  bundled font's space glyphs at load time.
- Roboto is bundled for the text where Segoe UI isn't installed (`bundledFonts` in
  `internal/ui/fonts.go`); `robotoLineHeight` gives it Segoe UI's 1.33 em line height in
  place, so everything that stacks lines keeps the sizes the UI was measured with. It comes
  after the emoji family in `typeface`, so the emoji font (which also covers digits and
  '#') still draws those first.
- Emoji styles (Settings > Chats > Emoji style, `internal/ui/emojistyle.go`): 3D and a
  custom pack replace the font's pictures through the patched go-text's `Font.BitmapHook`
  (`emojiBitmap`), 2D animated plays them in the chosen places. `refreshEmoji` gives the
  UI a new shaper when pictures arrive (Gio caches glyph pictures and whole lines for
  good), at most once a second. The downloads and their frames come from
  `internal/emojiset`, bounded by the `perf` prefs (`prefEmojiAnims`, `prefEmojiDec`,
  `prefEmojiFPS`).
- Gio never tells go-text's font map the script (`SetScript`), so a character was only
  looked for in the families `typeface` names, at the weight asked for; the rest were
  boxes although installed. `resolveAnywhere` (`patches/typesetting.patch`) then searches
  every font by coverage, private use characters aside (opening an icon font for one
  took 37 MB).
- `layout.Flex` passes its cross-axis minimum to every child. Giving a row a minimum
  height stretches its labels and pins their text to the top. Use `vcenter`
  (`internal/ui/draw.go`) to make a row taller.
- A `Flexed` child must return the full width it was given. If it returns less, the
  `Rigid` children after it move left (see how `layoutListItem` applies `padRight`).
- `layout.Center` doesn't center a child that is larger than the box; it places it at
  0,0. Record the child and position it yourself.
- `LineHeightScale` defaults to 1.2 and multiplies `LineHeight`. Set it to 1 when you
  want an exact line height.
- `widget.Clickable` clips what it draws to its own size, so a badge or ring that sticks
  out past a button gets cut: draw it after the Clickable (see `railButton`).
- `widget.Clickable` registers its input area after drawing its content, so a Clickable
  wrapping a widget hides any Clickable inside it. Draw nested buttons afterwards, on
  top (see `layoutChatRow`), and use `hoverArea`/`rightClick`, which pass events through.
 - Popups that must draw above later siblings (the emoji picker) use `op.Defer`, which
   keeps the local transform. Context menus instead open at `u.mouse`, the last pointer
   position in content coordinates. Inside a popup drawn under a transform (the emoji
   picker over the composer) `u.mouse` is in the wrong coordinates: track the pointer
   there yourself, as the picker's `panelMouse` does for its tone menu.
- `widget.Editor` paints all its text, and its caret, in one color and one font. When the
  composer's text has formatting or @mentions, the editor paints it transparent and
  `paintComposerText` (`composertext.go`) draws the text and caret itself. Bold and italic
  are faked (outline drawn twice, slant) so glyphs keep the advances the editor's caret
  and selection use. Color-emoji bitmaps ignore the text color, so the editor still
  paints them. `Editor.Regions` reuses the slice you pass it, so don't use it to append.
- Gio's editor never deletes a word with Ctrl+Backspace/Delete where the shortcut
  modifier is also the one that moves by words (everywhere but macOS): its shortcut
  branch swallows the key. `wordDeleteKeys` (`composertext.go`) reads the keys before
  the editor and deletes the word itself, so gio stays unpatched.
- A list in the composer: a line's leading "- " or "* " draws as a bullet
  (`bulletAt`, `composertext.go`), and `listKeys` reads Shift+Enter (Enter too, when
  it adds a line) before the editor: it starts the next item, or ends the list on an
  empty one (`composerNewLine`).
- Gio makes only its window thread DPI aware on Windows. While a drag holds the mouse
  capture, Windows then reports the pointer in DPI-unaware coordinates (divided by the
  display scale), so every dragged thing lagged the pointer. `dpi_windows.go` makes the
  whole process per-monitor aware at init.
- `material.List`'s scrollbar turns thumb drags into "scroll by N items" against a length
  re-estimated from the visible rows, so the thumb drifts from the pointer. Use
  `u.scrollList` (`internal/ui/scrollbar.go`) for every list. The open chat has a bar of
  its own (`messageList`, `convscroll.go`) over the loaded messages. Don't load a page
  while its thumb is dragged: the thumb's place is then on older messages, and a thumb
  near the top read page after page. Nor make it stand for the whole chat: in one of
  10k messages a pixel skipped too many to find any.
- Gio's shaper keeps up to 1000 color-emoji bitmaps decoded at the font's full 136x128
  (70 KB each) for good. The emoji picker draws its emojis as pictures from
  `u.emojiImgs` instead (`emojiimg.go`); scrolling it through Labels pinned ~70 MB.
- `x/image/draw`'s `CatmullRom` allocates dst width x src height x 32 bytes (157 MB to fit
  a 12 MP photo to a screen). Downscale with `photo.Shrink` (`internal/photo`). Go's JPEG decoder
  keeps all of a progressive JPEG's coefficients (~7.5 bytes/pixel), so big pictures
  decode one at a time (`acquireDecode`).
- Animated stickers (`/sticker` of a video, GIF or animated WebP) are encoded by the
  system's ffmpeg, found on PATH and never bundled: lossy VP8, all that fits an
  animation in WhatsApp's 1 MB, needs libwebp (cgo). ffmpeg decodes videos and GIFs
  as PAM frames, which carry their size (ffmpeg turns phone videos upright); animated
  WebP is decoded here, since ffmpeg before 8.0 can't. Text is drawn on every frame in
  Go. The first 6 seconds get 90 frames, at most 30 a second, composed once into a
  temporary file that ffmpeg encodes at the best quality under 1 MB (`search`). Its
  `-compression_level 6` took 14 times as long as 4 for 2% less.
- `golang.org/x/image/webp` can't read animated WebP. Animated stickers go through
  `internal/webpanim`; `stickerFrame` (`player.go`) plays the ones on screen.
  GIFs are MP4s: `gifFrame` (`gifplayer.go`) plays the ones on screen in their bubbles,
  muted and looping (`Player.SetLoop`), at most `maxGIFs` at once.
- A video note is a `ptvMessage`, the same protobuf as a `videoMessage`, so its stored
  blob doesn't say which it was. It keeps `media` = `MediaVideo`, `Message.Round` is read
  from the payload, and `asVideoNote` turns the blob back when it's forwarded or quoted.
- A video you send goes with a JPEG of its first frame and its size (`videoStill`,
  `internal/wa/files.go`, through `video.Still`, on the upload's goroutine): without them
  phones that haven't downloaded it showed a gray box of any size.
- Lottie stickers (`isLottie`, mimetype `application/was`) are a zip holding
  `animation/animation.json`; WhatsApp Web plays them with lottie-web 5.12.2's SVG
  renderer. `internal/lottie` draws them in Go, a frame at a time at the size shown
  (`runLottie`, at most 30 a second unless Settings > Performance > Advanced > Stickers says otherwise, `lottieFPS`), with no allocations per frame. Match lottie-web,
  not rlottie: rlottie applies a masked solid's opacity twice, among others. Keyframe
  times are the composition's (not less the layer's `st`); a precomp's layers play
  at its time less its `st`, stretched. `TestGolden` compares frames with references
  rendered by either (see its comment). A premium one's effect is
  `animation/animation_secondary.json`, played once at 387% of the sticker, centered
  (`stickerfx.go`): on its first play (`sticker_fx_seen` pref) and on each click.
  Clicking any animated sticker plays it past the players' cap; `makeRoom` stops
  others (benched while on screen) until it fits `playerBudget`.
- Media links expire: the CDN signs a direct path until its `oe` (hex unix time) and
  answers 403 after it. A favourite sticker keeps the link it had when it was
  favourited, so most old ones are dead. Only the phone brings media back: a media
  retry receipt (`SendMediaRetryReceipt`, sent to your own phone whoever sent the
  message) asks it to upload a message's media again, and `events.MediaRetry` brings
  the new path. A synced sticker asks through a chat message with its file, yours
  first (`internal/wa/reupload.go`). Its `.gone` marker names the link that failed,
  so a sync or send that brings another link lets it download again. In practice
  the phone answers with a file encrypted under a fresh key it doesn't send (the
  answer's `messageSecret` is empty, and no copy's key opens it), so a sticker asks
  once and is marked gone when the file fails its hash check.
- hypermeow says nothing of how far a file has got. Its media requests carry the context
  they're asked for with, so one made with a transfer's (`beginTransfer`,
  `internal/wa/transfer.go`) has its body counted by the HTTP client
  (`progressTransport`), and canceling it cancels that context. A transfer ends after
  its `MediaEvent`, or the pill would offer the download again for a frame. A message
  whose upload is canceled is removed. A picture that downloads by itself shows its
  ring only after `transferGrace`.
- A sticker app's pack is a `stickerPackMessage`: a zip ("WhatsApp Sticker Pack Keys",
  mms type `sticker-pack`) of its stickers, named in the message, and the tray icon,
  plus a picture ("WhatsApp Sticker Pack Thumbnail Keys", `thumbnail-sticker-pack`).
  WhatsApp's own packs are `wa.me/stickerpack/<id>` links; their stickers, with media
  keys, come from `static.whatsapp.net/sticker?cat=sticker_pack_data&id=<id>`, which
  leaves the Lottie packs (Flump, Chomp...) out unless asked with `lottie=1`. No app
  state action syncs installed packs between devices (`internal/wa/packs.go`). A
  zip's stickers have no link: the first send uploads them.
- Videos use the OS's decoder, never a bundled codec (`internal/video`). The Windows
  backend calls COM through `syscall.SyscallN` without cgo: convert pointers to
  `uintptr` inside the `SyscallN` argument list, and read `double` results from `r2`
  (Go returns XMM0 there). Media Foundation's memory goes back only with `MFShutdown`,
  so each player starts and shuts it down. The viewer's video UI is `videoview.go`;
  `WHATSUP_DEMO_VIDEO=<file.mp4>` makes `-demo` play that file.
- `f32.Rectangle` no longer exists. `image.Rect` normalizes swapped corners, so build an
  `image.Rectangle{Min: ..., Max: ...}` literal when `Max` is computed from `Min`.
- `gtx.Disabled()` blocks `gtx.Execute` too, so a disabled context can't ask for the
  next frame. Step animations with the enabled context before disabling it.
- A disabled context still registers its input areas, and Gio hit-tests them: they
  read no events but block every handler underneath. Draw anything fading away with
  `fadeOut` (`anim.go`), which also pushes a `pointer.PassOp`.
- A `ScrollToEnd` list drops a trailing child of height 0 when it trims to the
  viewport, then stops following the end. Rows that grow in start at 1px.
- `paint.PushOpacity` draws into an offscreen texture that Gio keeps, at the largest
  size ever needed, until the window closes. A fade of the whole window would pin
  ~16 MB. Keep opacity layers small (see Animations).
- Gio stencils every path over its whole bounding box, every frame, into a coverage
  texture that, like the opacity one, never shrinks. A rounded clip around big content,
  or a big `clip.RRect` fill, costs a screen-sized texture. Fill rounded rectangles with
  `fillRRect`/`paintRRect`, which only stencil the corners, and round a big panel's
  corner with a mask (`roundCorner`) instead of clipping it.
- Gio blends every pixel of every draw, even one an opaque draw covers later. On a
  2560x1600 window at 165 Hz with integrated graphics a full-window fill takes about
  0.2 ms of every frame, and frames used to fill each pixel almost four times. Don't
  paint a background under something opaque: the card around the panes has none,
  the wallpaper's tile has its background in it, and list rows on the panel paint
  nothing at rest (`rowBg`).
- Task Manager's GPU % follows the GPU's clock, which drops with the load, so it
  barely moves when a frame gets cheaper. Measure the GPU time per frame with the
  `\GPU Engine(pid_<pid>_*engtype_3D)\Running Time` counter (100 ns units) during a
  `memprobe -scroll` run. Gio presents through a blt-model swap chain, so DWM copies
  and composes every frame (about as much GPU time again).
- Gio's window thread waits for the UI goroutine while it delivers an event. Never
  `SendMessage` to the window from the UI goroutine (it hangs both); post instead,
  as `desktop.SetWindowIcon` does. `Window.Perform` and `Window.Option` wait for the
  window thread too: outside a frame (a tray or notification request), call them on
  a goroutine of their own, as `host.show` raises the window.
- The window's size and whether it's maximized are the app preference `window`
  (`internal/ui/windowsize.go`), read as the host starts and written when the
  window loses focus or closes, not while it's dragged. Gio says a minimized
  window on Windows is Windowed at the size it had, maximized or not: ask
  `desktop.Minimized`.
- WinRT interfaces are called through vtables (`internal/notify`). Don't trust
  remembered IIDs: one wrong digit is E_NOINTERFACE. Windows PowerShell 5.1 reads the
  real ones and the method order from the system metadata, e.g.
  `[Windows.UI.Notifications.ToastNotification].GetInterfaces() | % { $_.FullName + " " + $_.GUID }`
  after loading the type with `, Windows.UI.Notifications, ContentType = WindowsRuntime`.
- Gio keys a path's GPU data by where the path was recorded, so a `clip.RRect`,
  `clip.Ellipse` or `clip.Path` built into the frame's ops is tessellated and uploaded
  to a new GPU buffer every frame. Shapes from `roundShape` (`memo.go`) are recorded
  once per size and drawn anywhere; `fillCircle` and `paintRRect` use them.
- Don't set a Go memory limit (`SetMemoryLimit`/`GOMEMLIMIT`). Once a long session's
  live heap nears it, the GC runs back to back on several cores, and scrolling the
  chat list went from ~5 to ~100 s of CPU (`memprobe -scroll 1200 -ballast 60`).
- A rectangle clip under a transform that isn't a whole-pixel offset becomes a path
  too, and text outlines are rebuilt. `moveBy` rounds to whole pixels; `pushFx` counts
  real scales in `fxDepth`, under which `paintRRect` draws one path (no seams).
- Gio clips a color-emoji bitmap to the bitmap's own size (about 136x128) before
  scaling it to the font size, so above ~109 px only its top left corner shows. The
  photo editor lays text and emoji out at most `markTextPx` tall and scales them up.
- Key events go to whoever asks for them first in a frame. `updatePaste` reads Ctrl+V
  before the composer does: files or a picture on the clipboard (`internal/osclip`)
  open the send view, and anything else is handed back with `clipboard.ReadCmd`.
- The slash command picker reads Up, Down, Tab and (when it picks) Enter before the
  composer does, in `slashKeys`, and only while it offers rows; otherwise the editor
  moves its caret with them as usual. In a command's text that takes @mentions
  (`Option.Mentions`; no command takes them since /schedule went) the mention picker
  shows instead, and it takes Enter first (`slashTakesMentions`).
- `@admin` and custom mentions are the group mentioning itself: the text holds
  `@<group JID>`, a `GroupMention` in `ContextInfo` gives that its name, `MentionedJID` says
  who's notified, and the message goes in a `GroupMentionedMessage`. All of a message's
  `@<group JID>` show the same name (WhatsApp Web maps names by JID), so further names
  go under JIDs made up from the group's: its digits with `<n>` after them
  (`model.GroupNameJID`, `Draft.GroupNames`). Phones show a group mention only for a
  JID WhatsApp takes (`WAWebWidValidator`: up to 20 digits, no leading zero; a dash only
  before a 10-digit timestamp). The name and the group a tap opens both come from the
  JID, so tapping a made-up one says you aren't in that group; no spelling of the
  group's own JID gets a second name.
- hypermeow doesn't parse a group's `<general_chat/>` (a community's General chat).
  `markGeneralChats` (`internal/wa/communities.go`) asks for the joined groups again
  through `DangerousInternals().SendGroupIQ` on connect and reads it from the raw nodes.
  Run the app with `-debug` to see raw nodes in `whatsup.log` when something is missing.
- Since November 2026 WhatsApp delivers status updates as `<status from="status@broadcast">`
  stanzas, encrypted like a `<message>` (some phones still send `<message>`). hypermeow
  acked and dropped them without a log line: `patches/hypermeow.patch` decrypts them.
  When statuses stop arriving, run with `-debug` and grep `whatsup.log` for
  `status@broadcast` to see whether stanzas come at all.
- WhatsApp now sends most message edits as a `secretEncryptedMessage` (MESSAGE_EDIT),
  decrypted with `DecryptSecretEncryptedMessage`, not as a `protocolMessage`. History
  sync (`ParseWebMessage`) hands an edit out as the new content under the original's
  ID with `IsEdit` set. `parse` turns all three into an edit; `putMessage` never lets
  the original coming again overwrite an edited text.
- SQLite uses a partial index only when the query's WHERE repeats its condition: it
  can't tell that `media IN (?, ?)` or `media = ?` means `media != 0`, and read every
  message for the Media panel until `galleryWhere` said so. A sort also reads every
  column it returns of every row it sorts, so the gallery sorts rowids alone and reads
  the page's rows after (each one's payload is decoded).
- modernc's SQLite binds every statement of a multi-statement `Exec` from the first
  argument, so positional `?` in a second statement gets the wrong values. Use
  numbered `?1`, `?2` (as `deleteChat` does) or separate `Exec` calls.
- History sync sends system messages ("Alice added Bob") as stubs: a `WebMessageInfo`
  with `MessageStubType` and `MessageStubParameters` and no message, which
  `ParseWebMessage` drops. `onHistory` reads them first (`historyStub`), and live group
  notifications, pins, timers and security code changes become the same stubs
  (`internal/wa/system.go`). `WebMessageInfo.key` is a required proto2 field, so a stub
  stored alone needs `AllowPartial` both ways, or it marshals to nothing.
- A member adding people to a group can share its recent messages with them: a
  `messageHistoryBundle` names who it's for and points to a file (`group-history`, Document
  keys) of history sync's `WebMessageInfo`s, compressed, their keys written from the
  sharer's side. `onHistoryBundle` (`internal/wa/grouphistory.go`) downloads it once and
  stores its messages as history with every key turned into this device's; the bundle shows
  as a system message to those it's for, and the `messageHistoryNotice` the others get to
  them. `onHistory`'s parsing and storing are `historyMessages`/`storeHistory` so the bundle
  uses them without touching the chat's settings.
- Chat lock: a chat locked on the phone is a `lockChatAction` (regular_low, `["lock", jid]`;
  history sync's `Conversation.locked`), kept in `wz_chats.locked`; the settings are one
  `chatLockSettings` action (`["setting_chatLock"]`): whether the Locked chats row is
  hidden, and the secret code as a PBKDF2-HMAC-SHA512 hash with its salt and iterations,
  kept in `wz_meta` (`internal/wa/chatlock.go`, `WAWebChatLockCrypto`). Locked chats leave
  the chat list, its search, the Media panel, the chips' and rail's counts, the forward
  picker and the lists, and notify as "New message" alone; they show in Locked chats
  (`internal/ui/chatlock.go`), which opens with the secret code (checked on a goroutine:
  the key derivation is slow) and locks again when left. When the phone hides the row,
  typing the code in the chat list's search opens them. Without a secret code they don't
  open here, as on WhatsApp Web.
- Poll votes and event answers are encrypted with the poll's or event's message
  secret, which hypermeow stores as messages arrive. It decrypts votes
  (`DecryptPollVote`) but not event answers; `decryptEventResponse` (`internal/wa/polls.go`)
  does those the same way. hypermeow can't send an event answer (it has no stanza
  type for it), so the app shows answers but doesn't send them. Your own votes are
  stored under `meVoter`, since they come from your phone number or your LID.
- A group's delivery receipts mostly come grouped: a `<receipt>` without a participant,
  holding `<participants message_id="…">` with a `<user jid t type="delivery|read|inactive"/>`
  each. hypermeow reads them itself now, but one event per user opened a transaction for
  each in a big group. `groupedReceipts` (`internal/wa/receipts.go`), the client's
  `RawNodeHandler`, reads them itself, queues them for one transaction (up to 64), and
  passes the node on without its users, which hypermeow still acks. It hands the work to
  `goWork` (a goroutine `Close` waits for), since the handler runs on hypermeow's
  dispatch goroutine.
- WhatsApp sends view once media only to the phone. Linked devices get a stanza with
  `<unavailable type="view_once"/>` and no ciphertext, which hypermeow hands out as an
  `events.UndecryptableMessage`; `onUndecryptable` stores it as a `KindViewOnce`
  placeholder (`OnPhone`). A reply quoting it often carries its media key, and
  `fillViewOnce` gives the placeholder that media. While one is shown the window is kept
  out of screenshots (`desktop.BlockCapture`, `SetWindowDisplayAffinity` posted to the
  window's thread through the drop target's subclass). View once text is an
  `extendedTextMessage` with `viewOnce` set, which linked devices get the same way;
  one that comes with its text (or that you send: the send button's menu) opens in a
  dialog.
- Scheduled messages are WhatsApp's own (`internal/wa/schedule.go`): a
  `conditionalRevealMessage` goes to everyone when scheduled, the real message
  AES-256-GCM-sealed under a random 32-byte reveal key, and the stanza carries
  `<meta type="scheduled_message" st="<unix s>"><key rkid="…">key</key></meta>`
  (`SendRequestExtra.AdditionalNodes`), which the server keeps and hands out then.
  Cancelling is a `MESSAGE_UNSCHEDULE` protocol message with no meta, sent with
  `edit="7"` like a delete for everyone (hypermeow's patch); a meta with an empty
  key, as Baileys sends, makes the server close the connection.
  WhatsApp takes 10 minutes (to the minute) to 14 days ahead, 30 per chat (error 419).
  Your phone's linked devices get its stanza with that same meta, key included
  (and history sync has it, `scheduledMessageMetadata`). Recipients get nothing but the
  sealed message until its time; then the server sends each of their devices a
  `<notification type="mex">` from the sender whose `NotificationScheduledMessageReveal`
  JSON holds `rk` (the key, base64), `rkid` and `st`, and the sender's devices get
  `NotificationScheduledMessagePost` (`status` SUCCESS, or an `error_code`). Both are
  read in the `RawNodeHandler` (`noteScheduledMex`). Until a key opens it, a scheduled
  message is kept in `wz_scheduled` and shows nothing; `runScheduled` reveals each at
  its time through `parse`. A file (`ScheduleFile`) is uploaded when it's scheduled
  and sealed as its media message; each goes alone, never in an album, and is kept
  locally (`keepSent`) under its ID so it shows without a download. The send button's
  menu (right click, a 450 ms hold or Shift+F10; the send view's too) and
  Ctrl+Shift+Enter open Schedule message (`internal/ui/scheduled.go`). The /schedule jobs of earlier versions go to
  WhatsApp once online (`auto.migrate`), or from here when too soon for it.
- Any other `events.UndecryptableMessage` (unless its sender marked it `decrypt-fail="hide"`)
  is stored as a `KindWaiting` placeholder, "Waiting for this message". hypermeow sends a
  retry receipt, and the decrypted copy that comes back under the same ID replaces it in
  `putMessage` (and counts as new then); one that shows nothing drops it (`dropWaiting`).
  A message left out while Restricted chat was on (`<unavailable type="sender_drop"/>`)
  gets `Restricted`; turning Restricted chat off asks the phone again for the chat's
  waiting messages (`rerequestWaiting`, retried on connect by `resumeWaiting`), and the
  message's menu has Request again (`RequestAgain`). Older versions didn't mark those
  placeholders, so `waiting_legacy` keeps the chats to ask for every waiting message once.
  A delete that came while Restricted chat was on can't be read and is kept in
  `wz_lost_revokes`; when the phone has no copy of a restricted waiting message, the
  first kept delete after it marks it deleted (`phoneLacks`).
- Status privacy is the `status_privacy` app state action (regular_high, index
  `["status_privacy"]`): a mode, the people of that mode's list only, and every
  audience of your own (`customLists`, the chosen one `isSelected`). The other
  modes' people are kept in `wz_meta` from the actions that named them, and a
  change is sent as a whole new action built on the last one
  (`internal/wa/statusprivacy.go`). A phone that never changed it syncs none:
  once app state synced in full, the server's list (`GetStatusPrivacy`) stands
  for it. Hiding a contact's statuses is `userStatusMute` (`["userStatusMute",
  jid]`). WhatsApp Web takes a mutation of any version up to the newest it
  knows, so the versions sent stay low.
- hypermeow sends to status@broadcast's list as WhatsApp's server keeps it
  (`GetStatusPrivacy`), which knows only My contacts, except and Only share with:
  with close friends or an audience of your own chosen, it's whichever of those
  was chosen last, and a status once reached the one person on an old Only share
  with list. `statusAudience` works the recipients out from the synced setting
  and passes them as `SendRequestExtra.StatusRecipients` (the patch); before the
  setting syncs, the server's list stands. It labels close friends and custom
  audiences (`ContextInfo.statusAudienceMetadata`, which viewers show as a chip on
  the picture). WhatsApp shows the statuses of
  saved contacts only (`savedContact`).
- Who saw your status is their read receipts of it (`from="status@broadcast"`, the
  viewer as participant), kept in `wz_receipts` under `status@broadcast`
  (`onStatusView`); a reply is a message in the replier's chat whose quote's
  `remoteJid` is `status@broadcast`, pointed at from `wz_status_replies` as it arrives
  (`noteStatusReply`; replies from history sync aren't). Both go when the status expires.
- A status that mentions you or a group doesn't say so itself: the poster's phone sends
  a `statusMentionMessage` (to your chat with them) or `groupStatusMentionMessage` (to the
  group), a `STATUS_MENTION_MESSAGE` protocol message whose key names the status
  (`internal/wa/statusmention.go`). It's stored as a text message with
  `Message.StatusMention` (a card, `internal/ui/statusmention.go`) and pointed at from
  `wz_status_mentions`, which gives the viewer its "Mentioned privately" link. The
  poster often isn't a saved contact, whose statuses `Statuses` leaves out: the ones
  that mention come in a thread marked `Unlisted`, which only the card opens (the
  Status list, the rail's dot and avatar rings skip it).
- Liking a status (the viewer's heart) sends a `reactionMessage` to `status@broadcast`
  whose key names the status and its poster, to the poster alone: hypermeow sent to
  status@broadcast's whole audience, so its patch adds `SendRequestExtra.StatusRecipients`
  (`internal/wa/statuslike.go`). The server answers a status send whose recipients mix
  phone numbers and LIDs with error 400, so the patch's `statusLIDs` turns them all,
  your own account too, into LIDs. Reactions to statuses (your likes from the phone, others'
  likes of yours, shown in Viewed by) are kept in `wz_reactions` under status@broadcast.
  A status's song is an interactive annotation's `embeddedMusic` (or a text status's
  `musicMetadata`); `statusmusic.go` keeps its artist and title in `wz_status.music` and
  the viewer shows them, since the song itself plays from Meta's music service.
  Status messages the app doesn't show are logged with their fields.
- A location request (`requestLocationMessage`) is a message of its own
  (`model.Message.LocationRequest`), which only the phone can answer; its sender takes it
  back with a `requestLocationUpdateMessage` (CANCEL) whose target is kept in the message's
  `opened` column (`internal/wa/locrequest.go`).
- After sleep the connection is dead, but the kernel keeps the socket for minutes and
  hypermeow's keepalive runs on the monotonic clock, which stood still: it took three
  minutes awake to reconnect. `watchSleep` (`internal/wa/backend.go`) sees the wall
  clock jump and calls `ResetConnection`; `KeepAliveMaxFailTime` is 15 s, so one
  unanswered ping reconnects; `InitialAutoReconnect` retries a first connect that
  failed; and `AutoReconnectHook` caps hypermeow's wait between tries (2 s more
  each time, without end) at 10 s.
- A chat's theme set for everyone is a `CHAT_THEME_SETTING` protocol message (34,
  `chatThemeSetting`), in groups and private chats, that goes as `type="media"` with
  `mediatype="chat_theme"` (hypermeow's patch), or Android drops it. It names a color scheme
  (`colorSchemeID`), a wallpaper, both, or `clearTheme`; what it leaves out stays, so
  `mergeTheme` (`internal/wa/chattheme.go`) merges it into the chat's state in `wz_meta`, in
  the order of the stanzas' times (`settingTimestampMS` is the sender's word). A photo is
  uploaded as `chat-wallpaper-image` under `WhatsApp Chat Wallpaper Keys`; WhatsApp's own
  (`stockImageID`) come from `static.whatsapp.net/downloadable`. The UI lays it over the
  chat's look (`sharedLook`) and drops it when the user picks or resets one: whichever came
  last shows. In a group any member may set it, unless only admins edit its settings (`Locked`).
  Other clients send scheme IDs WhatsApp Web lacks (`Red@Minimal`). With `-debug`
  each is logged whole, a photo's media key included.
- A group's custom default reactions (the reaction bar's six, set with WhatsApp Plus) aren't
  in its `w:g2` node: they come only as a `<notification type="mex">` from the group,
  `NotificationGroupCustomReactionsPropertyUpdate`, whose JSON holds
  `xwa2_notify_group_on_prop_change.properties.group_custom_reactions.default_reactions`.
  `noteGroupReactions` (`internal/wa/groupreactions.go`) keeps them in `wz_chats.reactions`
  (`Chat.Reactions`); `barReactions` shows them, and so does the info panel's Group reactions
  page (`groupReactionRows`, overlays `groupreactions` and `groupreactionpick`), where a click on
  one picks another for its place (`pickGroupReaction`). WhatsApp Web also reads them as a
  `<group_reaction_settings>` of up to six `<default_reaction>`s, in a group's node and in a w:gp2
  notification, and both are read here too. Save and Reset send WhatsApp Web's group
  property mutation (`xwa2_group_update_property`, query 9418211574894172, `setGroupReactions`)
  with `update: {group_custom_reactions: {default_reactions: [...]}}`; a w:g2 set of the stanza
  went unanswered.
- Missed messages come only when asked for, a batch at a time
  (`<ib><offline_batch count="200"/></ib>`, `offline_patch.go` in hypermeow's patch):
  the login says pull mode, and unasked the server sent about 20 a second, so 10,000
  took nine minutes. `handlerQueueLoop` counts what it handled and asks again while two
  batches or less are left; the queue holds 2048, since a full one resets the connection.
  Grouped receipts are stored by one goroutine, up to 64 to a transaction
  (`receiptQueue`, `internal/wa/receipts.go`): a goroutine each opened connections by
  the hundreds and fought over the database.
- Files dropped on the window come through an OLE drop target (`desktop.EnableDrop`).
  OLE wants it registered on the window's own thread, so the window is subclassed and
  the registration posted to it; the callbacks run on that thread and only queue.
- Chat links (`whatsup://`, `wa.me`, `whatsapp://`, channel/business/QR links) open their
  chat, group, channel or business without saving the contact, or ask for the chat (a
  share link, text only). `parseAppLink`/`openAppLink` (`internal/ui/applink.go`) read
  them; `openChatLink`/`linkPhoneEvent` (`internal/ui/chatlink.go`) are the phone lookup.
  Windows registers `whatsup://` per user on startup (`desktop.EnsureProtocol`, mirrored
  in the installer's Registry section); Linux uses `installer/whatsup.desktop`.
  A launch with a link appends it to `<data dir>/pending-link` before
  `desktop.Lock`, so the running instance finds it; the host drains the
  file whenever a window shows (an offline lookup toasts instead of
  waiting). `whatsup://` always opens the default data directory's instance.
- Windows also registers the app as the handler of `whatsapp:` links, the way a browser or
  mail app does: a ProgID and Capabilities the user picks in Settings > Default apps
  (`desktop.RegisterLinks`/`LinksHandled`/`OpenLinkSettings`, `internal/desktop/links_windows.go`;
  non-Windows stubs in `desktop_other.go`). Windows keeps the user's choice in a key apps
  can't write, so the user picks it there. The chat list shows a bar ("WhatsApp links open
  in another app", `layoutLinkBar`, `prefLinkBar`) and Settings > General a "WhatsApp links"
  row until they have.
- The server refuses native flow button answers (`InteractiveResponseMessage`) in groups
  with error 479. `PressButton` falls back to the older answer (`TemplateButtonReplyMessage`
  or `ListResponseMessage`), which still carries the button's or row's ID that bots read,
  and only then to a quoted text reply. A `single_select` button, or a `ListMessage`'s,
  is a `model.ButtonList` whose rows open in a dialog (`internal/ui/listpick.go`).
- `widget.Clickable.Layout` reads and drops the clicks nobody has asked about yet.
  Check `Clicked` before laying the button out (the title bar's privacy button).
- Many buttons act on their click while they're laid out, after parts of the window
  that show the change were drawn. `updateMouse` asks for one more frame after every
  press and release, or those parts waited for the pointer to move;
  `TestClickRedraws` clicks all over the demo window to check.
- A new link's app state sync (pins, mutes, archives) comes before the chats'
  history. `setField` creates a chat it doesn't have yet (unlisted until it has
  messages) and marks the setting in `wz_chats.settled`, so the history's older
  copy (`setMeta`) doesn't undo it. Reading on the phone with read receipts on comes
  as a plain read receipt from your own device, not `read-self`.
- Deleting a message for me travels in the `regular_high` app state collection. One
  whose snapshot never verifies its hash (`mismatching LTHash`) accepts no change, so
  deletions made here stop reaching the phone and the phone's stop arriving; the refused
  changes are kept in `wz_meta` (`appstate_pending`, at most 10,000 mutations per collection)
  and sent when the collection syncs again (`patchqueue.go`). `RepairChatSync` (Settings > Help >
  Repair chat sync) does by hand what the app retries hourly: forget the local version and
  ask the phone for a fresh copy.
- App state sends are serialized (`appStateMu`) and bulk deletions for me are batched
  (`DeleteMany`, 100 mutations per patch): hypermeow's `SendAppState` encodes from the
  version/hash it reads first, so concurrent per-message sends raced competing patches
  from one base and corrupted the local hash chain — a bulk delete from Select used to
  break `regular_high` for everything. Offline, a delete for me, a clear and a chat
  delete apply here and queue (`sendAppStateNow` keeps them when there is no client or
  no state) instead of being refused or dropped. Snapshot decode tolerates a stored
  snapshot MAC that doesn't match its records (`appstate/decode.go`, WhatsUpClients
  patch in hypermeow): a poisoned server hash then heals from the snapshot itself —
  every record's MAC is still verified — instead of waiting on the phone's recovery
  copy, which can take tens of minutes or never come.
- A message deleted for me is remembered in `wz_deleted` under every identity its chat is
  stored as, so a later history sync or a re-delivery can't put it back (`putMessage`
  skips it). A message "Keep deleted messages" keeps is the exception, as a revoked
  stub. A cleared chat has no such marker, so its messages can return through a full sync
  until `regular_high` heals.
- On connecting, `<ib><offline_preview message="…"/>` says how many messages were missed,
  each missed stanza has an `offline` attribute, and `<ib><offline/>` ends them
  (`internal/wa/catchup.go`). hypermeow queues stanzas and handles them in order, so the
  count goes by the messages handled, not those that arrived. The stanzas are read in the
  `RawNodeHandler`, in the order they came: hypermeow's `OfflineSyncPreview` waits in the queue.
- History sync's chunks say how far their kind has got (`internal/wa/syncprogress.go`):
  INITIAL_BOOTSTRAP brings the chats, RECENT and FULL their older messages, each from 0%.
  The phone doesn't reliably send 100% and can stop for minutes, so older messages are
  waited for (`SyncEvent.Waiting`), across restarts too (`history_progress` in `wz_meta`).
- Meta AI's answers are `richResponseMessage`s; a forwarded one comes in a
  `botForwardedMessage`, which `unwrapOnce` opens like any envelope. What's drawn is
  `unifiedResponse.data`, JSON of sections: markdown in WhatsApp's markup (*bold*,
  _italic_) with markdown's blocks, code split into highlighted tokens, tables and
  formulas; `submessages` (plain markdown, **bold**) only when it's missing. A formula
  is a black PNG on the CDN, encrypted as a picture ("WhatsApp Image Keys"): its keys
  are in the outer `messageContextInfo.botMetadata.unifiedResponseMutation`, under the
  SHA-256 (hex) of its URL. It downloads through `MediaData` under a `model.RichMedia`
  ID, is tinted to the text's color, and shows as text until then (`richresponse.go`
  in `internal/wa` and `internal/ui`).
- An album is a grid of pictures; a reply to it from one of its pictures (or a double click
  on it) stands for the whole album with `Message.Whole`, quoting the albumMessage's ID and
  counts, unless "Reply to this photo" is picked. Privacy mode hides albums, sticker rows,
  the pinned banner, scheduled messages and typists as one, revealing each under the
  pointer.
- A sticker reaction is a `stickerMessage` of its own whose `messageContextInfo` points to the
  message it reacts to (a `STICKER_ANNOTATION` association, 11); taking it back is deleting
  that sticker message for everyone. It's no message here: `parse` files it under the message,
  in `wz_sticker_reacts` (`internal/wa/stickerreact.go`), its file downloads under the chat and
  its own ID (`mediaBlob`), and `msgColumns` reads a message's with a subquery
  (`Message.Stickers`). Each person keeps their newest 20 (`model.StickerReactsMax`): a
  21st of yours takes your oldest back, and the who-reacted list takes yours back one by one
  (`TakeBackSticker`). Phones show them along the bubble's bottom edge, from its edge or from
  the emoji pill, the newest first and in front, about two lines of text tall (36 dp); past
  what fits in that row they go on around the bubble, up its other side and back along its
  top to above the row's start (over the message above). The ring is as wide as the bubble
  (after the pill, when there is one). The rows squeeze together down to 80% of a sticker
  apart (the side keeps its spacing), and the oldest that still don't fit don't show
  (`stickerRing`: 12 of 18 around a two-line bubble, 6 around "Tes", 4 after its pill). From
  a phone's screen recordings: a new one fades in at full size within two frames while the
  others glide one place along the ring in about 200 ms, easing out; one that no longer fits
  goes at once, and a pill coming or going moves them all at once (`stickerReactions`,
  `internal/ui/stickerreact.go`). Every other one leans the other way, and their corners are
  rounded.
  WhatsApp shows none in a channel, in a community's announcements or on a sticker message
  (`takesStickers`), and its phones can't give one yet, so the reaction picker's Sticker tab is
  an extra feature (`prefStickerReact`).
- A sticker with a sound (`Message.Sound`) is a `stickerMessage` whose `audio` is an
  `audioMessage` (Opus in OGG, with a file, key and link of its own), inside an
  `audioStickerMessage` envelope; phones send it as `type="media"`, `mediatype="sticker"`,
  which hypermeow's patch does. A stored sticker's blob is the `stickerMessage` with its
  audio, so the recent and favourite ones keep theirs: whatever sends or quotes one puts it
  back in the envelope (`wrapSound`, `internal/wa/audiosticker.go`). A sticker reaction goes
  with its sound too, the association outside the envelope (phones show it as one), and
  plays none here; channels take it without the sound. In the picker and on reactions a
  badge with bars marks one (`soundMark`), as on phones. No sync names a sticker's sound (a
  favourite of your own comes back as an app state action without it), so `putSticker` keeps
  the one it knows, and `soundsFromChats` finds a phone-made favourite's in its message. It
  shows a speaker in its corner and plays through the voice messages' player, once per
  click, the animation starting over with it (`internal/ui/audiosticker.go`).
  `/sticker include-audio` makes one (`internal/sticker/sound.go`).
- GitHub's API gives 60 requests an hour to an address without a login, shared by
  everyone behind it (a carrier's NAT used them all within 20 minutes of each reset).
  When it answers 403 or 429, `update.Check` reads the latest release from github.com's
  redirects (`checkWeb`: `releases/latest` goes to `releases/tag/<tag>`) and HEADs the
  files by name, which don't count. Downloads never used the API.

If a doc and the source disagree, trust the source for the pinned version. If you bump a
dependency, re-read the changelog and fix any deprecations in the same change.

## Layout

```
cmd/whatsup/        desktop app entry point (-demo for fake data, -debug for protocol logs;
                    -headless runs the watch app's server without a window, see internal/remote)
cmd/screenshot/    headless renderer that writes UI previews to PNG (for docs and review)
cmd/memprobe/      Windows memory benchmark: clicks through stored or demo chats, prints memory;
                   -scroll scrolls instead and prints frame times and the frame rate
cmd/winres/        draws the app icon (icon.App) into the .exe's resources and installer/whatsup.ico;
                   run `go generate ./cmd/whatsup` after changing the icon, and commit both
cmd/signrelease/   signs a release's SHA256SUMS with the update key (CI), or makes a new key
installer/         the Windows installer (Inno Setup), per user in %LocalAppData%\Programs
internal/model/    Chat/Message/Event types and the Backend interface the UI talks to
internal/ui/       Gio UI: login/QR, nav rail, pages (chats, status, channels, communities,
                   settings), conversation and composer (an album's pictures as one grid in
                   album.go),                    contact/group info panel (a person's
                   or business's sections in contactinfo.go), editing a
                   group's name, description and picture in place and
                   viewing a picture big in groupedit.go and photoview.go, texts cut to a
                   number of lines with "Read more" (a group's description, a status's
                   text and caption) in readmore.go, and the
                   overlays: context menus (popup.go), dialogs and toasts (dialog.go), emoji
                   picker (emoji.go, data in the generated emojidata.go, skin tones
                   in skintone.go from the generated emojitones.go table), media viewer
                   (viewer.go) and the volume slider of videos, statuses and voice
                   messages (volume.go, an app preference); channels (channels.go: the
                   list, suggestions that open as a preview, Discover more) and what you
                   do with one (channelinfo.go: its menus, info panel, the Follow bar,
                   Create channel; mute, unfollow, delete, reacting to updates, posting
                   in your own); the send view for picked, pasted and dropped files
                   (sendview.go), its photo editor (mediaedit.go) and the rendering of
                   edits and the send queue (editrender.go); replies, @mentions and
                   select mode live in compose.go; editing your messages (in the composer)
                   and the Edit history dialog in edit.go; Message info (who got and read
                   one of your messages, and when; it takes the info panel's place) in
                   msginfo.go; profile pictures and their placeholders (a person's initial
                   on a color from their ID, a General chat's speech bubble) in avatar.go; link previews, in bubbles and
                   over the composer, in linkpreview.go; drafts (what a chat's composer
                   and send view held when another chat opened, and the list's "Draft:")
                   in draft.go;
                   document cards and the voice/audio player in files.go; polls (voting by
                   clicking an option), maps, shared contacts and events as cards in bubbles
                   in cards.go, and a poll's votes or an event's answers (the Message info
                   panel's other mode) in votes.go; selecting message
                   text in textsel.go; searching a chat's messages (the panel that takes the info
                   panel's place) and a group's members in chatsearch.go; the chat list's
                   search (chats, archived ones too, contacts and every chat's messages) in
                   listsearch.go; custom lists as filter chips and New list in lists.go; the composer's
                   formatting toolbar in formatbar.go; the attach
                    menu, file tray and poll dialog in attach.go; slash commands (their
                    picker over the composer and the notes only you see) in slash.go; emoji
                    shortcodes (":mo" offers matching emojis over the composer, a typed
                    ":moai:" becomes 🗿, Discord style) in shortcode.go; scheduled
                   messages as bubbles after a chat's newest (send now, edit, cancel) and
                   the AFK bar above the chat list, the send button's menu (Schedule message,
                   View once) and the Schedule message dialog in scheduled.go; saved messages
                   (Settings > Extra features > Snippets, the snippets /snippet offers in the slash picker: /snippet <name> fills
                   the composer, /snippet send <name> sends it, their {variables}
                   and /catch's payload dialog) in snippets.go; and
                   the Extra features settings page in extras.go (the app's own features,
                   such as slash commands, Sticker reactions (the reaction picker's Sticker tab), Extended mentions (one switch for @admin, custom mentions, @Tim frontend: people you
                   pick in a group, named and mentioned like @admin, in custommention.go, and mentions in private chats and your own chat, of the other person and you), the Privacy mode toggle, Block screen
                   recording and Raw photos: each off until turned on), and
                   its Ethically gray features page (Edit history, Keep deleted messages, Replay view
                   once, and commands marked Gray, like /ghost, each with a switch of its own);
                   the Performance settings (switches for animations, smooth scrolling and
                   GIF/sticker autoplay, and an Advanced page of memory and CPU knobs with
                   live memory numbers; app prefs kept in the package's `perf`) in perf.go;
                   files uploading and downloading (the pill in a picture's corner, with its
                   size, then the percentage and the time left beside a ring around an X; the
                   ring alone on documents, audio and in the viewers) in transfer.go;
                   view once messages (opened once, screenshots blocked) in viewonce.go;
                   Locked chats (Chat lock: the page, its row, the secret code's dialog) in chatlock.go;
                   posting your own status
                   (its menus, the text composer, photos through the send view) in statuspost.go;
                   Status privacy (the audiences, one chosen; an audience's people; an audience of
                   your own's name and emoji, sliding in over the Status list like New chat) and
                   a contact's Hide/Unhide menu in statusprivacy.go; the Status list's Hidden
                   section (contacts you hid) in status.go;
                   who saw one of your own status updates and the replies to it (the eye under
                   it in the viewer, and its "Viewed by" sheet) in statusviews.go;
                   status mentions (a status's poster mentioning you or the group: a card in
                   the chat that opens the status, and the viewer's "Mentioned privately") in
                   statusmention.go;
                   animation helpers in anim.go; the missed messages' count over the chat list's bottom
                   (100 or more of them) in catchup.go; the banner above the chat list and the history
                   sync's dialog in syncprogress.go; animations resting while the user
                   is idle in resting.go; the "N unread messages" divider a chat
                   opens at in unread.go; sticker reactions (a row of stickers along
                   the bubble's bottom edge, the reaction picker's Sticker tab, and their rows in who reacted)
                   in stickerreact.go; stickers with a sound (their speaker button) in audiosticker.go;
                   the ⌄ button that goes back to the newest message
                   (with the unread count) and the day pinned at the top while a chat
                   scrolls in scrolldown.go; system messages ("Alice added Bob", missed
                   calls: grey chips down the middle) in system.go; group invite links (the dialog that joins
                   one) in invite.go; a community's announcements (cards down the
                   middle headed by their sender, a forward button beside them, and
                   "Only community admins can send messages" for members) in announce.go;
                   the replies to one (a pill on its card's bottom edge, after the reactions, and
                   the small chat it opens, floating over the conversation) in replies.go;
                   chat actions shared by menus and info panels (mute choices, lists,
                   clear/exit/delete confirms) in chatactions.go; the open chat's ⋮ menu and
                   the settings it shares with the info panel (disappearing timer, chat
                   theme, encryption code, Add member, invite link) in chatmenu.go; chat
                   themes (WhatsApp's color schemes, vibrant, tonal and minimal, and the
                   wallpaper: a theme's, a plain color or a photo of yours; per chat or for
                   every chat) and the Chat theme dialog's pages in chattheme.go, a photo
                   wallpaper (cropped around a point you pick on its Photo position page,
                   only the part that shows decoded) in wallphoto.go, one set for everyone in a chat
                   (theirs over yours, and the panel's Everyone rows) in sharedtheme.go, their tables
                   read from WhatsApp Web's modules in chatthemes.go, and the App theme color
                   (Settings > Appearance > App theme, the accent across the app) in apptheme.go; palettes
                   (the same page's Palette: Catppuccin, Tokyo Night, Gruvbox, Everforest, Solarized or Ayu
                   instead of WhatsApp's colors,
                   a flavor each for the light and the dark theme, the Color grid then offering the
                   flavor's hues; `schemePalette` works a whole Palette out of a flavor's ~20 colors)
                   in scheme.go, their colors in schemes.go. Under a palette a chat's theme is that
                   palette with the theme's hue as the accent (`UI.themed`, `themeHues`), never
                   WhatsApp's colors; the
                   info panel's own pages (starred messages, group permissions, member
                   changes) in infopages.go, and a chat's Media, links and docs page (the
                   Media panel's tiles and rows for one chat) in infomedia.go; the Media panel (the rail's Media button:
                   media, docs and links from every chat, or one chat's) in gallery.go; the list column's
                   draggable edge and hiding it (the open page's rail button, Ctrl+Shift+L) in split.go; a sender's run of stickers, side by side as many to a
                   line as fit, in stickerrow.go; video notes (a circle like a sticker, without a
                   bubble, muted and looping through `gifFrame` once the file is here, a click plays
                   them with sound and a progress ring) in roundvideo.go; sticker packs (a shared pack's card, the
                   "View sticker pack" dialog, which sends its stickers and adds the pack to
                   the picker, and the picker's tabs of added packs) in stickerpack.go, and Your stickers (the
                   picker's last tab: the added packs, removed or dragged by a handle into
                   the order of their tabs) in stickermanage.go, and Settings > Performance > Advanced > Stickers (Your stickers, the
                   picker's animation and keeping it open, stickers playing at once, the Lottie
                   frame rate; app prefs read into `perf`) in stickers.go; a text of one to three emojis
                   alone, drawn big without a bubble like a sticker, in jumbo.go; the emoji
                   styles (2D, 2D animated, 3D and custom packs; Settings > Chats > Emoji
                   style) in emojistyle.go, whose labels take their emojis from its hook
                   (label.go); the ⋮ menus' submenus (a row whose arrow opens another menu
                   beside it, by click or as the pointer rests on it) in submenu.go, and the
                   focus helpers (focusTrap, focusSoon) in keyboard.go; an AI's answer
                   (Meta AI's rich responses: headings, lists, code blocks with a copy button,
                   tables and formulas) in richresponse.go; the New chat panel and the
                   New group flow (also "Create a similar group") in newchat.go; the settings
                   pages (profile, account, privacy, chats, appearance, media,
                   notifications, shortcuts, performance, extras, help) in
                   settingsdetail.go (their search in settings.go; media rows and download
                   toggles in settingsmedia.go, devices listed through winmm); the window's zoom (Settings > General > Font size,
                   Ctrl with +, - and 0, and the bubble that shows it) in scale.go; privacy
                   mode (names and messages drawn as bars, pictures blurred, shown under
                   the pointer; the title bar's eye and Ctrl+Shift+P, once the Privacy mode
                   toggle on the Extra features page is on) in privacy.go: `u.hiding` sets `u.secret`, which
                   `u.label`, `layoutSpans`, `drawAvatar` and `messageImage` read; and the
                   headless mode (a windowless host, `-headless`, that keeps the account
                   connected and serves the watch app, with phone-number linking) in
                   headless.go and its server wiring in remote.go
internal/ui/icon/  Material Symbols from SVG path data (symbols.go is generated) and the
                   wallpaper doodles
internal/ui/styledtext/  gio-x styledtext, vendored with a fix for bitmap emoji
internal/command/  slash commands, like Discord's: the list (commands.go), parsing their options,
                   and running them through a Host the UI implements. No Gio here
internal/usercmd/  slash commands the user adds from JavaScript files (docs/commands.md),
                   run by goja: a template or a run function, which runs on a goroutine
                   of its own and asks the UI for everything through `Host.Do` (run.go's
                   `pump`). There are no permissions, on purpose: adding one says it can
                   do anything (ui/usercommands.go). ctx.sock (sock.go) is the whole
                   account with Baileys' names: any message of any kind (wa/rawsend.go),
                   chats and groups, but not logging out or the preferences, which hold
                   the added commands. docs/commands.md lists what differs from Baileys,
                   and docs/commands/whatsup.d.ts types it all: change both with the
                   functions
internal/auto/     AFK replies (/afk), and the /schedule jobs earlier versions queued: wraps the
                   Backend (`withAuto`; the host's, so they go on without a window), sees its events
                   and your sends, and keeps its state in the backend's prefs. In ghost mode
                   (/ghost) it refuses your own sends and schedules, but not its own
internal/sticker/  turns a picture into a 512x512 sticker, with meme text in the embedded Anton
                   font (OFL), and its own lossless WebP (VP8L) encoder: x/image only decodes
                   WebP, and libwebp needs cgo or, translated to Go, adds megabytes. Videos,
                   GIFs and animated WebP become animated stickers through the system's
                   ffmpeg (anim.go), when there is one, and so does a sticker's sound (sound.go)
internal/emojiset/ the emoji sets the styles download: Noto's 2D font, and its 3D
                   and animated emojis one picture at a time (the 3D font alone is
                   148 MB), kept in a folder of the app's data with a pack of the
                   user's own (custom.go). No Gio here
internal/wa/       hypermeow backend: pairing (QR, or an 8-character code for a
                   phone number, paircode.go), events, SQLite message store, name resolution;
                   what a stored message shows, read from its payload (raw_payload, which
                   /catch shows, and edit_payload), in payload.go;
                   counting the messages missed while offline as they come in catchup.go, the history
                   sync's progress in syncprogress.go;
                   messages deleted for me (wz_deleted, so a sync can't put them back) and the
                   Settings > Help "Repair chat sync" action in repair.go;
                   albums (an albumMessage, then each picture pointing back to it) in album.go;
                   sticker reactions (sticker messages filed under the message they react
                   to, wz_sticker_reacts) in stickerreact.go; stickers with a sound
                   (audioStickerMessage) in audiosticker.go;
                   Meta AI's answers (richResponseMessage, forwarded ones too) and the keys
                   of their formulas' pictures in richresponse.go;
                   polls, locations, contact cards and events (cards in bubbles) and the
                   votes and event answers they get (wz_votes) in polls.go;
                   WhatsApp's scheduled messages (conditionalRevealMessage, their reveal
                   keys, wz_scheduled and wz_reveal_keys) in schedule.go;
                   system messages (model.KindSystem), stored with a waWeb stub as their
                   payload and worded when read, in system.go;
                   each person's receipts of your messages (wz_receipts, for Message info;
                   a group message's ticks wait for every member) in receipts.go;
                   channels' details and suggestions (wz_channels) in channels.go, their
                   posts, reaction counts, live updates and actions in channelposts.go;
                   contacts' abouts (cached in wz_meta for the forward picker, with when
                   each was set from a raw usync) and a chat's Advanced chat privacy
                   (LIMIT_SHARING, kept with its info; it can't be set) in about.go;
                   a chat's disappearing-messages timer (wz_chats.ephemeral, for the
                   avatars' timer badge) in timer.go; chats' themes set for everyone
                   (CHAT_THEME_SETTING, their photos in <data>/chat-themes) in chattheme.go;
                   status privacy and your audiences (the status_privacy app state action),
                   the messages that say a status mentioned you or a group (wz_status_mentions)
                   in statusmention.go;
                   hidden statuses (userStatusMute) and the check that a status reaches only
                   the chosen audience in statusprivacy.go;
                   snippets (wz_snippets, their media copied to snippet-media/) in snippets.go
                   and snippetmedia.go; sticker packs (wz_sticker_packs, their stickers in
                   wz_pack_stickers) in packs.go; media retry requests (the phone uploading
                   expired stickers again) in reupload.go;
                   a group's messages shared with people added to it (group history
                   bundles) in grouphistory.go;
                   Chat lock (locked chats and the secret code) in chatlock.go; location
                   requests in locrequest.go; statuses' songs in statusmusic.go
internal/mock/     demo Backend with fake chats (used by -demo and cmd/screenshot)
internal/photo/    scales and compresses photos to send (Standard, HD, Raw) and Shrink
internal/webpanim/ animated WebP (animated stickers), decoded one frame at a time
internal/lottie/   Lottie animations (WhatsApp's Lottie stickers, .was): parsed from JSON,
                   keyframes evaluated (prop.go), filled and stroked by a rasterizer of
                   its own (raster.go, stroke.go) with masks, mattes, trim paths,
                   repeaters, gradients, blend modes and embedded pictures (render.go)
internal/video/    plays videos with the OS's own player (Media Foundation on Windows);
                   other systems return ErrUnsupported and open the system's player app.
                   OpenAudio plays voice messages and audio files the same way
internal/linkpreview/ reads a page's Open Graph tags (or title) for the preview of a link you
                   send; Settings > Privacy > Disable link previews turns it off
internal/osclip/   files and pictures on the system clipboard (Gio's carries only text)
internal/filepick/ the system's "Open" dialog (comdlg32 on Windows; zenity, kdialog or
                   osascript elsewhere), run on its own goroutine
internal/memtrim/  gives memory back to the OS after 10 s without a frame (see ui.Run)
internal/notify/   system notifications: WinRT toasts on Windows (replaced per chat, removed
                   when read, Reply and Mark as read through a COM activator), notify-send
                   or osascript elsewhere
internal/desktop/  tray icon, one instance per data directory, start at login, window icon
                   (Windows; stubs elsewhere), registering the app as the handler of
                   whatsapp: links (links_windows.go), and the system's light or dark theme (Settings >
                   Chats > Theme > System default, read again when the window gets focus)
internal/update/   updates from GitHub releases when the user asks (Settings > Help): checks
                   the signed SHA256SUMS, swaps the executable (the running one moves to
                   .old on Windows) and the UI restarts it with -wait-pid (ui/update.go).
                   Only tag builds (-X main.version=v1.2.3) update
internal/remote/   the watch app's HTTP server: the open account's chats, messages,
                   sending, reactions, search and profile pictures over /v1 with a
                   bearer token, every request run on the UI goroutine (Options.Do), and
                   the headless mode's phone-number linking (login.go). internal/ui/headless.go
                   and remote.go wire it up
internal/termqr/   draws the pairing QR code in the terminal, in half blocks, for the
                   headless mode
internal/accounts/ the WhatsApp accounts linked on this computer (accounts.json), each with
                   a data directory of its own: the first is the data directory itself,
                   the ones added later are accounts/<n>
patches/           go-text and hypermeow patches and apply.sh, which builds third_party/ (gitignored)
```

## Window lifecycle and notifications

`ui.Run` (`internal/ui/host.go`) owns the process. Its goroutine is the UI goroutine
for good, with or without a window: a helper goroutine waits for each window event and
hands it over, so requests (tray, notification clicks, a second launch) are served even
while the window is minimized and Gio draws no frames.

- With the tray icon up and the user logged in, closing the window destroys it, which
  frees its GPU textures, and drops the window's `UI` and the package caches
  (`dropCaches`; add new package-level drawing caches there). The backend keeps running;
  the next window gets a fresh `UI` built from the stored chats plus the latest
  `ConnEvent`. `-background` starts without a window (start at login).
- `-headless` runs the host with no window, tray icon or notifications at all
  (`internal/ui/headless.go`): the account stays connected and `internal/remote`
  serves the watch app. It links with a phone number's 8-character code
  (`internal/wa/paircode.go`) or the QR code, drawn in the terminal by
  `internal/termqr`. The token is `-token`/`$WHATSUP_TOKEN`, kept from then on.
- Every backend event goes through `host.poll`: the notifier (`notifications.go`) sees
  them all, and the window's `UI` gets them through `hostBackend.Poll`. Only
  `MessageEvent`s with `New` set notify; backends set it for messages that just arrived
  (not history, edits, reactions or repeats).
- Several accounts can be linked; one is open (connected) at a time, to keep memory
  low. Switching (`internal/ui/accounts.go`: the ⋮ menu's "Switch account" and the
  login screen) closes the open backend, opens the other one through `Options.Open`
  and gives the window a new `UI`. The theme and other `appPrefs` carry over. Logging
  out with another account linked opens that one and takes the logged-out account
  off the list; so does switching away from an account that isn't linked.
- Notification rules follow WhatsApp: one per chat, nothing while the window has focus,
  muted and archived chats only for mentions and replies to you, removed once the chat
  is read (here or on another device). Preferences are `Backend.Pref` keys, on unless
  "off" (`prefNotify*`, `prefBackground`).

## Conventions

- Keep the UI immediate-mode: state lives in plain structs, and every frame is rebuilt
  from that state. Don't cache widget trees.
- Keep UI code free of protocol types. The UI only sees `internal/model`; `internal/wa`
  converts hypermeow events into model events. The UI drains them with `Backend.Poll` on
  the window goroutine, so UI state never needs locks.
- hypermeow stores keys and sessions, not messages. `internal/wa/store.go` keeps chats and
  messages in `wz_*` tables of the same SQLite file (`%AppData%\WhatsUpClients\whatsup.db`).
- A message is stored as its payload, the waE2E protobuf it came or went as
  (`raw_payload`), plus its latest edit's (`edit_payload`). Everything it shows (media,
  thumbnail, file, link preview, quote, mentions, cards, buttons...) is read from them by
  `rawMsg.fill` (`internal/wa/payload.go`), the way `parse` reads a message that arrives;
  don't add a column for something the payload holds. The columns are only the envelope
  (sender, time), what happens to a message later (receipt, reaction, star, pin, edit,
  revoke, opened) and `kind`, `media` and `text`, copies kept for queries. Your own
  messages get a payload before they go (a file's, before its upload) and
  `setRawPayload` replaces it as they're sent. `dropOldMessages` drops the messages of a
  database from older versions, which kept them in columns of their own, once.
- Never call into hypermeow's device store inside a `wz_*` write transaction. It writes
  to the same SQLite file and would block until the busy timeout (see `onHistory`).
- Don't drop messages the app can't show: `parse` stores them as `KindUnsupported` ("This
  message couldn't load"). Add harmless protocol fields to `noContentFields`
  (`internal/wa/interactive.go`) instead. Business message buttons live there too.
- `u.msgs` is a window of the open chat, not all of it: pages of 100 load as the list
  nears either end, and at most 400 stay loaded (`internal/ui/paging.go`). Don't assume a
  message is in `u.msgs`; `jumpTo` loads the messages around one that isn't.
- One-to-one chats are keyed by LID when a mapping is known (`canonical`), because
  hypermeow treats the LID as the stable identity.
- A channel (newsletter) is stored like a chat in `wz_chats`/`wz_messages` and is left out
  of the chat list, but it is nothing like a chat on the wire (`internal/wa/channelposts.go`).
  Its posts come unencrypted, as `<message>` stanzas while you follow it and in pages from
  `GetNewsletterMessages`, and are named by a server ID (kept in `wz_channel_posts`) for
  reactions, view receipts and paging. Nobody sees who reacted: the server sends counts per
  emoji (with fetched posts, and in `NewsletterLiveUpdate`s, granted a minute or two at a
  time, so `liveUpdates` renews them while the channel is opened last), and the message's
  reaction column is made from them plus your own reaction (`postSummary`), never by
  `putReaction`. An edit comes as the new content under the post's ID with
  `NewsletterMeta.EditTS`, a delete as `edit="8"` with an empty body (`onChannelMessage`).
  The server keeps about a month of updates and answers an older page with nothing;
  `olderPosts` pages back while the list nears its top (an `OlderEvent`). Files are
  uploaded as they are (`UploadNewsletter`, its handle sent as `MediaHandle`), so a
  forward between a channel and a chat uploads the file again (`reupload`). The list of
  followed channels has no follower counts: `refreshChannel` asks for each. In the UI
  `channelByID` also finds suggested channels (they open as a preview with a Follow bar);
  use `followedChannel` where it must be one you follow. Status updates
  live in `wz_status`. Community structure is in the `parent`, `community` and
  `announce_sub` columns of `wz_chats`, filled from `GetJoinedGroups` on connect.
- Measure against real WhatsApp Desktop screenshots instead of guessing sizes. Use
  `cmd/screenshot -compare`, which renders the same view at the screenshot's scale next to
  it (see Commands). Full-window screenshots at 2000px wide are 1.22 px/dp; native
  2560x1600 crops are 1.5616 px/dp.
- Sizes are in `unit.Dp` / `unit.Sp`, never raw pixels. Convert with `gtx.Dp` / `gtx.Sp`.
- Colors live in `internal/ui/theme.go` (light and dark palettes). Don't hard-code colors
  in widgets.
- Watch memory use. Low RAM is the reason this project exists. Measure with
  `cmd/memprobe` before and after a change; the private working set is what Task Manager
  shows. Keep caches bounded by bytes, not just entries (see `imageCache`).
- UI tests run on a clock of their own (`internal/ui/main_test.go`): 15:00 UTC on a fixed
  day, moving on in real time, read by the mock (`mock.Clock`) and the UI. The demo chats
  are dated "today at 09:02" by it, so on the real clock tests passed in one time zone or
  hour and failed on CI, which runs in UTC. Use `testNow()` in tests, never `time.Now()`,
  and backend code should read its clock (`b.now()`), not `time.Now()`.

## Animations

The helpers are in `internal/ui/anim.go`. Each frame computes an animation's progress
from `gtx.Now`; a moving one asks for the next frame, and nothing asks at rest
(`TestIdleAtRest` checks this).

- Settings > Performance > Animations (`perf.animations`) makes `tween` and `follower`
  jump to their end. New animations built on them obey it for free; anything that
  steps itself from `gtx.Now` (the typing dots, the jump-to-message glide) checks it.
- Once the user hasn't touched the keyboard or mouse for `idleAfter` (a minute), GIFs
  and animated stickers show a still picture until the next input (`u.rest`,
  `resting.go`): `animFrame` and `gifFrame` refuse, so new things that play on their
  own should go through them or check `u.rest.on`. A video note playing with sound
  goes on.
- `tween` is an on/off progress (a popup opening, a panel sliding) that turns around
  midway without jumping. `follower` glides a number to a new target (tab underlines),
  and `switcher` moves a highlight between items (the open chat, the active rail
  button). Hovers and other per-widget fades go through `u.hover` and `u.anims`.
- A closing overlay keeps its state with a `closing` flag (or a "ghost" copy of what
  it showed) and draws with `fadeOut(gtx)` while it fades, so clicks go through.
  Check `isOpen()` or `shown()` rather than the raw fields.
- Don't animate icon or `cachedGlyph` colors: both are cached per color. Cross-fade
  two colors with `withOpacity`.
- Keep opacity layers small (menus, pickers, rows). For big areas, fade a backdrop's
  color and the parts on it one by one, or cover content on a plain background with a
  `veil` of that background.
- Lay out vertical lists with `u.scrollList`, not `List.Layout`: besides the scrollbar,
  it takes the mouse wheel before the list and a critically damped spring eases the
  notches in, its speed never jumping, even when a notch comes mid-scroll (`wheelList`,
  `internal/ui/scroll.go`). On Windows, touchpad deltas (not multiples of 120) move
  the list at once.
- Frames go out one per display refresh, but start unevenly (4.5 to 7.5 ms apart at
  165 Hz), and steps worked out from those times judder. The window's `gtx.Now` comes
  from `frameClock` (`anim.go`), which moves by whole refresh intervals while frames
  follow each other. Tests and `cmd/memprobe` draw with the real (or test) time.
- Film an animation with `cmd/screenshot -film` (see Commands) to check its frames.
- Run `gofmt`, `go vet ./...` and `go build ./...` before you finish.

## Commands

```sh
sh patches/apply.sh            # once after cloning: builds the patched go-text and hypermeow
go run ./cmd/whatsup            # run the app (links to WhatsApp via QR code)
go run ./cmd/whatsup -demo      # run with fake chats, no network
go run ./cmd/whatsup -background  # start in the tray, without a window
go run ./cmd/whatsup -headless  # no window at all: the watch app's server (internal/remote)
go run ./cmd/screenshot        # render preview PNGs into ./docs/
# Every screenshot in README.md (the list is readmeShots in cmd/screenshot/readme.go;
# snippets.PNG has no scene hook and stays handmade):
go run ./cmd/screenshot -readme -w 1536 -h 841 -scale 1.25 -out docs/screenshots
go run ./cmd/memprobe -demo    # memory benchmark (Windows); -data <copy of the data dir>
# Scroll the chat list for 1200 frames and print frame times, CPU, GCs, the frame
# rate and late frames; -ballast adds live heap like a long session's, -cpuprofile
# writes a profile. -chat scrolls the first chat's messages instead, and -size sets
# the window in dp (1706x1040 is about a maximized 2560x1600 window at 150%):
go run ./cmd/memprobe -data <copy> -scroll 1200 -ballast 60 -cpuprofile cpu.pprof
go run ./cmd/memprobe -demo -scroll 2000 -size 1706x1040 -chat
go vet ./... && go build ./...

# Side by side with a WhatsApp screenshot (writes compare.png and ours.png).
# -view: chats, archived, status, channels, communities, settings, general, profile,
# account, privacy, lastseen, blocked, chatsettings, appearance, apptheme, notifications, shortcuts, extras, help,
# stickers, info, statusviewer, contact (a group member's contact info:
# -contact <id>, default the demo business vivy@lid)
go run ./cmd/screenshot -compare shot.webp -crop 0,0,2000,1250 -scale 1.22 -view status
# A crop of the right edge of a 2560x1600 window, with the info panel scrolled:
go run ./cmd/screenshot -compare info.png -crop 0,0,795,1597 -win 2560,1600 -right \
    -scale 1.5616 -view info -infoscroll 7 -infooffset 40
# Render one overlay with demo data (menu, accounts, loginaccounts, slash, slashkick, slashcalc, slashrun, scheduled (scheduled messages and the AFK bar), catchup (missed messages being counted), syncbar (the history sync's banner), syncing, syncwaiting, syncdone and syncstopped (its dialog), sendmenu (the send button's menu: -at 1858,1078 with -ochat work), schedule (Schedule message), ghost (/ghost; open a
#                     group: -ochat work), chatmenu, mute, lists, msgmenu, stickermenu, emoji, sticker, viewer, forward, forwardpick, reply, replyphoto, linkpreview, invite, groupedit (a group's info being edited: -ochat fams, groupname/groupdesc/groupphoto), descmore (a long description cut with Read more), statusmore, statuscaption, statuswhole (a long text status and caption, and the caption shown whole), picview, linkbar (the WhatsApp links bar), channellink,
# delete, select, edit, edits, reactions (who reacted: -ochat work), replies (an announcement's: -ochat work-ann), transfers (files uploading and downloading: -ochat ibuk -h 2400), stickerreact (sticker reactions on the chat's last messages), stickerring (20 of them around a bubble), stickerreactors (who gave them), stickersound (stickers with a sound, and reactions: -ochat work), soundpicker (the picker with some), reactpicker (the reaction picker, with its Sticker tab), statusviews (your status's Viewed by sheet), statusmention and statusmentioned (a status mention's card, and the status it opens: -ochat work), mention, mentioned, shortcode (the :emoji: picker), votes (a poll's or event's votes: -ochat design or fams), search (WHATSUP_DEMO_SEARCH=<query>), membersearch, listsearch (the chat list's search, the same variable), listchip, newlist, listpick (a bot's list of choices: -ochat shop), reactbar (a hovered message's React button's), report (Report's question for the last message received), selectchats, applock (setting it up), applockon, lockscreen, afklist (the AFK list settings), zoombubble, zoommenu, privacy (also
# privacystatus, privacycommunities), pack and packtab (a sticker pack's dialog, and the picker with the chat's packs added: -ochat ririiiin), mypacks and mypacksdrag (Your stickers with them, and its first pack dragged); your own commands: usercmds (their page), usercmdadd (its dialog), usercmdpick (one in the picker); the Media panel:
# gallery, gallerydocs, gallerylinks, galleryselect, chatgallery, starredall (the ⋮ menu's Starred messages); the open chat's convmenu, timer, theme,
# encryption, addmember, invitelink, left (a group you left: -ochat fams), and its info pages perms, starred, changes;
# the Chat theme dialog's pages theme, themebubble, themewall, themecolor, and accent (the App theme color Red);
# custom mentions: mentions (a group's page), custommention, newmention (its name's error), custompick (the picker offering them), mentionpeople (a message's custom mention clicked: its people);
# privatemention (the picker in a private chat: -ochat ririiiin);
# the list column listwide, listnarrow, listhidden; the send view: tray, sendedit, sendcrop, sendfilter, senddoc, sendslash (the command picker over the caption), with
# WHATSUP_DEMO_PHOTO=<a photo> to edit) into <out>/overlay-<name>.png:
go run ./cmd/screenshot -overlay msgmenu -at 700,300 -out /tmp/shots
# channels: channelinfo (-ochat techdaily@newsletter, or whatsupnews@newsletter for one of
# your own, bola@newsletter for a suggestion's preview; convmenu and msgmenu work there
# too), channelnew (Create channel), channeladd (the ⊕ menu);
# Film an animation into <out>/film-<name>.png: frames -step apart, opening on top and
# closing (Esc) below. Also info, message, reorder, typing, typists (a second person
# typing in a group, then the first stopping: -ochat work), ghost (on, then off), privacy (on, then off),
# privacyhover (privacy mode on, the pointer at -at), vote (in a poll: -ochat design,
# moving the vote below), scroll (the wheel turned up at -at, then a message comes),
# and hover (the pointer at -at):
go run ./cmd/screenshot -film msgmenu -at 700,300 -scale 1 -w 1100 -h 700 -step 40ms -out /tmp/shots
# Draw with a palette (catppuccin, catppuccin-macchiato, catppuccin-frappe, tokyonight,
# tokyonight-storm, tokyonight-moon, gruvbox, everforest, solarized, ayu), or palette:hue for
# another of its accents; the overlay palette is the App theme page with Catppuccin chosen:
go run ./cmd/screenshot -scheme tokyonight:red -out /tmp/shots
# Render your real stored chats instead of demo data (no network):
go run ./cmd/screenshot -compare shot.webp -crop 0,0,2000,1250 -scale 1.22 \
    -data "$APPDATA/WhatsUpClients" -view channels
```

## Committing

- Stage files by name (`git add path/to/file.go`), never `git add -A` or `git add .`.
- Never commit `third_party/` (the patched go-text that `patches/apply.sh` generates,
  ~56k lines) or `.idea/` (IDE settings). Both are gitignored; if either shows up as
  untracked, the `.gitignore` is missing or out of date, so sync with `origin/main`.
- Check `git diff --cached --stat` before committing. A change of tens of thousands of
  lines means something generated got staged.
- Before committing on `main`, check that it isn't behind `origin/main`
  (`git fetch && git status`), so the commit lands on the current code.
