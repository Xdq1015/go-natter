package stun

import (
	"encoding/hex"
	"log/slog"
	"net"
)

func RequestTCP(conn net.Conn) (string, error) {
	p := NewStunPacket(ClassRequest)
	e := NewEncoder()
	err := e.encode(conn, p)
	if err != nil {
		return "", err
	}
	slog.Debug("request send", "id", hex.EncodeToString(p.ID[:]))
	d := NewDecoder(conn)
	resp, err := d.decode()
	if err != nil {
		return "", err
	}
	remote, err := resp.RemoteAddr()
	if err != nil {
		return "", err
	}
	return remote, nil
}
