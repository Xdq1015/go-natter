package main

import (
	"context"
	"fmt"
	"go-natter/forward"
	"go-natter/stun"
	"log/slog"
	"net"
	"time"
)

type Service struct {
	LocalPort   uint16
	ForwardPort uint16
	Script      string
	publicAddr  string
	target      chan string
}

func (s *Service) Run() error {
	s.target = make(chan string, 1)
	localAddr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf(":%d", s.LocalPort))
	if err != nil {
		return err
	}
	lc := net.ListenConfig{Control: reuseControl}
	ln, err := lc.Listen(context.Background(), "tcp", localAddr.String())
	if err != nil {
		return err
	}
	go func() {
		err := forward.Forward(context.Background(), ln, s.target)
		if err != nil {
			slog.Error("forward error", "error", err)
		}
	}()
	if s.ForwardPort != 0 {
		s.target <- fmt.Sprintf("127.0.0.1:%d", s.ForwardPort)
	}
	dial := net.Dialer{LocalAddr: localAddr, Control: reuseControl}
	for {
		err = s.stunPingPong(&dial)
		if err != nil {
			slog.Warn("stun pingpong failed", "error", err)
			time.Sleep(10 * time.Second)
		}
	}
}

func (s *Service) stunPingPong(dial *net.Dialer) error {
	conn, err := dial.Dial("tcp", stun.TCPAddr)
	if err != nil {
		return fmt.Errorf("connect stun server failed: %s", err)
	}
	defer conn.Close()
	localAddr, err := net.ResolveTCPAddr("tcp", conn.LocalAddr().String())
	if err != nil {
		return err
	}
	for {
		remote, err := stun.RequestTCP(conn)
		if err != nil {
			return fmt.Errorf("request stun server failed: %s", err)
		}
		if remote != s.publicAddr {
			s.publicAddr = remote
			slog.Info("get public addr", "publicAddr", remote)
			addr, err := net.ResolveTCPAddr("tcp", remote)
			if s.ForwardPort == 0 {
				s.target <- fmt.Sprintf("127.0.0.1:%d", addr.Port)
			}
			if s.Script != "" {
				slog.Info("call script", "script", s.Script)
				if err != nil {
					slog.Error("parse remote addr failed", "error", err)
					continue
				}
				err = CallScript(s.Script, localAddr.Network(), localAddr.IP.String(), localAddr.Port, addr.IP.String(), addr.Port)
				if err != nil {
					slog.Warn("script exec failed", "error", err)
				}
			}
		}
		time.Sleep(30 * time.Second)
	}
}
