package packet

import (
	"encoding/binary"
	"errors"
)

var errIndexOutOfRange = errors.New("index out of range")

type Packet struct {
	OpCode int16
	Index  int16
	Size   int16
	Data   []byte
}

//go:noinline
func (p *Packet) grow(n int) {
	need := len(p.Data) + n
	newCap := cap(p.Data) * 2
	if newCap < need {
		newCap = need
	}
	if newCap < 32 {
		newCap = 32
	}
	buf := make([]byte, len(p.Data), newCap)
	copy(buf, p.Data)
	p.Data = buf
}

func (p *Packet) New(opCode int16) {
	p.OpCode = opCode
	p.Index = 0
	p.Size = 0
	if cap(p.Data) == 0 {
		p.Data = make([]byte, 0, 32)
	} else {
		p.Data = p.Data[:0]
	}
}

func (p *Packet) Fill(data []byte) {
	if len(data) < 4 {
		p.Size = 0
		p.OpCode = 0
		p.Index = 0
		p.Data = p.Data[:0]
		return
	}

	p.Size = int16(binary.BigEndian.Uint16(data[0:2]))
	p.OpCode = int16(binary.BigEndian.Uint16(data[2:4]))
	p.Index = 0

	payload := data[4:]
	if len(payload) == 0 {
		p.Data = p.Data[:0]
		return
	}
	if cap(p.Data) >= len(payload) {
		p.Data = p.Data[:len(payload)]
	} else {
		p.Data = make([]byte, len(payload))
	}
	copy(p.Data, payload)
}

func (p *Packet) Resume(data []byte) {
	p.Data = append(p.Data, data...)
}

func (p *Packet) IsDone() bool {
	return p.Size == int16(len(p.Data))
}

func (p *Packet) GetBytes() []byte {
	n := len(p.Data)
	ret := make([]byte, 4+n)
	binary.BigEndian.PutUint16(ret[0:2], uint16(n))
	binary.BigEndian.PutUint16(ret[2:4], uint16(p.OpCode))
	copy(ret[4:], p.Data)
	return ret
}

func (p *Packet) WriteByte(value byte) {
	p.Data = append(p.Data, value)
	p.Size++
}

func (p *Packet) WriteShort(value int16) {
	p.Data = append(p.Data, byte(value>>8), byte(value))
	p.Size += 2
}

func (p *Packet) WriteInteger(value int) {
	p.Data = append(p.Data, byte(value>>24), byte(value>>16), byte(value>>8), byte(value))
	p.Size += 4
}

func (p *Packet) WriteString(value string) {
	n := len(value)
	if cap(p.Data)-len(p.Data) < 2+n {
		p.grow(2 + n)
	}
	p.Data = append(p.Data, byte(n>>8), byte(n))
	p.Data = append(p.Data, value...)
	p.Size += int16(n) + 2
}

func (p *Packet) WriteBytes(value []byte) {
	n := len(value)
	if cap(p.Data)-len(p.Data) < 2+n {
		p.grow(2 + n)
	}
	p.Data = append(p.Data, byte(n>>8), byte(n))
	p.Data = append(p.Data, value...)
	p.Size += int16(n) + 2
}

func (p *Packet) ReadByte() (byte, error) {
	idx := int(p.Index)
	if idx < 0 || idx+1 > len(p.Data) {
		return 0, errIndexOutOfRange
	}

	ret := p.Data[idx]
	p.Index++
	return ret, nil
}

func (p *Packet) ReadShort() (int16, error) {
	idx := int(p.Index)
	if idx < 0 || idx+2 > len(p.Data) {
		return 0, errIndexOutOfRange
	}

	ret := int16(binary.BigEndian.Uint16(p.Data[idx : idx+2]))
	p.Index += 2
	return ret, nil
}

func (p *Packet) ReadInteger() (int, error) {
	idx := int(p.Index)
	if idx < 0 || idx+4 > len(p.Data) {
		return 0, errIndexOutOfRange
	}

	ret := int(binary.BigEndian.Uint32(p.Data[idx : idx+4]))
	p.Index += 4
	return ret, nil
}

func (p *Packet) ReadString() (string, error) {
	idx := int(p.Index)
	if idx < 0 || idx+2 > len(p.Data) {
		return "", errIndexOutOfRange
	}

	length := int(binary.BigEndian.Uint16(p.Data[idx : idx+2]))
	start := idx + 2
	if start+length > len(p.Data) {
		return "", errIndexOutOfRange
	}

	p.Index = int16(start + length)
	if length == 0 {
		return "", nil
	}
	return string(p.Data[start : start+length]), nil
}

func (p *Packet) ReadBytes() ([]byte, error) {
	idx := int(p.Index)
	if idx < 0 || idx+2 > len(p.Data) {
		return []byte{}, errIndexOutOfRange
	}

	length := int(binary.BigEndian.Uint16(p.Data[idx : idx+2]))
	start := idx + 2
	if start+length > len(p.Data) {
		return []byte{}, errIndexOutOfRange
	}

	p.Index = int16(start + length)
	if length == 0 {
		return []byte{}, nil
	}
	bret := make([]byte, length)
	copy(bret, p.Data[start:start+length])
	return bret, nil
}
