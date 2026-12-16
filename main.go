package main

import (
	"context"
	"fmt"
	"go-natter/forward"
	"go-natter/service"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

func main() {
	var (
		localPort   uint16
		forwardPort uint16
		script      string
		mode        string
	)

	root := &cobra.Command{Use: "go-natter", PreRunE: func(cmd *cobra.Command, args []string) error {
		switch mode {
		case string(forward.SocketMode), string(forward.IptablesMode):
			return nil
		default:
			return fmt.Errorf("unknown forward mode: %s", mode)
		}
	},
		Run: func(*cobra.Command, []string) {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			s := service.NewService(ctx, localPort, forwardPort, script, forward.ForwardMode(mode))
			err := s.Run()
			if err != nil {
				slog.Error("service failed", "error", err)
			}
		}}
	root.Flags().Uint16VarP(&localPort, "port", "p", 9090, "local port")
	root.Flags().Uint16VarP(&forwardPort, "forward", "f", 0, "forward port")
	root.Flags().StringVarP(&script, "script", "s", "", "callback script")
	root.Flags().StringVarP(&mode, "mode", "m", string(forward.SocketMode), "forward mode")
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
