# Changelog

All notable changes to WhatsUp Clients are documented in this file.

The **Release** workflow (`.github/workflows/build.yml`) publishes the section
for the tagged version to GitHub **verbatim** as the release notes. Conventions:

- One section per release, headed `## [vX.Y.Z] - YYYY-MM-DD` (newest first).
- Everything under the heading until the next `## [` heading is published as-is.
- Write for end users: what is new, what is fixed, and which file to download.

## [v1.9.45] - 2027-01-01

### ✨ New

- **Voice and video calls in your chats** — calls now show as cards in the chat they happened in, like on your phone: missed calls in red, silenced calls ("While in Do Not Disturb"), how long a call lasted, "Answered on another device", and "No answer" for your own. The chat list and notifications show calls too.

- **Albums act as one message** — right-click anywhere on an album for its menu: React and Pin go to the whole album, and Forward, Star, Download and Delete take every picture. With **Keep deleted messages** on, you can reply to a message its sender deleted.

- **Member tags and the Admin pill** — set your own tag in a group ("Tech lead") from your row of the member list; others' tags show beside their names. Admins' messages show an amber **Admin** pill once the admin turns on **Show admin tag in chat**. The group info panel now follows WhatsApp Web's order, and **Group permissions** gains **Send message history**.

- **Restricted chat recovery** — while a chat's Restricted chat is on, its messages are marked as unavailable on linked devices; once it's off, the app asks your phone for them again (a waiting message's menu also has **Request again**).

- **Group default reactions** — groups that set their own default reactions (WhatsApp Plus) offer them in the reaction bar; the group's info has a new **Group reactions** page to see and change them.

- **Time format** — Settings > Chats > Time format picks a 12-hour clock, a 24-hour one, or the system's (the default).

- **The window opens at the size it had** — maximized or not; the Media panel fits narrow windows with its tabs on their own row.

### 🐛 Fixes

- **Opening a chat with thousands unread no longer freezes** — the first unread message is found in one step instead of paging back through the chat.

- **Long texts no longer fill the memory** — typing in a long message used to keep hundreds of MB until the window closed; text layouts are now bounded by size.

- **The scrollbar no longer wiggles after a jump** to an old message.

- **Smoother wheel scrolling** — the mouse wheel glides like WhatsApp Web in Chrome, carrying its speed into the next notch instead of lurching.

## [v1.9.44] - 2026-11-30

### ✨ New

- **Snippets you can edit before sending** — `/snippet <name>` now puts the
  saved message in the message box instead of sending it at once, with its
  `{variables}` filled in, so you can change a word or add something. Press
  Enter again to send. `/snippet send <name>` still sends it straight away,
  and `/snippet` on its own lists your snippets. A snippet that is a picture
  or a file can't be typed, so it offers **Send it** instead.

- **Repair chat sync** — Settings > Help has a **Repair chat sync** button for
  when a message you deleted on one device still shows on the other. It asks
  your phone for a fresh copy of the data that carries deletions and cleared
  chats; keep the phone online and unlocked while it answers.

### 🐛 Fixes

- **Messages deleted for me stay deleted** — a message you deleted here is
  remembered, so a later history sync or a re-delivery no longer brings it
  back.

- **Select in the message menu** — a message's menu offers **Select** again.
  Clicking it picks that message, and Shift+clicking another selects the range
  between them.

## [v1.9.43] - 2026-11-30

### ✨ New

- **Emoji styles** — choose how emojis look under *Settings > Chats > Emoji
  style*: **2D** (Noto Color Emoji), **2D animated**, **3D**, or a **custom**
  pack of your own. Noto's animated and 3D emojis come down a picture at a
  time, the first time each shows; the 2D picture shows until then. For 2D
  animated, pick the places (messages, the picker, and everywhere else) where
  they play.

- **A watch app's server** — start the app without a window (`-headless`) and
  it keeps the account connected and serves your chats over HTTP to a watch
  app on your phone's network. Link it with the phone's "Link with phone
  number instead" and the 8-character code this asks for (`-phone`), or with
  the QR code as usual.

- **Reactions with a sticker, always** — the reaction picker's Sticker tab no
  longer waits behind an extra feature; it's there whenever a message can take
  one.

- **Remembered photo quality** — the send view keeps the quality you picked
  last (Standard, HD or Raw) and offers it again for the next photos.

- **Roboto where Segoe UI isn't installed** — the text fallback on Linux and
  elsewhere is now the bundled Roboto, given Segoe UI's line height so stacked
  lines keep their sizes, instead of the Go fonts.

- **The WhatsApp Web layout** — the settings follow WhatsApp Web's pages:
  *Chats* holds Display (profile pictures, theme, default chat theme, emoji
  style) and Chat settings (media upload quality, auto-download, Enter is
  send), and *Appearance* holds the palette and the app theme color. The ⋮
  menus open their choices in submenus, a chat's info panel has WhatsApp Web's
  media page, and New list is the same flow as New chat.

- **Locked chats** — lock a chat from its menu and it leaves the chat list, its
  search, the Media panel and the text of notifications, and waits in Locked
  chats. That page opens with the secret code you set on your phone, and locks
  again when you leave it; when your phone hides its row, typing the code in the
  chat list's search opens it.

- **Quotes as other clients show them** — a reply's quote now shows the picture,
  sticker, voice note or document it holds, its sender and its time, and names
  the people its text mentions. A view once message is quoted as what it is,
  never as its text.

- **Missed messages and sync progress** — after being offline, a card over the
  chat list counts the messages that were missed as they come in; while a new
  link's older messages sync, a banner above the chat list follows their
  progress and opens a dialog, which says when the phone paused or stopped.

- **Reply to a whole album** - reply from any picture's menu, or double click
  the album, and the reply quotes all of it; "Reply to this photo" keeps it to
  one picture. Privacy mode now hides albums, runs of stickers, the pinned
  banner, scheduled messages and who is typing, and shows each under the
  pointer.

- **Who a mention notified** - clicking a group mention in a message opens a
  panel in the group's info that lists the people it told.

- **Group messages for new members** — when someone adds people to a group that
  shares its recent messages, those messages arrive here as the group's history.

- **Statuses with a song** — the song a status plays is named under its time in
  the viewer.

- **Location requests** — a request for your location shows as a message, and is
  marked cancelled when its sender takes it back.

- **Back through your replies** — the chevrons beside a quote go back through the
  replies you opened, oldest first, so you can retrace your way.

- **Video previews** — videos you send carry a picture of their first frame and
  their size, so phones that haven't downloaded one show it properly.

- **Mention yourself** — with Extended mentions on, the mention picker in a
  private chat offers you too, and in your own chat offers you alone.

- **Quizzes and polls that end** — a quiz takes one answer, keeps it final and
  shows the right one once you answer; a poll shows when it ends and how much
  time is left, and hides who voted when it's set to.

- **Every installed font** — characters none of the app's fonts has, like Thai,
  mathematical letters and many symbols, now come from whichever installed font
  covers them instead of showing a box.

- **Your own slash commands** - add commands from JavaScript files under
  Extra features > Your commands: a template of the text to send, or a script
  that sends messages of any kind, asks with buttons, shows notes and lists a
  group's members, with a Baileys-like `sock` for chats, groups and contacts.

- **Delete a group status** - your own status in a group can be deleted for
  everyone from the viewer.

- **"Read more" for long texts** — a group's description and a status's text
  or caption show their first lines and end with a "Read more" link; a status
  shown whole scrolls, and holds the update until you click or press Escape.

- **Announcement replies** — a pill on a community announcement counts its
  replies and opens them in a small chat over the conversation, where any
  member can write one.

- **Chat themes for everyone** — anyone in a chat can set its theme and
  wallpaper for everyone in it, from the Chat theme panel's "Set for
  everyone", or reset it again for the theme each person has. Each of them
  can still change it for themselves, and whichever came last shows; a photo
  a theme carries comes down on its own, and the change is noted in the chat.

## [v1.9.41] - 2026-11-29

### ✨ New

- **Animated stickers** — `/sticker` now turns a video, GIF or animated WebP
  into an animated sticker: its first 6 seconds, at the best frame rate and
  quality that fit in WhatsApp's 1 MB, when
  [ffmpeg](https://ffmpeg.org) is installed and on PATH.

- **Stickers with a sound** — `/sticker include-audio` keeps the video's
  sound. Such a sticker shows a speaker in its corner and plays, its animation
  starting over, when you click it; a badge marks them in the picker and on
  reactions. Stickers with a sound from your phone play here too, and recent
  and favourite ones keep theirs.

## [v1.9.40] - 2026-11-29

### ✨ New

- **Catch up in seconds after being offline** — missed messages are now asked
  for in batches of 200, as WhatsApp Web does, instead of trickling in at about
  20 a second. Ten thousand messages that took nine minutes now take seconds.

- **Group ticks that keep up** — grouped delivery and read receipts are stored
  together, so a big group's ticks move on quickly instead of holding up the
  messages that came with them.

## [v1.9.39] - 2026-11-29

### ✨ New

- **Scheduled messages, WhatsApp's own** — right-click or hold the send button
  (or press Ctrl+Shift+Enter) to send text or files later, from 10 minutes to
  14 days ahead, up to 30 per chat. WhatsApp sends them itself, so they arrive
  even with this app closed, and they wait in the chat where they can be sent
  now, edited or cancelled. Ones scheduled on your phone show there too.

- **Text as view once** — the send button's menu can send your text as view
  once, and view once text from others opens in a dialog, once.

- **`/schedule` retired** — the command is gone. The messages it queued go to
  WhatsApp once the app is online, or are sent from here when their time is
  too soon for WhatsApp.

## [v1.9.38] - 2026-11-28

### ✨ New

- **Your statuses, to the people you picked** — a status now goes to the
  audience chosen on your phone, close friends and your own lists included,
  instead of an older list WhatsApp kept on its servers.

- **"Mentioned privately"** — when someone mentions you or a group of yours
  in a status, the chat shows a "Status <name>" card with its picture; a
  click opens the status, and the viewer links back to the message.

- **A status viewer like the phone's** — the update fills a tall frame over
  its blurred picture, with back and close in the corners and a reply bar
  with quick reactions.

- **Likes on statuses** — the heart in the reply bar likes a status, and
  only its poster learns of it. Likes from your phone, and of your own
  statuses, show in "Viewed by".

## [v1.9.37] - 2026-11-28

### ✨ New

- **Deleted messages that stay, even yours** - with Keep deleted messages on,
  what you delete for everyone now stays too, marked "Deleted by you". A
  group admin's delete says who did it, and a delete that couldn't be sent
  takes its mark back.

- **Kept messages stay put** - a kept message leaves its album's grid or
  sticker run so its mark shows, and it can't be edited or deleted for
  everyone again.

## [v1.9.36] - 2026-11-28

### ✨ New

- **Every file on its way, in view** - a picture, video, document or voice
  message now shows how far its upload or download has got: a ring that fills
  up around an X, then the percentage and the time left. A click on the X
  cancels it, and an upload canceled before it goes takes its message with it.

- **Pictures that wait for you** - a picture that isn't here yet has a pill
  with its size in its corner: a click downloads it, and a click on its ring
  stops it. A stopped picture waits for you instead of starting over, and the
  video and status viewers show the same progress.

## [v1.9.35] - 2026-11-28

### ✨ New

- **Pinned messages that stay** - a chat now keeps up to four pins. The banner
  under the header shows the latest; a click jumps to it and moves on to the
  next, and pinning asks whether it lasts 24 hours, 7 days or 30 days.

- **Replies to announcements and albums** - any member can reply to a
  community announcement: a button under it opens the replies in a side
  panel, with a field to write one. A reply to a whole album shows the album
  and jumps to its grid.

- **Albums that keep their captions** - pictures sent together now stay in
  one grid even when one carries a caption, which shows under the grid
  instead of splitting the album.

- **One emoji, drawn big** - a message of a single emoji now shows it without
  a bubble, in a reply too; two or three stay in a bubble, bigger than text.
  In a group, the @ button counts the unread mentions and steps through them.

## [v1.9.34] - 2026-11-28

### ✨ New

- **Update checks that keep working** - when GitHub's API rate limit is used
  up, Settings > Help still finds the latest release, reading it from
  github.com itself instead of the API.

- **A scrollbar that stays put** - the open chat's bar now stands for the
  messages loaded so far: dragging it no longer runs away, no page loads
  while the thumb is held, and the thumb glides to its new place on release.

- **"Deleted by admin" in the chat list** - when a group admin deleted a
  message for everyone, the chat list now says who did it.

- **Snippets under Extra features** - saved messages and payloads moved
  from their own Settings row to Settings > Extra features > Snippets.

## [v1.9.33] - 2026-11-28

### ✨ New

- **Meta AI's answers, drawn as on WhatsApp** - a bot's rich reply now
  shows its headings, lists and checkboxes, quotes, code blocks with their
  language, colored code and a copy button, tables, links and formulas,
  instead of a plain text dump. Forwarded answers show the same way.

- **Formulas as pictures** - a formula downloads as a picture and is tinted
  to the text's color; until it arrives it shows as text. The older plain
  text form is the fallback.

## [v1.9.32] - 2026-11-28

### ✨ New

- **Up to 20 sticker reactions each** - a sticker reaction now adds to the
  ones you gave instead of replacing them: each person keeps their newest
  20, a 21st takes your oldest back, and the who-reacted list takes yours
  back one by one.

- **Stickers around the bubble** - past the row along the bubble's bottom
  edge, reactions go on around the bubble: up its side and back along its
  top, squeezed closer together, with the oldest hidden when they still
  don't fit. A new one fades in while the others glide to their places.

- **Keep the picker open for sticker reactions** - with Keep the picker
  open on, reacting with a sticker leaves the picker open for another.

## [v1.9.31] - 2026-11-17

### ✨ New

- **Rest while you're away** - after a minute without touching the
  keyboard or mouse, GIFs, video notes and animated stickers pause to a
  still picture until the next input, and the app sits quiet: less CPU
  and memory while you read or are away.

## [v1.9.30] - 2026-11-17

### ✨ New

- **Video notes** - the round voice-and-video messages now play in a
  circle in the chat, like a sticker: no bubble, muted, looping on its
  own once the file is here. A click plays it with sound, with a
  progress ring around it.

- **A video note stays one** - forwarding or quoting a video note sends
  it as a video note again, and its caption can't be edited.

## [v1.9.29] - 2026-11-17

### ✨ New

- **Lists in the composer** - start a line with `- `, `* ` or `1. ` and
  it shows as a bullet while you type. Shift+Enter starts the next
  item (numbered lists count up); on an empty one it ends the list.

- **Delete a word** - Ctrl+Backspace and Ctrl+Delete now delete a word
  at a time in the composer, like everywhere else.

## [v1.9.28] - 2026-11-17

### ✨ New

- **Viewed by** - one of your own status updates now shows an eye with
  its view count. Clicking it opens the people who saw it and when,
  with anyone's reply to it on top; a click opens their chat.

- **Status view counts** - the eye's count is live: whoever opens your
  status (with read receipts on) is counted at once, like on your
  phone, and the count goes when the status expires after 24 hours.

## [v1.9.27] - 2026-11-17

### ✨ New

- **Sticker reactions** - react to a message with a sticker from the
  reaction picker's new Sticker tab. Turn it on under *Settings > Extra
  features > Reactions > Sticker reactions*. The sticker reactions other
  people gave sit in a row along the bubble's bottom edge; click one to
  see who reacted, and take yours back there.

- **Preferences survive logout** - the theme, palette, font size and
  other app settings now stay when you log an account out or switch
  accounts, instead of going back to the defaults.

### 🚀 Improved

- **Lighter on memory** - cached pictures' pixels now live outside the
  Go heap, so long sessions collect far less garbage and use noticeably
  less memory.

## [v1.9.26] - 2026-11-17

### ✨ New

- **Color palettes** - swap WhatsApp's colors for Catppuccin, Tokyo Night,
  Gruvbox, Everforest, Solarized or Ayu under *Settings > Appearance >
  App theme > Palette*. Each has a flavor for the light and one for the
  dark theme, so Dark mode goes on working.

- **Palette accents** - the App theme page's Color grid offers the
  palette's own hues, and a chat theme under a palette takes that
  palette's hue for its bubbles and wallpaper, never WhatsApp's colors.

- **Theme panel** - a chat's Chat theme now opens as a panel beside the
  chat, like WhatsApp's, with a reset button; every chat's stays a
  dialog.

- **Search clear** - the chat list's search gains a clear button, and Esc
  closes the topmost panel first, then the search, then the open chat.

## [v1.9.25] - 2026-11-17

### ✨ New

- **Chat themes** - give every chat (or all chats at once) one of
  WhatsApp's color schemes - vibrant, tonal or minimal - under
  *Settings > Appearance > Chat theme*.

- **Wallpapers** - a chat's wallpaper is its theme's, a plain color, or
  one of your photos. A photo is cropped around a point you pick on its
  Photo position page, and only the part that shows is decoded.

- **App theme color** - pick an accent under *Settings > Appearance >
  App theme*; it colors buttons, chips, links and read ticks across the
  app.

### 🚀 Improved

- **Colors from WhatsApp Web** - the light and dark palettes use
  WhatsApp's own design tokens now, so the app matches your phone more
  closely.

## [v1.9.24] - 2026-11-13

### ✨ New

- **Extended mentions** - one switch under *Settings > Extra features* turns
  on `@admin`, custom mentions and mentions in private chats. Type `@` to
  mention people by name instead of their number.

- **Custom mentions** - name a set of people in a group (`@Tim frontend`,
  from the group's ⋮ menu or its info) and mention them all at once. Each
  group keeps its own.

- **Names look like WhatsApp's** - a chat gives its members their own
  colors, and placeholders take the color WhatsApp uses, so people look
  the same as on your phone.

### 🚀 Improved

- **Members and quotes by name** - members you haven't saved show the name
  they gave themselves (with their number beside it) in the member list,
  Message info and the group's header, the superadmin is labeled as such,
  and a reply or forward of a group mention writes its name in the text.

## [v1.9.23] - 2026-11-13

### ✨ New

- **Sticker packs** - open a sticker pack someone shares in a chat (or a
  `wa.me/stickerpack/...` link) with its "View sticker pack" button: browse
  its stickers, send them to the open chat, and add the pack to your
  sticker picker, where it gets a tab of its own.
- **Your stickers** - the sticker picker's last tab lists the packs you
  added: remove one with its trash button, or drag one by its handle to
  change the order of the picker's tabs. Sticker settings live under
  Settings > Performance > Advanced > Stickers.
- **Every favourite sticker shows** - all of your favourite stickers are
  listed now, not only the newest few, and a sticker whose link expired on
  WhatsApp's servers is fetched again from your phone.

### 🔧 Improved

- **Sticker picker** - it remembers the tab you opened last, animated
  stickers can play in the picker (on hover, or all at once), and it can
  stay open after you send a sticker so you can send another. The frame
  rate of WhatsApp's own animated stickers is a setting too.

## [v1.9.22] - 2026-11-13

### ✨ New

- **Lottie stickers play** - WhatsApp's newer animated stickers (the
  `.was` kind, which used to show as a grey square) now play in the chat,
  drawn from their own vector animation: shapes, gradients, masks,
  strokes and the rest. They stay crisp at any size.
- **Premium stickers show their effect** - a premium sticker's effect
  (the sparkle animation around it) plays once when you first see the
  sticker, and again whenever you click it.
- **Click an animated sticker to replay it** - clicking any animated
  sticker starts it over, even when other stickers are already playing:
  it stops the others until it has enough memory, then they resume when
  they leave the screen.

## [v1.9.21] - 2026-11-13

### ✨ New

- **Channels work** - the Channels page now talks to WhatsApp: follow a
  suggested channel from its preview or its link, react to its updates
  (with the live reaction counts everyone sees), mute it, and unfollow
  it. Channel notifications follow the follow.
- **Older updates load as you scroll up** - opening a channel fetches
  its newest posts from the server, and the ones before it load in pages
  while you scroll, going back about a month.
- **Create and run your own channel** - the ⊕ menu's Create channel
  makes one: post updates (text, photos, videos, documents, polls),
  edit and delete them, and see its description, follower count,
  creation date and link in its info panel.
- **Files a channel sends go up as they are** - and a forward between a
  channel and a chat uploads the file again, the way its new chat
  stores it.

## [v1.9.20] - 2026-11-12

### 🐛 Fixes

- **Status updates arrive again** — since early November WhatsApp delivers
  status updates in a new form that the app received but silently dropped,
  so statuses showed up from only a few contacts, or from nobody. They're
  received and shown again. Statuses missed in the meantime can't be
  fetched again; new ones arrive as usual.
- **The app reconnects as soon as your computer wakes from sleep** — after
  sleep the dead connection took up to three minutes to be noticed, so
  messages sent to you sat unseen meanwhile. It now reconnects at once,
  and the wait between reconnection tries no longer grows beyond ten
  seconds.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.19...v1.9.20

## [v1.9.19] - 2026-11-12

### 🐛 Fixes

- **Messages no longer get stuck on networks that slow down port 443** —
  WhatsApp Web opens two connection endpoints at once on every connect and
  keeps whichever answers first, because some networks throttle or block
  long-lived connections on 443. The app now does the same, so delivery
  keeps working where it used to stall until a manual reconnect.

### 🔍 Diagnostics

- **Every settings sync names the version it starts from** — a change that
  silently fails to reach your phone used to look like one that succeeded
  in the log; now each send records where it started and where it ended,
  without needing debug mode.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.18...v1.9.19

## [v1.9.18] - 2026-11-06

### 🐛 Fixes

- **A collection that can't sync no longer grows without bound** — a
  collection whose snapshot never verifies can never accept a patch, so every
  delete and edit piled up for as long as the app ran and the queue was
  rewritten in full each time. Each collection now keeps at most 200 changes,
  dropping the oldest, and once it is full the app stops retrying it instead
  of repeating the same warning. Other collections are untouched.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.17...v1.9.18

## [v1.9.17] - 2026-11-06

### 🔍 Diagnostics

- **The snapshot blob is fetched once and analysed offline** — fetching it
  needs the media connection, which refreshes slowly and drops with the
  socket, so the diagnostic kept failing before it could report anything.
  The blob is now kept in the data directory and read from there on later
  attempts, so the analysis runs even when the media server can't be reached.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.16...v1.9.17

## [v1.9.16] - 2026-11-06

### 🔍 Diagnostics

- **The snapshot diagnostic now rules out the key and the version** — v1.9.15
  showed the blob is complete (495277 bytes, 2260 records, no short values)
  yet its MAC still doesn't reproduce. The log now tries the MAC against each
  of the key's five subkeys and against the versions either side of the one
  the snapshot claims, and says which one matches if any does. No match means
  the records and the MAC themselves disagree, which no local key change fixes.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.15...v1.9.16

## [v1.9.15] - 2026-11-06

### 🔍 Diagnostics

- **A refused snapshot now reports whether its MAC can be reproduced** — the
  log lines from v1.9.14 showed the snapshot is a 495 KB blob with 26 patches,
  so it isn't missing or truncated. The diagnostic now downloads that blob,
  counts its records, recomputes the state hash over exactly those records,
  and prints the MAC it derives next to the one the snapshot carries. A
  `match=true` means the hash was rebuilt correctly and the key differs; a
  `match=false` points at the records themselves.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.14...v1.9.15

## [v1.9.14] - 2026-11-06

### 🔍 Diagnostics

- **The snapshot diagnostic reads the blob reference** — v1.9.13 tried to
  parse the snapshot itself and failed on every answer, because a snapshot
  arrives as a reference to a blob fetched separately. The log now records
  that reference (handle, file size, hash) and the patches that follow it,
  and says plainly when an answer carries no snapshot at all.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.13...v1.9.14

## [v1.9.13] - 2026-11-06

### 🔍 Diagnostics

- **A refused app state snapshot now says what it held** — when WhatsApp
  answers a snapshot request, the log records the version it claims, the key
  it was sealed with, how many records it carries, and whether it came with
  patches after it. A refused snapshot used to leave only "mismatching
  LTHash", which can't tell a wrong key from an incomplete snapshot. Nothing
  changes when `-debug` isn't on.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.12...v1.9.13

## [v1.9.12] - 2026-11-06

### 🐛 Fixes

- **A settings channel that never synced is fetched again on connect** — a
  channel with no local state was skipped when the reconnect ran, because
  the pass only looked at channels it had marked done. WhatsApp can't apply
  changes to a channel the computer holds no state for, so those changes
  (a message deleted for me, a cleared chat) stayed queued and never
  arrived. It's fetched again now, and the queued changes go out once it
  has a state.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.11...v1.9.12

## [v1.9.11] - 2026-11-06

### 🐛 Fixes

- **One broken settings channel no longer blocks the others** — when a
  channel failed to sync, the reconnect gave up and skipped every channel
  after it, so their changes (a message deleted for me, a cleared chat) never
  arrived either. Each one is tried on its own now.
- **A change is no longer sent into a channel with no local state** — a
  channel this computer holds no state for can't take a change: WhatsApp
  answers every send 409 and can't apply its conflicting patches either, so
  the change was lost and the send never had a chance. It's kept and sent
  once the channel has a state again, instead of being pushed into that.
- **Statuses age by the app's own clock** — the sweep that expires an update
  24 hours after it was posted read the system clock directly, not the one
  the rest of the app uses.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.10...v1.9.11

## [v1.9.10] - 2026-11-06

### 🔍 Diagnostics

- **App state sync diagnostics under `-debug`** — a settings channel whose
  hash stops verifying makes WhatsApp answer "your phone is repairing sync"
  and refuse changes, so this device and the phone drift apart. The log now
  records the version and hash before and after every send, every failed
  verify, and what a repair request will meet, so the next occurrence shows
  what breaks the hash instead of only that it broke. Nothing changes when
  `-debug` isn't on.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.9...v1.9.10

## [v1.9.9] - 2026-11-06

### 🐛 Fixes

- **A delete that couldn't reach your phone is no longer lost** — deleting
  messages here changed this device at once, then told the phone. When that
  message was refused — WhatsApp says "your phone is repairing sync" while
  one of its settings channels is being repaired — the change was dropped:
  the messages stayed deleted on this computer and stayed on the phone, and
  nothing ever told the phone again. Both sides drifted apart, and the same
  happened in reverse for deletes made on the phone. A change that can't go
  out yet is now kept, and sent as soon as the connection or the channel is
  back, so the two agree again.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.8...v1.9.9

## [v1.9.8] - 2026-10-30

### 🐛 Fixes

- **A bot no longer shows up as two chats** — a business bot sometimes opens
  its message under an ID this device was never told of, while the message
  itself says which number sent it. The same message was then filed under
  both, so the same bot appeared twice in the list — one entry with its name
  and one as "Someone" — and every message notified twice. Such a message
  now goes to the chat its number already had.
- **Chats already split this way are joined back** — the app folds them into
  the right chat once on first start, keeping each message a single time. On
  a real store this reunited 15 messages that had been duplicated.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.7...v1.9.8

## [v1.9.7] - 2026-10-30

### 🐛 Fixes

- **AI agent replies really show up now** — v1.9.6 read only one of the two
  shapes a bot's reply comes in, and newer bots send the other one: no
  submessages at all, one JSON document holding the text instead. Those
  replies still read "This message couldn't load". Both shapes are read now.
- **Bot replies that arrived before this are recovered** — they were stored
  as unreadable, but the message itself was kept, so the app reads them back
  once on first start and shows their text. Nothing else is touched.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.6...v1.9.7

## [v1.9.6] - 2026-10-30

### 🐛 Fixes

- **An AI agent's reply shows up** — messages from a bot or an AI agent
  arrived reading "This message couldn't load. Open the message on your
  phone to view it." They were received and decrypted all along; the app had
  no way to read the shape they come in, and so showed them as unreadable.
  Their text now appears like any other message.
- **A deleted message no longer keeps its chat on top** — deleting the newest
  message of a chat left that chat at the top of the list, as though the
  message were still there. The list follows the messages the chat still
  holds, the way WhatsApp's own apps do, so a chat whose last message was
  deleted today sinks back to the one sent yesterday.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.5...v1.9.6

## [v1.9.5] - 2026-10-29

### 🐛 Fixes

- **An HD photo no longer shows twice** — WhatsApp sends a photo picked as HD
  as two messages: the picture and a second copy of it. Only one is shown in
  WhatsApp's own apps; this app kept both, so the same photo appeared twice
  in the chat. It shows once now.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.4...v1.9.5

## [v1.9.4] - 2026-10-29

### 🐛 Fixes

- **Deleting a message on your phone reaches this app again** — deletes,
  clears and other chat changes travel in one of WhatsApp's own settings
  channels, and that channel had stopped syncing: it held no data here, yet
  the app had recorded it as done, so it never tried again. Everything that
  channel carries was silently lost, deletions included. The app now checks
  that a channel really stored something before recording it as done, and
  reopens one that did not.
- **No more request storms while a channel is broken** — a sync failure
  asked for another sync, twice a second, until WhatsApp started refusing
  them outright (rate limit). Retries now wait 30 seconds, and when the
  server's copy is unusable the app asks your phone for a fresh one, as
  WhatsApp's own linked devices do.
- **A deletion finds a chat stored under either of its IDs** — a chat can
  be stored under its phone number or its newer WhatsApp ID; a deletion
  naming one now reaches messages stored under the other.
- **Messages that were deleted could be reported as "not here"** — the
  count that decides that came from the wrong table, so a message with no
  reactions looked untouched even though it had been removed.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.3...v1.9.4

## [v1.9.3] - 2026-10-29

### 🔊 Notification sounds

- **Pick your notification sound** — Settings > Notifications lists Default
  (the Windows one) and three sounds of the app's own; picking one plays it,
  so you hear it before you keep it.
- **Sounds play again** — the sound setting asked the system for a tone in a
  place Windows ignores, so notifications arrived silently whatever the
  setting said. They now play.

### 🐛 Fixes

- **No browser while building** — running the tests clicked every part of the
  window, Donate included, which opened the donation page in a browser twice
  on every run. Tests no longer open links at all.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.2...v1.9.3

## [v1.9.2] - 2026-10-28

### 🐛 Fixes

- **Esc in the chat list's search** — pressing Esc used to leave whatever you
  typed in the search box, so the list stayed filtered and you had to clear it
  by hand. Esc now brings the whole list back (or closes the open chat first,
  if there is one).
- **Esc in New chat** — the first press clears the search, as WhatsApp Web
  does, and the next one closes the panel.
- **Group join and leave notices** — someone WhatsApp only shows a masked
  number for ("+62………52 left") no longer reads as a raw internal ID when no
  name is known. A masked number still shows, since it tells people apart.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.1...v1.9.2

## [v1.9.1] - 2026-10-28

### 🐛 Fixes

- **Delete for me now reaches this device** — a message you delete for
  yourself on your phone (Delete > Delete for me) used to stay in the desktop
  app. The two can be stored under a person's LID or their phone number until
  they're merged, so a deletion that came in under one of them missed the
  other. It now clears the message under either, and the same fix covers
  Clear chat and Delete chat.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.9.0...v1.9.1

## [v1.9.0] - 2026-10-28

### 🔒 Status

- **Who sees your status** — a Status privacy panel (the Status page's ⋮ menu)
  picks the audience for your updates: My contacts, My contacts except…, Only
  share with…, Close friends, or an audience of your own. The setting is synced
  with your phone, so both change together.
- **Your own audiences** — make a list with a name and an emoji ("Gym 💪") and
  pick who is in it; the people in it see your name and emoji on your updates.
- **Close friends and audience badge** — a status shared with close friends or
  an audience of yours shows a chip with its emoji and name on the picture.
- **Hide a contact's statuses** — Hide or Unhide from a contact's row; hidden
  ones move under a collapsible Hidden section, ready to unhide.
- **Only the chosen audience** — a status that would reach someone outside the
  audience you picked is refused with a notice instead of posted.

### 🎙️ Voice messages

- **Record a voice message** — the composer's mic records with a live waveform,
  a pulsing dot and a timer; pause and resume, play the take back, then send it
  (as a reply too). Encoded to OGG Opus with ffmpeg; you're told when a mic or
  ffmpeg is missing.

### 🧩 New message types and tools

- **Camera** — Attach > Camera opens your system's camera app (Windows Camera,
  macOS Photo Booth, GNOME Cheese/Kamoso) and brings the photo or video back
  into the send view.
- **Events** — Attach > Event creates an event (name, description, start and
  end, place, "allow guests") and sends it as an event message.
- **Member labels** — a group member's label shows beside their name in a
  colored pill and stays current as they change it.
- **Select chats, by range** — shift-click picks a whole run of chats in the
  chat list, next to Archive, Mute, Pin, Mark read/unread and Delete.

### ⚙️ Settings

- **Auto-lock on idle** — the app lock can lock itself after a chosen time
  without use, measured from real system idle time.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.8.1...v1.9.0

## [v1.8.1] - 2026-10-19

- **WhatsApp links open here** — `wa.me`, `api.whatsapp.com/send` and
  `whatsapp://send` links open the number's chat with the link's text in
  the composer, from a browser or another app. Group invites
  (`chat.whatsapp.com`), channel links, business message links
  (`wa.me/message`) and contact QR links (`wa.me/qr`) open their chat,
  group or channel, or show the channel to follow first; a link that names
  no chat asks which one to send it to. On Windows the app registers
  itself as the handler of `whatsapp:` links and offers a bar above the
  chat list (and a row in Settings > General) until you pick it in
  Settings > Default apps.
- **Link previews load with a spinner** — a link's preview now shows a
  loading card while it's fetched, with a ✕ to cancel, instead of
  appearing a moment later.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.8.0...v1.8.1

## [v1.8.0] - 2026-10-17

### 🚀 Updates

- **Smaller downloads** — updating from one of the last five releases
  now downloads only what changed: a patch of a few percent of the exe,
  verified with checksums and its signature, then rebuilt from your
  running exe. Anything unexpected falls back to the full download.
- **Automatic updates** — with the toggle in Settings > Help on, the
  app checks a minute after it starts, then every few hours. A new
  version downloads and installs itself in the background, and the app
  restarts when no window is open (tray only); with a window open it
  offers to restart now, once. The toggle is on by default, so updates
  just happen; turn it off in Settings > Help.
- **Restart to update** — an automatic update doesn't interrupt: the
  installed version runs the next time the app starts, and the Help
  page's row restarts into it whenever you want.

### 🔧 Under the hood

- Update downloads are patch-aware end to end: patches are made from
  the last five releases' executables at release time, signed together
  with the checksums, and applied with a bspatch of the app's own. A
  release without a usable patch still updates through the full exe.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.7.0...v1.8.0

## [v1.7.0] - 2026-10-16

### 💬 Chats

- **React and Forward buttons** — hovering a message shows round buttons
  beside it: React opens the reaction bar, Forward forwards media,
  links, documents and stickers.
- **"Forwarded many times"** — messages forwarded around a lot say so,
  with a double arrow.
- **Waiting for this message** — a message that couldn't decrypt yet
  shows as that, and swaps in when it arrives. Its menu can Edit, React,
  Download and Report.
- **Select chats** — tick chats in the list to archive, mute, pin, mark
  read or unread, or delete them at once.
- **Report** — the message menu's Report asks first, and offers to block
  the sender.

### ⚙️ Settings

- **App lock** — lock the app behind a password: it asks when the app
  starts and after a chosen time without use. "Lock now" locks it at
  once; the password is kept only as a salted hash.
- **Search settings** — the Settings home is like WhatsApp's, with your
  profile on top and a search that finds the setting you name and jumps
  to it.
- **Video & voice** — pick the camera, microphone and speakers calls
  would use.
- **Storage** — choose which media downloads by itself. Photos can wait
  for the viewer, showing their thumbnail with a download button.
- **Profile pictures** — download every picture the window shows (as
  before), or only the open chat's and its members'.

### ✨ Emoji & links

- **Skin tones** — the emoji panel has a tone button, and a right click
  on an emoji offers it in every tone.
- **Chat links** — `whatsup://` links open the number's chat directly,
  and a `wa.me` link pasted into New chat opens it with its text filled
  in, without saving the contact.
- **Big emojis** — a message of one to three emojis shows them big,
  without a bubble.
- **Hover labels** — the icon-only buttons show what they do on a short
  hover.

### 🔧 Under the hood

- Contacts' abouts (with when they were set) show in the forward picker
  and contact info; Advanced chat privacy says whether it's on and stops
  Export chat; groups you left can only be deleted; the forward picker
  lists contacts under their own heading; the libra protocol was
  updated.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.6.0...v1.7.0

## [v1.6.0] - 2026-10-13

### 🔗 Chat links

- **Open chats from links** — `whatsup://` links open the number's
  chat directly, even when the app is already running. The scheme
  registers itself per user, no admin rights needed.
- **Paste wa.me links** — paste a `wa.me` or `api.whatsapp.com` link
  into New chat and hit Enter: the chat opens with its text filled in.
- **Nothing saved** — chatting from a link never adds the number to
  your contacts.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.5.0...v1.6.0

## [v1.5.0] - 2026-10-12

### ✅ Message info & groups

- **Group receipts, complete** — Message info in groups now shows every
  member's delivery and read, not just the few that arrived one by one.
- **Left groups stay honest** — a group you left or were removed from
  can't be sent to anymore: the composer says so, and its menu offers
  Delete group instead of Exit group.

### ✨ Sending

- **Big emojis** — a message of one to three emojis shows them big,
  without a bubble, like WhatsApp.
- **Captions keep your text** — attaching files turns the composer's
  text into the first caption, and closing the send view unsent keeps
  the shown caption. Slash commands run from captions too.
- **Bot list buttons** — a bot's list opens its sections and rows, and
  answering carries the row's ID, so bots in groups see it.

### 🔧 Under the hood

- Protocol library updated (socket, QR and receipt fixes); the README
  screenshots now render from the demo data with one command.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.4.1...v1.5.0

## [v1.4.1] - 2026-10-12

### 📚 Demo and docs

- **Fresh demo names** — the demo chats (`-demo`) use a new set of
  people, names and pictures, end to end: chats, senders, contacts,
  votes, mentions and the screenshot tool.
- **New tour screenshots** — the README tour and the landing page show
  the current UI, including the AFK list and Snippets pages.
- **No app changes** — chats, messages and settings work exactly as in
  v1.4.0; update only if you want the new demo and docs.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.4.0...v1.4.1

## [v1.4.0] - 2026-10-10

### 💤 AFK list

- **Settings > AFK list** — its own page, next to Snippets: the away
  message (start AFK or update it without restarting the clock), who
  the reply goes to, and when it goes.
- **Who gets the reply** — add contacts by @mention, name or number,
  with suggestions as you type. Confine replies to them with the
  switch, or leave them for everyone; each sender still gets it once,
  marked ✓ on who did.
- **Reply hours** — replies go e.g. 21:00–07:00 (overnight works), or
  all day when the hours are empty.
- **Shorter reply** — the AFK reply is now just "💤 AFK: reason".

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.3.0...v1.4.0

## [v1.3.0] - 2026-10-09

### 😀 Reactions

- **Reaction summaries** — the pill under a message shows up to three
  emojis, the most given first, plus their counts. Click it to see who
  reacted, with a tab per emoji; click your own row to take your
  reaction back.

### 💬 Chats

- **System messages in chats** — members joining or leaving, name, icon
  and description changes, disappearing timers, pins, invite links,
  security code changes and missed calls show as grey chips down the
  middle, and as the chat list's last message.
- **Scroll-to-bottom button** — a ⌄ button at the bottom right while
  you're scrolled up, with the unread count below it; the day stays
  pinned at the top while you scroll.
- **"Deleted by admin *Name*"** — a message a group admin deleted now
  says who did it.

### 📋 Chat list

- **Filter chips** — custom lists show as chips (Favourites, Groups and
  yours) with a **+** for a new one.
- **Wider search** — finds archived chats, contacts you have no chat
  with yet, and messages in every chat; only the newest matches show.
- **Timer badge** — chats with disappearing messages get a clock badge
  on their picture, and row indicators are ordered like WhatsApp.

### 🎙️ Media

- **Voice message speed 1×/1.5×/2×** — the speed you pick is kept for
  the next ones.
- **Volume slider** — videos, statuses and voice messages share one
  volume, remembered after a restart.
- **GIF autoplay** — GIFs play while they're on screen, muted and
  looping, at most 3 at once, like stickers.
- **Sticker button** — after you use the sticker tab, the composer's
  emoji button becomes the sticker button and opens there again.

### ⚙️ Settings & sync

- **Settings > Performance** — switch off animations and smooth wheel
  scrolling, choose when GIFs and animated stickers play, plus an
  Advanced page with live memory numbers, a Free memory button, and
  cache, GC and CPU knobs.
- **System default theme** — follows your system's light or dark mode,
  now the default.
- **Synced from your phone** — pins, mutes, archives and reads made on
  the phone now apply here, and old history no longer undoes them.
- Big groups open without freezing (their media is counted in the
  background), logging out asks first, `//kick` sends `/kick` as text,
  buttons redraw without waiting for the mouse to move, and the doubled
  Cancel button is gone.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.2.3...v1.3.0

## [v1.2.3] - 2026-10-07

### 🌐 Landing page

- **Project website added** — a landing page in `site/` presents the app with
  a feature tour, screenshots, dark and light themes, and download buttons for
  Windows (installer and portable) and Linux that always serve the newest
  release. Its *Rilis* section shows the notes of the latest version, and a
  button scrolls straight to the downloads.
- **README brought up to date** — the 70%–200% font size, the automatic
  update offer (*Update now* or *Later*, checked every 12 hours), and the
  Donate button are now listed, and the download section describes how
  updates arrive.

The app itself is unchanged; its files are identical to v1.2.2.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.2.2...v1.2.3

## [v1.2.2] - 2026-10-07

### 🔄 Updates

- **Faster update discovery** — the silent background check now runs every 12
  hours (was 24), so a new release is offered the same day even when the app
  stays running. The offer itself is unchanged: once per version, Update now
  or Later, your choice.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.2.1...v1.2.2

## [v1.2.1] - 2026-10-07

### 🔄 Updates

- **Fixed automatic updates** — v1.1.0 and v1.2.0 could not update themselves
  because the releases were signed with a key the app does not trust. This
  release is signed correctly, so Check for updates (and the automatic offer)
  work again. No app changes besides the fix; CI now refuses to sign with a
  mismatched key.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.2.0...v1.2.1

## [v1.2.0] - 2026-10-07

### ❤️ Donate

- **Donate button in the title bar** — a heart with "Donate" next to the
  window buttons opens the donation page in your browser.

### 📝 Snippets

- **`/snippet save` without a reply** — typing `/snippet save some text`
  keeps the text itself as a new snippet (before, saving required replying
  to a message). With a reply it still saves that message under the given
  name, as before.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.1.0...v1.2.0

## [v1.1.0] - 2026-10-07

### 🔄 Update offer

- **No need to open Settings first** — the app now checks for a newer release
  shortly after start and then daily, and offers it once per version.
- **Update now** downloads the release, verifies its signature, swaps it in
  place and restarts. **Later** skips that version until you check by hand
  from Settings > Help.

### 🔍 Zoom

- **70% zoom level** — the smallest font size step is now 70% (was 80%),
  available from Ctrl+- , the zoom bubble and Settings > General > Font size.

### 📝 Releases

- **Changelog-driven release notes** — every release now ships the matching
  `CHANGELOG.md` section as its notes, so this page always tells you what is
  new. A release without a changelog entry fails instead of shipping empty.

**Full Changelog**: https://github.com/latiefahmad/whatsupclients/compare/v1.0.0...v1.1.0

## [v1.0.0] - 2026-10-07

First release published from this repository.

### ✨ Highlights

- **New name and home** — WazzapClients is now **WhatsUp Clients**, published
  from `github.com/latiefahmad/whatsupclients`. Upgrades keep everything:
  the old data directory, database and login are moved to the new names
  automatically on first start.
- **Automatic releases** — pushing a `v*` tag builds, signs and publishes the
  release at once, so Check for updates offers it without a manual step.
- **Update offer** — the app checks for a newer release shortly after start
  and then daily, and offers it once per version: **Update now** downloads
  and restarts, **Later** skips that version until you check by hand from
  Settings > Help.
- **70% zoom level** — the smallest font size step is now 70% (was 80%),
  available from Ctrl+- , the zoom bubble and Settings > General > Font size.

### 📦 Downloads

| Platform | File |
| --- | --- |
| Windows 10/11 (x64) | `WhatsUpClients-Setup.exe` (installer) or `WhatsUpClients-windows-amd64.exe` (portable) |
| Linux (x64) | `WhatsUpClients-linux-amd64` |

### 🔄 Updating

Install this release once from the files above. Later releases arrive through
Settings > Help > Check for updates (or the automatic offer): the app
downloads the executable for your system, checks it against the signed
`SHA256SUMS`, swaps it in place and restarts itself.
