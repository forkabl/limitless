package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "limitless",
		Usage: "Manage development workspaces",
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
