package stun

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"strconv"
)

var (
	magicCookie = [4]byte{33, 18, 164, 66}
)

const TCPAddr = "stunserver2025.stunprotocol.org:3478"
const UDPAddr = "stun.miwifi.com:3478"

const (
	ClassRequest    uint16 = 0x0000
	ClassIndication uint16 = 0x0010
	ClassSuccess    uint16 = 0x0100
	ClassError      uint16 = 0x0110
)

const (
	MethodBinding uint16 = 0x0001
)

type StunPacket struct {
	ID         [12]byte
	Class      uint16
	Len        uint16
	Attributes map[string][]byte
	header     []byte
}

func (s *StunPacket) RemoteAddr() (string, error) {
	if bs, ok := s.Attributes["0020"]; ok {
		return s.decodeAddr(bs, true)
	}
	if bs, ok := s.Attributes["0001"]; ok {
		return s.decodeAddr(bs, false)
	}
	return "", fmt.Errorf("no address respond")
}

func bytesXor(s1, s2 []byte) []byte {
	out := make([]byte, len(s1))
	for i := range s1 {
		out[i] = s1[i] ^ s2[i]
	}
	return out
}

func (s *StunPacket) decodeAddr(src []byte, xor bool) (string, error) {
	family := src[1]
	port := binary.BigEndian.Uint16(src[2:4])
	if xor {
		port ^= 8466
	}
	var ip net.IP
	switch family {
	case 1:
		if xor {
			ip = net.IP(bytesXor(src[4:8], s.header[4:8]))
		} else {
			ip = net.IP(src[4:8])
		}
	case 2:
		if xor {
			ip = net.IP(bytesXor(src[4:20], s.header[4:20]))
		} else {
			ip = net.IP(src[4:20])
		}
	default:
		return "", fmt.Errorf("unexpected addr family: %d", family)
	}
	return net.JoinHostPort(ip.String(), strconv.Itoa(int(port))), nil
}

func NewStunPacket(class uint16) *StunPacket {
	return &StunPacket{
		ID:         transactionID(),
		Class:      class,
		Attributes: map[string][]byte{},
	}
}

func transactionID() [12]byte {
	id := [12]byte{}
	rand.Read(id[:])
	return id
}
