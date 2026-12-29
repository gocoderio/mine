package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/bits"
	"time"
)

type Header struct {
	Version    uint32
	PrevBlock  [32]byte // internal byte order
	MerkleRoot [32]byte // internal byte order
	Time       uint32
	Bits       uint32
	Nonce      uint32
}

// 80-byte serialization exactly as Bitcoin hashes it
func (h *Header) Bytes() []byte {
	b := make([]byte, 80)
	binary.LittleEndian.PutUint32(b[0:], h.Version)
	copy(b[4:], h.PrevBlock[:])
	copy(b[36:], h.MerkleRoot[:])
	binary.LittleEndian.PutUint32(b[68:], h.Time)
	binary.LittleEndian.PutUint32(b[72:], h.Bits)
	binary.LittleEndian.PutUint32(b[76:], h.Nonce)
	return b
}

func dsha(b []byte) [32]byte { a := sha256.Sum256(b); return sha256.Sum256(a[:]) }

func reverse(b []byte) []byte {
	r := make([]byte, len(b))
	for i := range b {
		r[i] = b[len(b)-1-i]
	}
	return r
}

// Block hashes are displayed byte-reversed
func display(h [32]byte) string { return hex.EncodeToString(reverse(h[:])) }

func fromDisplay(s string) (out [32]byte) {
	b, _ := hex.DecodeString(s)
	copy(out[:], reverse(b))
	return
}

// "bits" is a compact float: 1 byte exponent, 3 bytes mantissa
func target(bitsField uint32) *big.Int {
	exp := bitsField >> 24
	mant := big.NewInt(int64(bitsField & 0xffffff))
	if exp < 3 { // small exponents drop low mantissa bytes
		return mant.Rsh(mant, uint(8*(3-exp)))
	}
	return mant.Lsh(mant, uint(8*(exp-3)))
}

func leadingZeroBits(h [32]byte) int {
	n := 0
	for i := 31; i >= 0; i-- { // most significant byte is last
		if h[i] == 0 {
			n += 8
			continue
		}
		return n + bits.LeadingZeros8(h[i])
	}
	return n
}

func main() {
	g := Header{
		Version:    1,
		MerkleRoot: fromDisplay("4a5e1e4baab89f3a32518a88c31bc87f618f76673e2cc77ab2127b7afdeda33b"),
		Time:       1231006505,
		Bits:       0x1d00ffff,
		Nonce:      2083236893,
	}
	hash := dsha(g.Bytes())
	t := target(g.Bits)
	hv := new(big.Int).SetBytes(reverse(hash[:]))

	fmt.Println("=== Bitcoin genesis block ===")
	fmt.Println("mined at   :", time.Unix(int64(g.Time), 0).UTC().Format(time.RFC1123))
	fmt.Println("header hex :", hex.EncodeToString(g.Bytes()))
	fmt.Println("block hash :", display(hash))
	fmt.Printf("target     : %064x\n", t)
	fmt.Println("hash<target:", hv.Cmp(t) < 0, "  leading zero bits:", leadingZeroBits(hash))
	fmt.Println("matches the known genesis hash:",
		display(hash) == "000000000019d6689c085ae165831e934ff763ae46a2a6c172b3f1b60a8ce26f")

	// Expected work: Satoshi needed ~2^32 hashes on average at difficulty 1
	fmt.Printf("expected hashes at difficulty 1: ~%.2e\n\n", float64(uint64(1)<<32))

	// Now mine our own block on top of genesis, at a toy difficulty
	const want = 20
	b := Header{
		Version:    1,
		PrevBlock:  hash,
		MerkleRoot: dsha([]byte("hello from GoCoder")),
		Time:       uint32(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC).Unix()),
		Bits:       0x1f0fffff,
	}
	fmt.Printf("=== Mining a toy block (need %d leading zero bits) ===\n", want)
	start := time.Now()
	buf := b.Bytes()
	var tries uint64
	for nonce := uint32(0); ; nonce++ {
		binary.LittleEndian.PutUint32(buf[76:], nonce)
		tries++
		h := dsha(buf)
		if leadingZeroBits(h) >= want {
			el := time.Since(start)
			fmt.Println("found nonce:", nonce)
			fmt.Println("block hash :", display(h))
			fmt.Printf("tries      : %d in %v (%.0f hashes/s)\n", tries, el.Round(time.Millisecond), float64(tries)/el.Seconds())
			fmt.Printf("at this speed, one real genesis-difficulty block would take ~%.1f hours\n",
				float64(uint64(1)<<32)/(float64(tries)/el.Seconds())/3600)
			break
		}
	}
}
