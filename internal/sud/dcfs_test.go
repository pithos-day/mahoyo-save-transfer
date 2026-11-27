package sud

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestDCFSRoundTrip(t *testing.T) {
	a := bytes.Repeat([]byte("abcdefgh"), 20)
	b := append([]byte{}, a...)
	b[3], b[50] = 'X', 'Y'
	c := append(append([]byte{}, b[:100]...), []byte("longer tail.....................................................................")...)
	frames := [][]byte{a, b, c, c}
	got, err := DecodeDCFS(EncodeDCFS(frames))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, frames) {
		t.Error("一致しない")
	}
}

func TestDecodeFrame(t *testing.T) {
	// 0 を 3 個, "hi", 0 を 2 個, 残りは末尾の 0 埋め
	body := []byte{10, 3, 2, 'h', 'i', 2}
	f := binary.LittleEndian.AppendUint32(nil, 1)
	f = binary.LittleEndian.AppendUint32(f, 10)
	f = binary.LittleEndian.AppendUint32(f, uint32(len(body)))
	f = append(f, body...)
	got, err := DecodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0, 0, 0, 'h', 'i', 0, 0, 0, 0, 0}; !bytes.Equal(got, want) {
		t.Errorf("%v", got)
	}
}
