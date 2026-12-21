# Dependency patches

`typesetting.patch` patches go-text (`github.com/go-text/typesetting`, Gio's
text library) to use far less memory for fonts, and `hypermeow.patch` patches
hypermeow (`github.com/polymorfa/hypermeow`) so it decrypts status updates,
can send to some of status@broadcast, can take scheduled messages back, asks
for missed messages in batches, sends stickers with a sound as stickers,
sends chat themes as chat themes, reads a group's Send message history
setting, and can send a message to some of a group's members (a group
history bundle).
`go.mod` replaces the modules with `third_party/typesetting` and
`third_party/hypermeow`, which `apply.sh` builds from the Go module cache and
which are not checked in:

```sh
sh patches/apply.sh
```

Run it after cloning, and again when a patch or a patched module's version in
`go.mod` changes. Until then the build fails with "replacement directory
./third_party/typesetting does not exist".

What `hypermeow.patch` does (marked `WhatsUpClients patch`):

- `message.go`: since November 2026 WhatsApp delivers status updates as
  `<status from="status@broadcast">` stanzas with the `<enc>` nodes a
  `<message>` had. hypermeow (and upstream whatsmeow) handled `<status>` as
  a plaintext newsletter update only, and acked and dropped the rest, so no
  status arrived. One with `<enc>` now goes through `handleEncryptedMessage`;
  the node keeps its tag, so the ack is still `class="status"`.
  `status_patch_test.go` checks it. Drop the patch once hypermeow does this.
- `send.go`: `SendRequestExtra.StatusRecipients` sends a message to the
  people it lists instead of the whole audience of `status@broadcast`
  (WhatsApp's `statusJidList`). A status goes to the audience chosen on the
  phone this way (`statusAudience`), and a like, a reaction, to its poster
  alone (`internal/wa/statuslike.go`).
- `status_patch.go`, `send.go`: a message to `status@broadcast` goes to LIDs
  alone, your own account's included (`statusLIDs`). The server answers a
  list that mixes phone numbers and LIDs with error 400 (whatsmeow issue
  1293), and hypermeow added your own phone number to every list: a like,
  sent to its poster's LID, never went. LIDs come from the store, missing
  ones from the server (one usync); someone without one is left out.
- `send.go`: a `MESSAGE_UNSCHEDULE` protocol message (taking a scheduled
  message back) goes with `edit="7"`, as phones send it. hypermeow sent it
  with no edit attribute.
- `send.go`: a group status revoke, wrapped in `groupStatusMessageV2`, takes
  its edit attribute (7 for your own, 8 as an admin) from the inner protocol
  message. A bare revoke is acked as a chat revoke and leaves the status up.
- `send.go`: a sticker with a sound (`audioStickerMessage`) goes as
  `type="media"` with `mediatype="sticker"`, as phones send it. hypermeow sent
  it as `type="text"`. `audiosticker_patch_test.go` checks it.
- `send.go`, `download.go`: a chat's theme for everyone (`CHAT_THEME_SETTING`)
  goes as `type="media"` with `mediatype="chat_theme"`, without which phones
  drop it, and `MediaChatWallpaper` uploads and downloads its photo.
  `chattheme_patch_test.go` checks it.
- `group.go`, `types/group.go`: a group node's
  `member_share_group_history_mode` is parsed into `GroupInfo`'s
  `MemberShareHistoryMode`, so the app knows whether only admins may share a
  group's recent messages with people they add ("Send message history").
- `send.go`: `SendRequestExtra.GroupRecipients` sends a group message to the
  people it lists (and your own devices) alone, encrypted to each of their
  devices rather than with the group's sender key, as WhatsApp Web sends a
  group history bundle to the people just added (`sendGroupDirect`).
  `upload.go`: `UploadGroupHistory` uploads such a bundle under document
  keys and the `group-history` MMS path.
- `offline_patch.go`, `client.go`: missed stanzas are asked for in batches
  (`<ib><offline_batch count="200"/></ib>`). The login says pull mode, but
  nothing asked, and the server sent about 20 messages a second (10,000 of them
  took nine minutes). `handlerQueueLoop` counts the stanzas it has handled and
  asks again while two batches or less are left, so at most 600 are under way.
  The handler queue holds 2048 for that (256 upstream): a full one resets the
  connection. `offline_patch_test.go` checks it.
- `appstate/decode.go`: a snapshot whose stored MAC doesn't match its records
  is tolerated, as patches already were in hypermeow. A companion that once
  sent a patch encoded from a divergent hash poisons the server's stored
  hash for that collection, after which every snapshot fetch fails
  verification and nothing in it (a deletion for me, a cleared chat) ever
  syncs again except through the phone's recovery copy — which the phone
  answers late or not at all. Every record's content and index MAC is still
  verified and decrypted; only the collection-level equality is skipped, and
  the hash computed from the records becomes the local state. Drop once
  hypermeow tolerates it.

After `go get github.com/polymorfa/hypermeow@main` run `apply.sh` again; if
the hunk no longer applies, regenerate the patch as below.

What `typesetting.patch` does (each change is marked `WhatsUpClients patch`):

- `font/opentype/tables/glyphs_glyf_src.go` and its users in `font/`: glyphs
  are parsed on demand. Upstream parses a font's whole `glyf` table when it
  loads, about ten times the table size in heap (17 MB for MS Gothic).
- `font/opentype/bytes.go`, `reader.go`: a `BytesReader` resource returns
  tables as subslices instead of copies (the bundled fonts, see
  `internal/ui/fonts.go`).
- `fontscan/mmap*.go`, `footprint.go`: system fonts are memory-mapped
  (copy-on-write) instead of read into the heap.
- `fontscan/anywhere.go`, `fontmap.go`: a character that no font of the query's
  families (or close to them) has is looked for in every font there is before
  it's drawn as a box. Gio never calls `SetScript`, so without this, Thai,
  mathematical letters and many symbols were boxes where fonts of theirs were
  installed. Private use runes still are: icon fonts cost up to 37 MB to open.
- `font/font.go`, `font/renderer.go`: a `Font.BitmapHook` can replace a bitmap
  glyph's picture (`GlyphDataBitmap`), which the emoji styles draw their 3D and
  custom emoji with (`internal/ui/emojistyle.go`).

To move to another version of a patched module, change `go.mod`, run
`apply.sh`, fix any rejected hunks in `third_party/<module>`, and regenerate
the patch from a clean copy of the new version (typesetting shown):

```sh
cd "$(mktemp -d)" && cp -R "$(go env GOMODCACHE)/github.com/go-text/typesetting@<version>" ts &&
    chmod -R u+w ts && cd ts && git init -q && git add -A && git commit -qm upstream &&
    cp -R <repo>/third_party/typesetting/. . && git add -A &&
    git diff --cached > <repo>/patches/typesetting.patch
```
