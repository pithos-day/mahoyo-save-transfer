package gdb

import (
	"reflect"
	"testing"
)

func sample() *File {
	h := make([]byte, headerSize)
	copy(h, "WitchProject_03")
	f := &File{Header: h, Tail: []byte{1, 2, 3}}
	f.Read = []*ReadMap{{Name: "1_0.chs", Bits: 10, Map: []byte{0xff, 0x01}}}
	f.Vars[0x11] = 1
	f.SetFlag(4)
	f.SetFlag(BGMFlagBase + 20)
	f.CGs = []string{"img0408.mzp"}
	return f
}

func TestRoundTrip(t *testing.T) {
	f := sample()
	g, err := Decode(f.Encode())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.Read, f.Read) || g.Vars != f.Vars || g.Flags != f.Flags ||
		!reflect.DeepEqual(g.CGs, f.CGs) || !reflect.DeepEqual(g.Tail, f.Tail) {
		t.Errorf("一致しない: %+v", g)
	}
	if !g.Flag(4) || !g.Flag(BGMFlagBase+20) || g.Flag(5) {
		t.Error("フラグ")
	}
}

func TestReadMapFor(t *testing.T) {
	f := sample()
	if _, err := f.ReadMapFor("1_0.chs", 11); err == nil {
		t.Error("ビット数の違いを見逃した")
	}
	r, err := f.ReadMapFor("1_1.chs", 9)
	if err != nil || len(r.Map) != 2 || len(f.Read) != 2 {
		t.Fatalf("追加 %v %v", r, err)
	}
	r.Set(9)
	if r.Count() != 9 {
		t.Errorf("Count = %d", r.Count())
	}
}

func TestPCScriptName(t *testing.T) {
	for in, want := range map[string]string{"1-0.ks": "1_0", "1.5-2.ks": "1dot5_2", "5a-10.ks": "5a_10"} {
		if got := PCScriptName(in); got != want {
			t.Errorf("%s -> %s", in, got)
		}
	}
}
