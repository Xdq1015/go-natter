package service

import (
	"context"
	"errors"
	"fmt"
	"go-natter/forward"
	"go-natter/stun"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"
)

type Service struct {
	localPort   uint16
	forwardPort uint16
	script      string
	ctx         context.Context
	publicAddr  string
	target      chan string
	fd          forward.Forward
	wg          *sync.WaitGroup
}

func NewService(ctx context.Context, localPort, forwardPort uint16, script string, mode forward.ForwardMode) *Service {
	slog.Info("forward mode", "mode", mode)
	var fd forward.Forward
	if mode == forward.SocketMode {
		fd = forward.NewSocketForward(net.ListenConfig{Control: reuseControl}, localPort)
	} else {
		fd = forward.NewIptablesForward("tcp", localPort)
	}
	return &Service{
		localPort:   localPort,
		forwardPort: forwardPort,
		script:      script,
		target:      make(chan string, 1),
		ctx:         ctx,
		fd:          fd,
		wg:          &sync.WaitGroup{},
	}
}

func (s *Service) LaunchForward() {
	err := s.fd.Run(s.ctx, s.target)
	if err != nil {
		slog.Error("port forward start failed", "error", err)
		return
	}
}

func (s *Service) Run() error {
	localAddr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf(":%d", s.localPort))
	if err != nil {
		return err
	}
	s.wg.Go(s.LaunchForward)
	if s.forwardPort != 0 {
		s.target <- fmt.Sprintf("127.0.0.1:%d", s.forwardPort)
	}
	s.wg.Go(func() {
		dial := net.Dialer{LocalAddr: localAddr, Control: reuseControl}
	L:
		for {
			select {
			case <-s.ctx.Done():
				break L
			default:
				err = s.stunPingPong(&dial)
				if err != nil {
					if !errors.Is(err, io.EOF) {
						slog.Warn("stun pingpong failed", "error", err)
					}
					time.Sleep(10 * time.Second)
				} else {
					break L
				}
			}
		}
		slog.Info("stop stun pingpong")
	})
	s.wg.Wait()
	return nil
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
	tick := time.Tick(30 * time.Second)
	err = s.pingpongRequest(conn, localAddr)
	if err != nil {
		return err
	}
	for {
		select {
		case <-s.ctx.Done():
			return nil
		case <-tick:
			err = s.pingpongRequest(conn, localAddr)
			if err != nil {
				return err
			}
		}
	}
}

func (s *Service) pingpongRequest(conn net.Conn, localAddr *net.TCPAddr) error {
	remote, err := stun.RequestTCP(conn)
	if err != nil {
		return fmt.Errorf("request stun server failed: %w", err)
	}
	if remote != s.publicAddr {
		s.publicAddr = remote
		slog.Info("get public addr", "publicAddr", remote)
		addr, err := net.ResolveTCPAddr("tcp", remote)
		if err != nil {
			slog.Error("parse remote addr failed", "error", err)
			return nil
		}
		if s.forwardPort == 0 {
			s.target <- fmt.Sprintf("127.0.0.1:%d", addr.Port)
		}
		if s.script != "" {
			slog.Info("call script", "script", s.script)
			err = callScript(s.script, localAddr.Network(), localAddr.IP.String(), localAddr.Port, addr.IP.String(), addr.Port)
			if err != nil {
				slog.Warn("script exec failed", "error", err)
			}
		}
	}
	return nil
}
