package main

import (
	"context"
	"fmt"
	"os"

	"github.com/forkabl/limitless/internal/session"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "limitless",
		Usage: "Manage development workspaces",
		Commands: []*cli.Command{
			{
				Name:  "session",
				Usage: "Record coding agent sessions",
				Commands: []*cli.Command{
					{
						Name:  "record",
						Usage: "Record a SessionStart hook from JSON on stdin",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "harness", Usage: "Agent harness: codex or claude-code", Required: true},
							&cli.BoolFlag{Name: "supports-resume", Usage: "The harness supports resuming sessions"},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							if cmd.Args().Len() > 0 {
								return fmt.Errorf("unexpected argument: %q", cmd.Args().First())
							}
							return session.Record(ctx, cmd.Reader, cmd.String("harness"), cmd.Bool("supports-resume"))
						},
					},
				},
			},
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "greet",
				Usage: "Print hello world",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() > 0 {
				return fmt.Errorf("unexpected argument: %q", cmd.Args().First())
			}
			if !cmd.Bool("greet") {
				return cli.ShowAppHelp(cmd)
			}
			_, err := fmt.Fprintln(cmd.Writer, "hello world")
			return err
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
