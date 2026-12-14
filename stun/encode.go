package stun

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"io"
)

type encoder struct {
	buf *bytes.Buffer
}

func NewEncoder() *encoder {
	buf := make([]byte, 0, 512)
	return &encoder{buf: bytes.NewBuffer(buf)}
}

func (e *encoder) encode(w io.Writer, p *StunPacket) error {
	mt := p.Class | MethodBinding
	err := binary.Write(e.buf, binary.BigEndian, mt)
	if err != nil {
		return err
	}
	err = binary.Write(e.buf, binary.BigEndian, p.Len)
	if err != nil {
		return err
	}
	e.buf.Write(magicCookie[:])
	e.buf.Write(p.ID[:])
	if p.Len != 0 {
		for name, bs := range p.Attributes {
			b, err := hex.DecodeString(name)
			if err != nil {
				return err
			}
			e.buf.Write(b)
			err = binary.Write(e.buf, binary.BigEndian, uint16(len(bs)))
			if err != nil {
				return err
			}
			e.buf.Write(bs)
		}
	}
	_, err = e.buf.WriteTo(w)
	e.buf.Reset()
	return err
}
