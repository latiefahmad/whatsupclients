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

## Ditunda (slice berikutnya, kerjakan satu per satu)

- v0.62 row reuse (`rowcache.go`, cache glyph/shape `images.go`, FPS
  counter): bergantung pada `patches/gio.patch` upstream (~1.800 baris,
  `AddRaster`/`SetUncapped` di Gio). Risiko render/window tersendiri —
  review dan port patch-nya dulu sebelum rowcache disentuh.
- v0.62 sticker healing (`bc1738a`, `1e73ba0`, `6a02a59`) + account-gate
  saat logout/wipe: `git apply --check` gagal di tree lokal; perlu port
  manual. Jalur ini mepet media-retry receipt dan unduhan — paling sensitif
  terhadap sinkron realtime, kerjakan terakhir dengan test race upstream
  (`stalesticker_test.go`, `keptsticker_test.go`, `reactholds_test.go`).
- Fitur KeepInChat upstream: belum ada di fork (model/backend/icon/store).

## Aturan keamanan sinkron realtime (dijaga di setiap slice)

Tidak diubah: loop penarikan offline-batch, grouped receipts
(64/transaksi via `goWork`), serialisasi app-state
(`appStateMu`/patchqueue), aturan transaksi `wz_*`, dan jalur bersama
`parse`/`putMessage` (hanya aditif). Setiap slice = satu commit yang bisa
di-revert sendiri, diverifikasi lokal dengan gofmt + vet + build + test
paket terkait (CI tidak tersedia saat ini).

## Status verifikasi terakhir

`go build ./...`, `go vet ./...`, `go test ./internal/ui/ ./internal/wa/`
hijau setelah slice calls (`ce918a2`). Smoke test realtime manual
(kirim/terima teks-media-reaksi, catch-up offline, switch akun) belum
dijalankan di sesi ini — wajib sebelum branch ini digabung ke `main`.
