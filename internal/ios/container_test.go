package ios

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"testing"
)

// buildContainer は ReadContainer の逆操作でテスト用のコンテナを作る。
func buildContainer(t *testing.T, ents []Entry) []byte {
	t.Helper()
	chain := func(p []byte) []byte {
		out := make([]byte, len(p))
		for i := range p {
			if i == 0 {
				out[i] = p[i]
			} else {
				out[i] = p[i] ^ out[i-1]
			}
		}
		return out
	}
	toc := make([]byte, tocSize)
	binary.BigEndian.PutUint64(toc, uint64(len(ents)))
	var body []byte
	off := 16 + tocSize
	for i, e := range ents {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		w.Write(e.Data)
		w.Close()
		k := md5.Sum([]byte(e.Name))
		p := z.Bytes()
		for j := range p {
			p[j] ^= k[j&15] ^ byte(j)
		}
		blob := binary.BigEndian.AppendUint64(nil, uint64(len(e.Data)))
		blob = append(blob, chain(p)...)
		ent := toc[8+32*i:]
		copy(ent, e.Name)
		binary.BigEndian.PutUint64(ent[16:], uint64(off+len(body)))
		binary.BigEndian.PutUint64(ent[24:], uint64(len(blob)))
		body = append(body, blob...)
	}
	h := chain(toc)
	for i := range h {
		h[i] ^= tocKey[i%32]
		if i%2 == 0 {
			h[i] ^= byte(i & 0xE0)
		}
	}
	rest := append(h, body...)
	sum := md5.Sum(rest)
	return append(sum[:], rest...)
}

func TestReadContainer(t *testing.T) {
	want := []Entry{{"savesys.dat", []byte("hello")}, {"save00000.dat", bytes.Repeat([]byte("ab"), 1000)}}
	got, err := ReadContainer(buildContainer(t, want))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("件数 %d", len(got))
	}
	for i := range want {
		if got[i].Name != want[i].Name || !bytes.Equal(got[i].Data, want[i].Data) {
			t.Errorf("%d: %q", i, got[i].Name)
		}
	}
}

func TestParseDB(t *testing.T) {
	var b []byte
	add := func(typ uint64, name string, v []byte) {
		b = binary.BigEndian.AppendUint64(b, typ)
		b = binary.BigEndian.AppendUint64(b, 1)
		b = binary.BigEndian.AppendUint64(b, uint64(len(v)))
		b = append(append(b, name...), 0)
		b = append(b, v...)
	}
	add(1, "sys_tutorial", binary.BigEndian.AppendUint64(nil, 3))
	add(2, "sys_krkr_string", []byte(`{"kag_already":[{"1-0.ks":true},{"1-0.ks-page0":true}]}`+"\x00"))
	d, err := ParseDB(b)
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := d.Get("sys_tutorial"); r.Int() != 3 {
		t.Errorf("sys_tutorial = %d", r.Int())
	}
	s, err := d.Sys()
	if err != nil {
		t.Fatal(err)
	}
	if rs := s.ReadScripts(); len(rs) != 1 || !rs["1-0.ks"] {
		t.Errorf("ReadScripts = %v", rs)
	}
}
