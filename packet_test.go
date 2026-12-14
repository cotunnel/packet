package packet

import (
	"bytes"
	"strings"
	"testing"
)

func TestPacketReadmeExampleWireBytes(t *testing.T) {
	p := Packet{}
	p.New(1)
	p.WriteByte(1)
	p.WriteInteger(1234)
	p.WriteString("this is test text")

	want := []byte{
		0, 24, 0, 1, 1, 0, 0, 4, 210, 0, 17,
		116, 104, 105, 115, 32, 105, 115, 32, 116, 101, 115, 116, 32, 116, 101, 120, 116,
	}
	if got := p.GetBytes(); !bytes.Equal(got, want) {
		t.Fatalf("GetBytes() = %v, want %v", got, want)
	}
}

func TestPacketRoundTripAndReuse(t *testing.T) {
	payload := bytes.Repeat([]byte{0xAB, 0xCD, 0xEF, 0x01}, 1024)
	longStr := strings.Repeat("cotunnel-tunnel-test-", 30)

	var p Packet
	p.New(2010)
	p.WriteByte(0x7F)
	p.WriteShort(-12345)
	p.WriteShort(32000)
	p.WriteInteger(0)
	p.WriteInteger(0x12345678)
	p.WriteInteger(0x7FFFFFFF)
	p.WriteString("")
	p.WriteString(longStr)
	p.WriteBytes(nil)
	p.WriteBytes(payload)

	var rx Packet
	rx.Fill(p.GetBytes())
	if !rx.IsDone() || rx.OpCode != 2010 {
		t.Fatalf("Fill mismatch: done=%v op=%d size=%d len=%d", rx.IsDone(), rx.OpCode, rx.Size, len(rx.Data))
	}

	b, err := rx.ReadByte()
	if err != nil || b != 0x7F {
		t.Fatalf("ReadByte = (%v, %v)", b, err)
	}
	if s, err := rx.ReadShort(); err != nil || s != -12345 {
		t.Fatalf("ReadShort #1 = (%v, %v)", s, err)
	}
	if s, err := rx.ReadShort(); err != nil || s != 32000 {
		t.Fatalf("ReadShort #2 = (%v, %v)", s, err)
	}
	for _, want := range []int{0, 0x12345678, 0x7FFFFFFF} {
		if v, err := rx.ReadInteger(); err != nil || v != want {
			t.Fatalf("ReadInteger = (%v, %v), want %v", v, err, want)
		}
	}
	if s, err := rx.ReadString(); err != nil || s != "" {
		t.Fatalf("empty ReadString = (%q, %v)", s, err)
	}
	if s, err := rx.ReadString(); err != nil || s != longStr {
		t.Fatalf("long ReadString len=%d err=%v", len(s), err)
	}
	if raw, err := rx.ReadBytes(); err != nil || len(raw) != 0 {
		t.Fatalf("empty ReadBytes = (%v, %v)", raw, err)
	}
	if raw, err := rx.ReadBytes(); err != nil || !bytes.Equal(raw, payload) {
		t.Fatalf("long ReadBytes len=%d err=%v", len(raw), err)
	}

	// Reuse both tx and rx receivers with a smaller packet.
	p.New(2005)
	p.WriteInteger(99)
	rx.Fill(p.GetBytes())
	rx.Fill(p.GetBytes())
	if v, err := rx.ReadInteger(); err != nil || v != 99 {
		t.Fatalf("ReadInteger after reuse = (%d, %v), want (99, nil)", v, err)
	}
}

func TestPacketResumeAndBounds(t *testing.T) {
	var tx Packet
	tx.New(1013)
	tx.WriteString("hello")
	tx.WriteInteger(443)
	wire := tx.GetBytes()

	var rx Packet
	rx.Fill(wire[:4])
	for pos := 4; pos < len(wire); pos++ {
		if rx.IsDone() {
			t.Fatalf("IsDone true prematurely at %d/%d", pos, len(wire))
		}
		rx.Resume(wire[pos : pos+1])
	}
	if !rx.IsDone() {
		t.Fatalf("IsDone false after full Resume")
	}
	if s, err := rx.ReadString(); err != nil || s != "hello" {
		t.Fatalf("ReadString = (%q, %v)", s, err)
	}
	if v, err := rx.ReadInteger(); err != nil || v != 443 {
		t.Fatalf("ReadInteger = (%d, %v)", v, err)
	}

	rx.Fill([]byte{1, 2})
	if rx.Size != 0 || rx.OpCode != 0 || len(rx.Data) != 0 {
		t.Fatalf("short Fill did not reset packet cleanly")
	}
	for _, p := range []Packet{
		rx,
		{Data: []byte{0x01}},
		{Index: -1, Data: []byte{1, 2, 3, 4}},
	} {
		if _, err := p.ReadShort(); err == nil {
			t.Fatalf("expected ReadShort error on invalid packet %+v", p)
		}
		if _, err := p.ReadInteger(); err == nil {
			t.Fatalf("expected ReadInteger error on invalid packet %+v", p)
		}
		if _, err := p.ReadString(); err == nil {
			t.Fatalf("expected ReadString error on invalid packet %+v", p)
		}
		if _, err := p.ReadBytes(); err == nil {
			t.Fatalf("expected ReadBytes error on invalid packet %+v", p)
		}
	}
	for _, p := range []Packet{
		{Data: []byte{0x00, 0x0A, 'a', 'b'}},
	} {
		if _, err := p.ReadString(); err == nil {
			t.Fatalf("expected ReadString error on truncated packet")
		}
		if _, err := p.ReadBytes(); err == nil {
			t.Fatalf("expected ReadBytes error on truncated packet")
		}
	}
}

