# Last update — adopsi upstream (lokal, branch `adopt/upstream-v062-v059`)

Terakhir diperbarui: 2026-12-21. Semua pekerjaan masih lokal (kuota GitHub
Actions habis, mode development build). Basis: `main` @ `3780068` (v1.9.44).
History lokal unrelated dengan upstream (`Chomosuke9/WazzapClients`,
v0.58–v0.64), jadi adopsi dilakukan port manual per-fitur, bukan merge.

## Sudah teradopsi

- `b0ab092` — Checkpoint WIP yang sudah berjalan (member tags, premium
  stickers, restricted chat/waiting, share mode, group reactions).
  Terverifikasi sebelum adopsi: `go build ./...`, `go vet ./...`,
  `go test ./internal/model/ ./internal/wa/ ./internal/ui/` hijau, gofmt bersih.
- `4889739` — v0.62 wheel glide (`internal/ui/scroll.go`): kurva ease-in-out
  ala Chromium menggantikan spring. Baris `u.scrollInput` untuk rowcache
  dibuang (lihat "Ditunda").
- `3b53750` — v0.59 album-as-one + reply ke pesan terhapus yang disimpan:
  menu/React/Pin album menarget albumMessage, Forward/Star/Download/Delete
  mengambil semua gambar, `SaveMedia` variadic. Adaptasi: fork ini belum
  punya fitur KeepInChat (`Kept`/`Disappears`/`KeepInChat`), jadi item menu
  album "Keep in chat" ditiadakan.
- `ce918a2` — v0.59 call cards: kartu panggilan suara/video di chat
  (missed/silenced/answered/durasi dari call log HP). Perubahan backend
  murni aditif: case event `Call*` baru, app-state call log, record history
  sync, flag `quiet` (panggilan terjawab/sinkron tidak unread/tidak notif).
- `42de72c` — v0.66 scrollbar settle setelah jump (`d66feed`): halaman
  hanya membuang pesan yang tidak akan dimuat lagi ujung lainnya
  (`spare()`), scrollbar tidak lagi bergerak sendiri setelah jump.
  Paging fork ini sinkron (upstream async), jadi `spare` membaca
  `loadAhead` langsung; test diadaptasi ke paging sinkron + id demo lokal.
- `e7b2aa1` — v0.69 Time format (jam 12/24): Settings > Chats > Time
  format (12-hour, 24-hour, atau sistem). Paket baru `internal/daytime`
  dan `desktop.TwelveHour` dari upstream; semua waktu tampil UI lewat
  `daytime.Format`, input editor dan teks yang di-parse (`/schedule`,
  waktu event) tetap 24 jam. Dipilih lewat halaman radio settings
  seperti theme (fork ini tidak punya dialog choice/`datefmt.go`).
- `b698ca6` — Gio patch upstream (v0.68, `patches/gio.patch`, 5.620
  baris) dibangun ke `third_party/gio` oleh `apply.sh` dan di-replace di
  `go.mod`. Inti yang diadopsi: cache layout/outline Gio dibatasi byte
  (fix memori teks panjang; test membuktikan 93 MB → <30 MB), plus
  `MemProfileRate=0` tanpa `-pprof`. Patch yang sama membawa fondasi
  rowcache (`AddRaster`/`SetUncapped`/retain) — belum dipakai kode
  aplikasi. Satu test font `gioui.org/widget` sudah gagal juga di Gio
  stock (pre-existing, bukan patch).
- `7c08971` — v0.70 chat ribuan unread tanpa freeze (`5d82e7c`): pesan
  unread pertama ditemukan dalam satu query backend
  (`FirstUnread`/`UnreadMentions`, `model.Unread` bersama UI/wa/mock),
  divider mendarat tanpa membekukan window. Fork ini sinkron
  (`PagesAsync=false`), jadi load berjalan inline; hunk remote-client
  upstream dilewati (tidak ada remote client di fork).
- `928e7ac` — v0.70 ukuran window diingat (`096e559`): pref `window`
  (app pref) dibaca saat start, ditulis saat lose-focus/close/quit,
  `desktop.Minimized` membedakan window minimized. Media panel: tab
  menumpuk di window sempit, grid tetap lima kolom sampai tile 120dp.
  Hunk `gio.patch` (Wayland) ikut ter-apply ke patch lokal.

## Ditunda (slice berikutnya, kerjakan satu per satu)

- v0.62 row reuse (`rowcache.go`, cache glyph/shape `images.go`, FPS
  counter): `patches/gio.patch` sekarang sudah ada di fork (lihat
  `b698ca6`), jadi halangannya tinggal port `rowcache.go` + integrasi
  `app.go`/`conversation.go`/`sidebar.go` + toggle `prefReuseRows`.
- v0.62 sticker healing (`bc1738a`, `1e73ba0`, `6a02a59`) + account-gate
  saat logout/wipe: `git apply --check` gagal di tree lokal; perlu port
  manual. Jalur ini mepet media-retry receipt dan unduhan — paling sensitif
  terhadap sinkron realtime, kerjakan terakhir dengan test race upstream
  (`stalesticker_test.go`, `keptsticker_test.go`, `reactholds_test.go`).
- Fitur KeepInChat upstream: belum ada di fork (model/backend/icon/store).
- v0.65 switch akun tanpa freeze (`9243706`, PR #46): hanya `lists.go` dan
  `transfer.go` yang apply bersih; `host.go`/`accounts.go`/`background.go`/
  `app.go` konflik struktural (event loop dan lifecycle akun lokal berbeda).
  Refactor threading lifecycle akun — kerjakan sebagai slice khusus dengan
  test upstream (`accounts_test.go`, `background_test.go`) diadaptasi,
  jangan setengah jalan.
- v0.66 carousel display (`50d38aa`, `6bb7254`): belum dinilai overlap-nya;
  relevan hanya bila sering menerima pesan carousel/offer dari bot/bisnis.
- v0.66 Interactive message builder: fitur niche pengirim bisnis/bot,
  `hypermeow.patch` +496 baris — ditunda.

## Aturan keamanan sinkron realtime (dijaga di setiap slice)

Tidak diubah: loop penarikan offline-batch, grouped receipts
(64/transaksi via `goWork`), serialisasi app-state
(`appStateMu`/patchqueue), aturan transaksi `wz_*`, dan jalur bersama
`parse`/`putMessage` (hanya aditif). Setiap slice = satu commit yang bisa
di-revert sendiri, diverifikasi lokal dengan gofmt + vet + build + test
paket terkait (CI tidak tersedia saat ini).

## Status verifikasi terakhir

`go build ./...`, `go vet ./...`, `go test ./internal/ui/ ./internal/wa/
./internal/model/ ./internal/daytime/ ./internal/desktop/` hijau setelah
slice window size (`928e7ac`). Smoke test realtime manual
(kirim/terima teks-media-reaksi, catch-up offline, switch akun) belum
dijalankan di sesi ini — wajib sebelum branch ini digabung ke `main`.
