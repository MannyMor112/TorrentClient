package command

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/MannyMor112/TorrentClient/torrent"
	"github.com/urfave/cli"
)

type serverOptions struct {
	openBrowser  bool
	interactive  bool
	reuseRunning bool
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
	return runServer(c, serverOptions{
		openBrowser:  !c.GlobalBool("no-browser"),
		interactive:  true,
		reuseRunning: true,
	})
}

func handleServer(c *cli.Context) error {
	return runServer(c, serverOptions{
		openBrowser:  c.Bool("open") && !c.GlobalBool("no-browser"),
		interactive:  false,
		reuseRunning: false,
	})
}

func runServer(c *cli.Context, opts serverOptions) error {
	base := torrent.DefaultConfig
	base.DataDirIncludesTorrentID = false

	cfg, err := prepareConfigWithBase(c, base)
	if err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not load configuration: %v\n", err)
			pauseBeforeExitOnWindows()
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

	if err := os.MkdirAll(cfg.DataDir, os.ModeDir|cfg.FilePermissions); err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not prepare downloads folder %q: %v\n", cfg.DataDir, err)
			pauseBeforeExitOnWindows()
		}
		return err
	}

	ses, err := torrent.NewSession(cfg)
	if err != nil {
		if opts.interactive {
			fmt.Fprintf(os.Stderr, "\nStratum could not start: %v\n", err)
			pauseBeforeExitOnWindows()
		}
		return err
	}

	fmt.Printf("\nStratum v%s\n", torrent.Version)
	fmt.Printf("  Web UI:    %s\n", uiURL)
	fmt.Printf("  Downloads: %s\n", cfg.DataDir)
	fmt.Println("\nKeep this window open while downloading or seeding.")
	fmt.Println("Press Ctrl+C or close this window to stop Stratum.")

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
	s := <-ch
	log.Noticef("received %s, stopping server", s)

	return ses.Close()
}
