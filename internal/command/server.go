package command

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/MannyMor112/TorrentClient/torrent"
	"github.com/urfave/cli"
)

func ServerCommand() cli.Command {
	return cli.Command{
		Name:  "server",
		Usage: "run stratum web ui, rpc server, and torrent daemon",
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:  "config,c",
				Usage: "read config from `FILE`",
				Value: "$HOME/rain/config.yaml",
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
		},
		Action: handleServer,
	}
}

func handleServer(c *cli.Context) error {
	cfg, err := prepareConfig(c)
	if err != nil {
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

	ses, err := torrent.NewSession(cfg)
	if err != nil {
		return err
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	s := <-ch
	log.Noticef("received %s, stopping server", s)

	return ses.Close()
}
