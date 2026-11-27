package chs

import (
	"encoding/binary"
	"reflect"
	"testing"
)

// build はテスト用のスクリプトを組み立てる。strs の文字列はコードの後ろに置く。
func build(code func(str func(string) uint32) []uint32, strs []string) []byte {
	hdr := make([]byte, Base)
	copy(hdr, Magic)
	// 文字列の位置を先に決めるため、コード長を 2 回目で確定させる
	var words []uint32
	for pass := 0; pass < 2; pass++ {
		off := map[string]uint32{}
		pos := uint32(4 * len(words))
		var tbl []byte
		for _, s := range strs {
			off[s] = pos + uint32(len(tbl))
			tbl = append(append(tbl, s...), 0)
		}
		words = code(func(s string) uint32 { return off[s] })
		if pass == 1 {
			b := hdr
			for _, w := range words {
				b = binary.LittleEndian.AppendUint32(b, w)
			}
			return append(b, tbl...)
		}
	}
	return nil
}

func TestEffects(t *testing.T) {
	strs := []string{"x.hss", "eq", "$000123", "img0408", "NEXT"}
	b := build(func(s func(string) uint32) []uint32 {
		m := func(line uint32) []uint32 { return []uint32{opMarker, s("x.hss"), line} }
		var w []uint32
		w = append(w, m(1)...)
		w = append(w, 0, 1, 3, s("eq"), 0, 0x11, 0, ScopeSystem, OpSetVar)
		w = append(w, m(2)...)
		w = append(w, 0, 7, 3, s("img0408"), 0x240)
		w = append(w, m(3)...)
		w = append(w, 3, s("$000123"), 0x140)
		w = append(w, m(4)...)
		w = append(w, 0, 100, 0, 27, OpBGM)
		w = append(w, m(5)...)
		w = append(w, 0, 4, OpChapter)
		w = append(w, m(6)...)
		w = append(w, opJump, 3, s("NEXT"), opJumpEnd)
		return w
	}, strs)
	sc, err := Parse("x.chs", b)
	if err != nil {
		t.Fatal(err)
	}
	e := sc.Effects(0)
	want := Effects{Chapters: []uint32{4}, BGM: []uint32{27}, SysVars: map[uint32]uint32{0x11: 1}, Images: []string{"img0408.mzp"}}
	if !reflect.DeepEqual(e, want) {
		t.Errorf("Effects = %+v", e)
	}
	pos, err := sc.TextPos(123)
	if err != nil {
		t.Fatal(err)
	}
	if lim := sc.Effects(pos); len(lim.Chapters) != 0 || len(lim.BGM) != 0 || len(lim.SysVars) != 1 {
		t.Errorf("途中まで: %+v", lim)
	}
	if j := sc.Jumps(); !reflect.DeepEqual(j, []string{"NEXT"}) {
		t.Errorf("Jumps = %v", j)
	}
}

func TestNormalizeText(t *testing.T) {
	pc := "　草十郎はむう、と眉間に<皺|しわ>を寄せる。"
	ios := "　草十郎はむう、と眉間に<fzrubyC \"しわ\">皺</fzrubyC>を寄\nせる。"
	if NormalizeText(pc) != NormalizeText(ios) {
		t.Errorf("%q != %q", NormalizeText(pc), NormalizeText(ios))
	}
}
