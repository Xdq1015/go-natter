package forward

import (
	"context"
	"io"
	"log/slog"
	"net"
	"sync"
)

func Forward(ctx context.Context, ln net.Listener, target chan string) error {
	defer ln.Close()
	addr := <-target
	slog.Info("tcp forwarding", "from", ln.Addr(), "to", addr)
	for {
		select {
		case _ = <-ctx.Done():
			return nil
		case addr = <-target:
			slog.Info("change forwarding addr", "addr", addr)
		default:
			src, err := ln.Accept()
			if err != nil {
				return err
			}
			slog.Debug("incoming conn", "from", src.LocalAddr())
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
