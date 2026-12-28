// Command whatsup is a lightweight native WhatsApp desktop client.
package main

//go:generate go run ../winres

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"runtime"
	rdebug "runtime/debug"
	"slices"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/unit"

	"github.com/latiefahmad/whatsupclients/internal/accounts"
	"github.com/latiefahmad/whatsupclients/internal/desktop"
	"github.com/latiefahmad/whatsupclients/internal/mock"
	"github.com/latiefahmad/whatsupclients/internal/model"
	"github.com/latiefahmad/whatsupclients/internal/remote"
	"github.com/latiefahmad/whatsupclients/internal/ui"
	"github.com/latiefahmad/whatsupclients/internal/update"
	"github.com/latiefahmad/whatsupclients/internal/wa"
)

// version is the release this build is, set by the release build
// (-ldflags "-X main.version=v1.2.3"). Builds without one don't update.
var version = ""

func main() {
	demo := flag.Bool("demo", false, "show demo chats instead of connecting to WhatsApp")
	debug := flag.Bool("debug", false, "verbose protocol logging")
	dataDir := flag.String("data", defaultDataDir(), "directory for the session database and logs")
	pprofAddr := flag.String("pprof", "", "serve runtime profiles on this localhost address (debugging)")
	background := flag.Bool("background", false, "start in the notification area, without a window (used at login)")
	// COM adds -Embedding (or /Embedding) when a notification click
	// starts the app.
	embedding := flag.Bool("Embedding", false, "started by a notification click (set by Windows)")
	waitPID := flag.Int("wait-pid", 0, "wait for this process to exit first (set by an update's restart)")
	headless := flag.Bool("headless", false, "run without a window, as the server of the smartwatch app (see -host, -port, -token, -phone)")
	hosts := flag.String("host", "", "headless: where the server listens, comma-separated: IP addresses or names, \"localhost\", "+
		"\"tailscale\" (this computer's Tailscale addresses) or \"all\" (every network). Default: localhost,tailscale")
	port := flag.Int("port", 0, fmt.Sprintf("headless: the server's port (default %d)", remote.DefaultPort))
	token := flag.String("token", os.Getenv("WHATSUP_TOKEN"), "headless: the token the watch app asks with, kept from then on "+
		"(default $WHATSUP_TOKEN, or the one made before)")
	phone := flag.String("phone", "", "headless: link with a pairing code for this phone number (with its country code) instead of the QR code")
	flag.Parse()
	if *headless {
		headlessConsole()
	}
	if *port < 0 || *port > 65535 {
		log.Fatalf("-port %d: a port is from 1 to 65535", *port)
	}
	*embedding = *embedding || slices.Contains(flag.Args(), "/Embedding")
	// A chat app idles most of the time; trade a little CPU during bursts
	// (history sync) for a smaller heap. No memory limit: a long session's
	// live heap can come near any fixed one, and then the GC runs back to
	// back on several cores, every frame of a scroll (see memprobe
	// -ballast). Idle trims (memtrim) give the memory back instead.
	rdebug.SetGCPercent(50)
	if *pprofAddr != "" {
		go func() { log.Println(http.ListenAndServe(*pprofAddr, nil)) }()
	} else {
		// Nobody reads the heap profile then, and its records only grow.
		runtime.MemProfileRate = 0
	}

	if *dataDir == defaultDataDir() {
		migrateDataDir()
	}

	// One instance per data directory: a second launch shows the first
	// one's window and exits.
	demoDir := filepath.Join(os.TempDir(), "WhatsUpClients-demo")
	lockDir := *dataDir
	if *demo {
		lockDir = demoDir
	}
	// A chat link (whatsup://, wa.me) on the command line opens its chat:
	// left in a file for the running instance, which drains it whenever a
	// window shows. Written before Lock, so the show it triggers finds it.
	linkFile := filepath.Join(lockDir, "pending-link")
	for _, a := range flag.Args() {
		if ui.ParseAppLink(a) {
			_ = os.MkdirAll(lockDir, 0o700)
			f, err := os.OpenFile(linkFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err == nil {
				_, _ = f.WriteString(a + "\n")
				f.Close()
			}
			break
		}
	}
	if *waitPID != 0 {
		desktop.WaitExit(*waitPID, 15*time.Second)
	}
	if !desktop.Lock(lockDir) {
		if *headless {
			fmt.Fprintln(os.Stderr, "WhatsUp Clients already runs with this data directory (-data); quit it first.")
			os.Exit(1)
		}
		return
	}
	if desktop.EnsureProtocol() {
		log.Println("registered whatsup:// chat links")
	}
	if version != "" && desktop.LinksRegistered() {
		relaunch := []string{}
		if *dataDir != defaultDataDir() {
			relaunch = []string{"-data", *dataDir}
		}
		desktop.RegisterLinks(relaunch)
	}
	if exe, err := os.Executable(); err == nil && version != "" {
		update.Cleanup(exe)
	}

	// Each linked account has a data directory of its own (see accounts);
	// the open one's backend runs.
	root := *dataDir
	open := func(dir string) (model.Backend, error) { return wa.Open(dir, *debug) }
	if *demo {
		root = demoDir
		open = func(dir string) (model.Backend, error) { return demoAccount(root, dir), nil }
	}
	list := accounts.Load(root)
	if *headless {
		*background = false
	}
	opts := ui.Options{
		Window: []app.Option{
			app.Title("WhatsUp Clients"),
			app.Size(unit.Dp(1200), unit.Dp(780)),
			app.MinSize(unit.Dp(760), unit.Dp(500)),
			// The UI draws its own WhatsApp-style title bar.
			app.Decorated(false),
		},
		Hidden:       *background || *embedding,
		NotifyDir:    filepath.Join(*dataDir, "notifications"),
		EmojiDir:     filepath.Join(*dataDir, "emoji"),
		WallpaperDir: filepath.Join(*dataDir, "wallpapers"),
		LinkFile:     linkFile,
		Accounts:     list,
		Open:         open,
		Version:      version,
	}
	if *headless {
		opts.Headless = &ui.Headless{
			Hosts: splitList(*hosts),
			Port:  *port,
			Token: strings.TrimSpace(*token),
			Phone: *phone,
			Out:   os.Stdout,
			ANSI:  ansiTerminal(os.Stdout),
		}
		if isTerminal(os.Stdin) {
			opts.Headless.In = os.Stdin
		}
		// Nothing draws emojis: don't download their font.
		opts.EmojiDir = ""
	}
	if *demo {
		opts.NotifyDir = demoDir
	} else {
		opts.Relaunch = []string{}
		if *dataDir != defaultDataDir() {
			opts.Relaunch = []string{"-data", *dataDir}
		}
	}
	backend, err := open(list.Path(list.Active))
	if err != nil {
		log.Fatal(err)
	}

	if *headless {
		// No window: Gio's main loop isn't needed.
		if err := ui.Run(backend, opts); err != nil {
			log.Fatal(err)
		}
		return
	}
	go func() {
		if err := ui.Run(backend, opts); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

// splitList splits a comma-separated flag.
func splitList(s string) []string {
	var out []string
	for v := range strings.SplitSeq(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// demoAccount is the demo backend of an account's directory: the usual
// demo data, under another name for the accounts added after the first.
func demoAccount(root, dir string) model.Backend {
	if filepath.Clean(dir) == filepath.Clean(root) {
		return mock.New()
	}
	n := filepath.Base(dir)
	return mock.NewAccount("Demo account "+n, "+1 555 010"+n, "1555010"+n+"@s.whatsapp.net")
}

func defaultDataDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "whatsup-data"
	}
	return filepath.Join(dir, "WhatsUpClients")
}

// migrateDataDir moves the previous release's data directory to the new
// name, so upgrades from WazzapClients keep their session, chats and
// accounts. It runs only for the default directory, never for -data.
func migrateDataDir() {
	newDir := defaultDataDir()
	if newDir == "whatsup-data" {
		return
	}
	if _, err := os.Stat(newDir); err == nil {
		return
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	oldDir := filepath.Join(dir, "WazzapClients")
	if _, err := os.Stat(oldDir); err != nil {
		return
	}
	_ = os.Rename(oldDir, newDir)
}
