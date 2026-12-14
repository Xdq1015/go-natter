package stun

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"io"
)

type decoder struct {
	buf []byte
	br  *bufio.Reader
}

func NewDecoder(r io.Reader) *decoder {
	return &decoder{
		buf: make([]byte, 512),
		br:  bufio.NewReader(r),
	}
}

func decodeAttr(body []byte, bl uint16) (map[string][]byte, error) {
	attributes := make(map[string][]byte)
	if bl != 0 {
		var offset uint16
		for {
			if offset == bl {
				break
			}
			name := hex.EncodeToString(body[offset : offset+2])
			length := binary.BigEndian.Uint16(body[offset+2 : offset+4])
			payload := make([]byte, length)
			copy(payload, body[offset+4:offset+4+length])
			attributes[name] = payload
			offset += 4 + length
		}
	}
	return attributes, nil
}

func decodeBytes(bs []byte) (*StunPacket, error) {
	mt := binary.BigEndian.Uint16(bs[:2])
	class := mt & ClassError
	ml := binary.BigEndian.Uint16(bs[2:4])
	var id [12]byte
	copy(id[:], bs[8:20])
	body := bs[20 : 20+ml]
	attributes, err := decodeAttr(body, ml)
	if err != nil {
		return nil, err
	}
	return &StunPacket{ID: id, Class: class, Attributes: attributes}, nil
}

func (d *decoder) decode() (*StunPacket, error) {
	h, err := d.br.Peek(20)
	if err != nil {
		return nil, err
	}
	mt := binary.BigEndian.Uint16(h[:2])
	class := mt & ClassError
	ml := binary.BigEndian.Uint16(h[2:4])
	var id [12]byte
	copy(id[:], h[8:20])
	_, err = d.br.Discard(20)
	if err != nil {
		return nil, err
	}
	body := d.buf[:ml]
	_, err = io.ReadFull(d.br, body)
	if err != nil {
		return nil, err
	}
	attributes, err := decodeAttr(body, ml)
	if err != nil {
		return nil, err
	}
	return &StunPacket{ID: id, Class: class, Len: ml, Attributes: attributes, header: h}, nil
}
