package stun

import (
	"encoding/hex"
	"log/slog"
	"net"
)

func RequestUDP(address string) error {
	conn, err := net.Dial("udp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	p := NewStunPacket(ClassRequest)
	e := NewEncoder()
	err = e.encode(conn, p)
	if err != nil {
		return err
	}
	slog.Info("request send", "id", hex.EncodeToString(p.ID[:]))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	println("read done")
	resp, err := decodeBytes(buf[:n])
	if err != nil {
		return err
	}
	slog.Info("resp", "id", hex.EncodeToString(resp.ID[:]), "class", resp.Class)
	return nil
}
