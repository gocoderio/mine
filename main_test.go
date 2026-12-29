package main

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"testing"
	"time"
)

const (
	genesisHash   = "000000000019d6689c085ae165831e934ff763ae46a2a6c172b3f1b60a8ce26f"
	genesisHeader = "0100000000000000000000000000000000000000000000000000000000000000" +
		"000000003ba3edfd7a7b12b27ac72c3e67768f617fc81bc3888a51323a9fb8aa" +
		"4b1e5e4a29ab5f49ffff001d1dac2b7c"
)

func genesis() Header {
	return Header{
		Version:    1,
		MerkleRoot: fromDisplay("4a5e1e4baab89f3a32518a88c31bc87f618f76673e2cc77ab2127b7afdeda33b"),
		Time:       1231006505,
		Bits:       0x1d00ffff,
		Nonce:      2083236893,
	}
}

func TestGenesisHeaderBytes(t *testing.T) {
	g := genesis()
	if got := hex.EncodeToString(g.Bytes()); got != genesisHeader {
		t.Errorf("header = %s, want %s", got, genesisHeader)
	}
}

func TestGenesisHash(t *testing.T) {
	g := genesis()
	h := dsha(g.Bytes())
	if got := display(h); got != genesisHash {
		t.Errorf("hash = %s, want %s", got, genesisHash)
	}
	if new(big.Int).SetBytes(reverse(h[:])).Cmp(target(g.Bits)) >= 0 {
		t.Error("genesis hash is not below its target")
	}

	g.Nonce++
	h = dsha(g.Bytes())
	if new(big.Int).SetBytes(reverse(h[:])).Cmp(target(g.Bits)) < 0 {
		t.Error("wrong nonce should not meet the target")
	}
}

// PrevBlock is all zeros in genesis, so check its placement with a block that sets it.
func TestToyBlock(t *testing.T) {
	b := Header{
		Version:    1,
		PrevBlock:  fromDisplay(genesisHash),
		MerkleRoot: dsha([]byte("hello from GoCoder")),
		Time:       uint32(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC).Unix()),
		Bits:       0x1f0fffff,
		Nonce:      1491585,
	}
	prev := fromDisplay(genesisHash)
	if !bytes.Equal(b.Bytes()[4:36], prev[:]) {
		t.Error("PrevBlock is not at bytes 4-36")
	}
	h := dsha(b.Bytes())
	const want = "00000570eb236df36abdbb51cee64db7910d0ce8530c0d79b4e90c4ad6fc2f42"
	if got := display(h); got != want {
		t.Errorf("hash = %s, want %s", got, want)
	}
	if n := leadingZeroBits(h); n != 21 {
		t.Errorf("leading zero bits = %d, want 21", n)
	}
}

func TestReverse(t *testing.T) {
	in := []byte{1, 2, 3}
	if got := reverse(in); !bytes.Equal(got, []byte{3, 2, 1}) {
		t.Errorf("reverse = %v", got)
	}
	if !bytes.Equal(in, []byte{1, 2, 3}) {
		t.Error("reverse modified its input")
	}
}

func TestDisplayRoundTrip(t *testing.T) {
	h := fromDisplay(genesisHash)
	if h[0] != 0x6f || h[31] != 0 {
		t.Errorf("fromDisplay did not reverse the bytes: %x", h)
	}
	if got := display(h); got != genesisHash {
		t.Errorf("round trip = %s, want %s", got, genesisHash)
	}
}

func TestTarget(t *testing.T) {
	tests := []struct {
		bits uint32
		want string // hex
	}{
		{0x00123456, "0"},
		{0x01123456, "12"},
		{0x02123456, "1234"},
		{0x03123456, "123456"},
		{0x04123456, "12345600"},
		{0x1d00ffff, "ffff0000000000000000000000000000000000000000000000000000"},
		{0x1b0404cb, "404cb000000000000000000000000000000000000000000000000"},
	}
	for _, tt := range tests {
		if got := target(tt.bits).Text(16); got != tt.want {
			t.Errorf("target(%#08x) = %s, want %s", tt.bits, got, tt.want)
		}
	}
}

func TestLeadingZeroBits(t *testing.T) {
	tests := []struct {
		name  string
		index int
		value byte
		want  int
	}{
		{"all zero", 0, 0x00, 256},
		{"top bit set", 31, 0x80, 0},
		{"low bit of top byte", 31, 0x01, 7},
		{"second byte", 30, 0x80, 8},
		{"lowest bit", 0, 0x01, 255},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var h [32]byte
			h[tt.index] = tt.value
			if got := leadingZeroBits(h); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func BenchmarkDsha(b *testing.B) {
	g := genesis()
	buf := g.Bytes()
	for i := 0; i < b.N; i++ {
		dsha(buf)
	}
}
