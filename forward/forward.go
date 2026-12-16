package forward

import "context"

type ForwardMode string

const (
	SocketMode   ForwardMode = "socket"
	IptablesMode ForwardMode = "iptables"
)

type Forward interface {
	Run(ctx context.Context, address <-chan string) error
}