func benchSmallPacket() Packet {
	var p Packet
	p.New(1013)
	p.WriteByte(1)
	p.WriteInteger(8080)
	p.WriteString("127.0.0.1")
	return p
}

func benchLargePacket() Packet {
	var p Packet
	p.New(2010)
	p.WriteString("1234")
	p.WriteString("listener-1")
	p.WriteBytes(bytes.Repeat([]byte("A"), 4096))
	return p
}

func BenchmarkPacketWriteSmall(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var p Packet
		p.New(1013)
		p.WriteByte(1)
		p.WriteShort(443)
		p.WriteInteger(8080)
		p.WriteString("127.0.0.1")
		if p.Size == 0 {
			b.Fatal("unexpected size")
		}
	}
}

func BenchmarkPacketWriteLargePayload(b *testing.B) {
	payload := bytes.Repeat([]byte("A"), 4096)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var p Packet
		p.New(2010)
		p.WriteString("1234")
		p.WriteString("listener-1")
		p.WriteBytes(payload)
		if p.Size == 0 {
			b.Fatal("unexpected size")
		}
	}
}

func BenchmarkPacketGetBytesSmall(b *testing.B) {
	p := benchSmallPacket()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(p.GetBytes()) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkPacketGetBytesLarge(b *testing.B) {
	p := benchLargePacket()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(p.GetBytes()) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkPacketFillSmall(b *testing.B) {
	p := benchSmallPacket()
	wire := p.GetBytes()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var dst Packet
		dst.Fill(wire)
		if dst.OpCode != 1013 {
			b.Fatal("bad opcode")
		}
	}
}

func BenchmarkPacketFillLarge(b *testing.B) {
	p := benchLargePacket()
	wire := p.GetBytes()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var dst Packet
		dst.Fill(wire)
		if dst.OpCode != 2010 {
			b.Fatal("bad opcode")
		}
	}
}

func BenchmarkPacketReadSmall(b *testing.B) {
	var src Packet
	src.New(1013)
	src.WriteByte(1)
	src.WriteShort(443)
	src.WriteInteger(8080)
	src.WriteString("127.0.0.1")
	wire := src.GetBytes()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var dst Packet
		dst.Fill(wire)
		_, _ = dst.ReadByte()
		_, _ = dst.ReadShort()
		_, _ = dst.ReadInteger()
		if s, err := dst.ReadString(); err != nil || len(s) == 0 {
			b.Fatal(err)
		}
	}
}

func BenchmarkPacketReadLarge(b *testing.B) {
	p := benchLargePacket()
	wire := p.GetBytes()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var dst Packet
		dst.Fill(wire)
		_, _ = dst.ReadString()
		_, _ = dst.ReadString()
		if data, err := dst.ReadBytes(); err != nil || len(data) != 4096 {
			b.Fatal(err)
		}
	}
}

func BenchmarkPacketRoundTrip(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var tx Packet
		tx.New(1013)
		tx.WriteByte(1)
		tx.WriteString("conn-uid-123456")
		tx.WriteString("127.0.0.1")
		tx.WriteInteger(443)
		tx.WriteString("localhost")
		tx.WriteInteger(8080)
		tx.WriteInteger(32768)

		var rx Packet
		rx.Fill(tx.GetBytes())
		_, _ = rx.ReadByte()
		_, _ = rx.ReadString()
		_, _ = rx.ReadString()
		_, _ = rx.ReadInteger()
		_, _ = rx.ReadString()
		_, _ = rx.ReadInteger()
		if v, err := rx.ReadInteger(); err != nil || v != 32768 {
			b.Fatal(err)
		}
	}
}
