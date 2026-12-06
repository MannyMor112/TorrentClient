package command

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/MannyMor112/TorrentClient/torrent"
	cenklog "github.com/cenkalti/log"
	"github.com/urfave/cli"
)

type serverOptions struct {
	openBrowser  bool
	interactive  bool
	reuseRunning bool
	autoClose    bool
}

func ServerCommand() cli.Command {
	return cli.Command{
		Name:  "server",
		Usage: "run stratum web ui, rpc server, and torrent daemon",
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:  "config,c",
				Usage: "read config from `FILE`",
				Value: torrent.DefaultConfigPath(),
			},
			cli.StringFlag{
				Name:  "host",
				Usage: "override web ui & rpc listen `HOST`",
			},
			cli.IntFlag{
				Name:  "port,p",
				Usage: "override web ui & rpc listen `PORT`",
			},
			cli.StringFlag{
				Name:  "data-dir",
				Usage: "override download data `DIR`",
			},
			cli.StringFlag{
				Name:  "db",
				Usage: "override session database `FILE`",
			},
			cli.BoolFlag{
				Name:  "open",
				Usage: "open the web ui in your default browser",
			},
		},
		Action: handleServer,
	}
}

// RunDefault runs Stratum directly when invoked with no subcommand (e.g.
// double-clicking the executable on Windows or macOS).
func RunDefault(c *cli.Context) error {
	if c.NArg() > 0 {
		return fmt.Errorf("unknown command %q (run '%s --help' for usage)", c.Args().First(), c.App.HelpName)
	}
	open := !c.GlobalBool("no-browser")
	return runServer(c, serverOptions{
		openBrowser:  open,
		interactive:  true,
		reuseRunning: true,
		autoClose:    open && !c.GlobalBool("keep-open"),
	})
}

func handleServer(c *cli.Context) error {
	return runServer(c, serverOptions{
		openBrowser:  c.Bool("open") && !c.GlobalBool("no-browser"),
		interactive:  false,
		reuseRunning: false,
		autoClose:    false,
	})
}

func runServer(c *cli.Context, opts serverOptions) error {
	base := torrent.DefaultConfig
	base.DataDirIncludesTorrentID = false

	cfg, err := prepareConfigWithBase(c, base)
	if err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not load configuration: %v\n", err)
			showStartupError("Stratum", fmt.Sprintf("Stratum could not load configuration:\n\n%v", err))
		}
		return err
	}

	cfg.RPCEnabled = true
	if c.IsSet("host") {
		cfg.RPCHost = c.String("host")
	}
	if c.IsSet("port") {
		cfg.RPCPort = c.Int("port")
	}
	if c.IsSet("data-dir") {
		cfg.DataDir = c.String("data-dir")
	}
	if c.IsSet("db") {
		cfg.Database = c.String("db")
	}

	cfg.Database = torrent.ExpandPath(cfg.Database)
	cfg.DataDir = torrent.ExpandPath(cfg.DataDir)

	uiURL := "http://" + net.JoinHostPort(browserHost(cfg.RPCHost), strconv.Itoa(cfg.RPCPort))

	if opts.reuseRunning && isStratumRunning(uiURL) {
		fmt.Printf("Stratum is already running at %s\n", uiURL)
		if opts.openBrowser {
			fmt.Println("Opening Web UI in your browser...")
			_ = openBrowser(uiURL)
		}
		return nil
	}

	if opts.interactive && runtime.GOOS == "windows" {
		logDir := torrent.DefaultConfigDir()
		if mkErr := os.MkdirAll(logDir, os.ModeDir|0o750); mkErr == nil {
			logPath := filepath.Join(logDir, "stratum.log")
			if logFile, openErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640); openErr == nil {
				cfg.CustomLogHandler = cenklog.NewFileHandler(logFile)
				defer logFile.Close()
			}
		}
	}

	var idleShutdownC chan struct{}
	if opts.autoClose {
		idleShutdownC = make(chan struct{}, 1)
		cfg.WebIdleShutdownGrace = 4 * time.Second
		cfg.OnWebIdleShutdown = func() {
			select {
			case idleShutdownC <- struct{}{}:
			default:
			}
		}
	}

	if err := os.MkdirAll(cfg.DataDir, os.ModeDir|cfg.FilePermissions); err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not prepare downloads folder %q: %v\n", cfg.DataDir, err)
			showStartupError("Stratum", fmt.Sprintf("Stratum could not prepare downloads folder %q:\n\n%v", cfg.DataDir, err))
		}
		return err
	}

	ses, err := torrent.NewSession(cfg)
	if err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not start: %v\n", err)
			showStartupError("Stratum", fmt.Sprintf("Stratum could not start:\n\n%v", err))
		}
		return err
	}

	fmt.Printf("\nStratum v%s\n", torrent.Version)
	fmt.Printf("  Web UI:    %s\n", uiURL)
	fmt.Printf("  Downloads: %s\n", cfg.DataDir)
	if opts.autoClose {
		fmt.Println("\nStratum will close automatically a few seconds after you close the browser tab.")
	} else {
		fmt.Println("\nKeep this window open while downloading or seeding.")
		fmt.Println("Press Ctrl+C or close this window to stop Stratum.")
	}

	if opts.openBrowser {
		go func() {
			time.Sleep(150 * time.Millisecond)
			if err := openBrowser(uiURL); err != nil {
				log.Warningf("could not open browser automatically (%v); open %s manually", err, uiURL)
			}
		}()
	}

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	select {
	case s := <-ch:
		log.Noticef("received %s, stopping server", s)
	case <-idleShutdownC:
		log.Notice("browser tab closed, stopping server")
	}

	return ses.Close()
}
