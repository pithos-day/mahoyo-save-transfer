package sdc

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	cases := [][]byte{
		{},
		[]byte("a"),
		bytes.Repeat([]byte("WitchProject_03"), 300),
		make([]byte, 5000),
	}
	noise := make([]byte, 3000)
	for i := range noise {
		noise[i] = byte(r.IntN(4))
	}
	cases = append(cases, noise)
	for i, c := range cases {
		got, err := Decode(Encode(c))
		if err != nil {
			t.Fatalf("%d: %v", i, err)
		}
		if !bytes.Equal(got, c) {
			t.Errorf("%d: 一致しない", i)
		}
	}
}

func TestChecksum(t *testing.T) {
	b := Encode([]byte("hello hello hello"))
	b[len(b)-1]++
	if _, err := Decode(b); err == nil {
		t.Error("壊れたデータを受け付けた")
	}
}
