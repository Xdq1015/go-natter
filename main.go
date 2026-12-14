package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	var (
		localPort   uint16
		forwardPort uint16
		script      string
	)

	root := &cobra.Command{Use: "go-natter", Short: "",
		Run: func(*cobra.Command, []string) {
			s := Service{LocalPort: localPort, ForwardPort: forwardPort, Script: script}
			err := s.Run()
			if err != nil {
				slog.Error("service failed", "error", err)
			}
		}}
	root.Flags().Uint16VarP(&localPort, "port", "p", 9090, "local port")
	root.Flags().Uint16VarP(&forwardPort, "forward", "f", 0, "forward port")
	root.Flags().StringVarP(&script, "script", "s", "", "callback script")
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
