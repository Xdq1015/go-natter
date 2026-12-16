package forward

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strconv"
	"sync"
)

type SocketForward struct {
	lc        net.ListenConfig
	localPort uint16
}

func NewSocketForward(lc net.ListenConfig, localPort uint16) *SocketForward {
	return &SocketForward{
		lc:        lc,
		localPort: localPort,
	}
}

func (s *SocketForward) Run(ctx context.Context, target <-chan string) error {
	ln, err := s.lc.Listen(ctx, "tcp", net.JoinHostPort("0.0.0.0", strconv.Itoa(int(s.localPort))))
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() {
		slog.Info("tcp forwarding stop")
		ln.Close()
	})
	defer stop()
	addr := <-target
	slog.Info("tcp forwarding", "from", ln.Addr(), "to", addr)
	for {
		select {
		case addr = <-target:
			slog.Info("change forwarding addr", "addr", addr)
		default:
			src, err := ln.Accept()
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
			slog.Debug("incoming conn", "from", src.LocalAddr())
			if ctx.Err() != nil {
				src.Close()
				return nil
			}
			go func() {
				err := transport(src, addr)
				if err != nil {
					slog.Error("transport failed", "error", err)
				} else {
					slog.Debug("handle conn finish", "from", src.LocalAddr())
				}
			}()
		}
	}
}

func transport(src net.Conn, target string) error {
	defer src.Close()
	dst, err := net.Dial("tcp", target)
	if err != nil {
		return err
	}
	defer dst.Close()
	wg := sync.WaitGroup{}
	wg.Add(2)
	go tcpChannel(&wg, src, dst)
	go tcpChannel(&wg, dst, src)
	wg.Wait()
	return nil
}

func tcpChannel(wg *sync.WaitGroup, src, dst net.Conn) {
	defer wg.Done()
	io.Copy(src, dst)
	if tc, ok := src.(*net.TCPConn); ok {
		tc.CloseWrite()
	}
}
