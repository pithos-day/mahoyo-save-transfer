// Package gdb は Steam 版のシステムセーブ Witch.gdb を読み書きする。
//
// Witch.gdb は SDC 符号化されていて、展開すると次の形になる。
//
//	[0x80] ヘッダ ("WitchProject_03" …)。+0x24 から u32×9 で、4 つのセクションの
//	       (0x80 起点のオフセット, サイズ) と合計サイズが入る。中身を変えたら必ず更新する
//	       （古いままだとゲームが起動時に止まる）。
//	セクション 0: 既読。u32 件数、各スクリプトについて 名前\0, u32 ビット数, u32 バイト数, ビットマップ
//	セクション 1: A 領域。u32 256 + u32×256（システム変数）
//	セクション 2: B 領域。u32 2048 + 256 バイトのビット列（0〜: 章クリア、256+n: BGM n の開放）
//	セクション 3: CG。u32 件数 + "img####.mzp\0" の並び
//	残り:        設定など
package gdb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/pithos-day/mahoyo-save-transfer/internal/sdc"
)

const (
	headerSize = 0x80
	NumVars    = 256
	NumFlags   = 2048
	// BGMFlagBase は B 領域で BGM 開放フラグが始まる位置。
	BGMFlagBase = 256
)

// ReadMap はスクリプト 1 本の既読ビットマップ。
type ReadMap struct {
	Name string // 例 "1_0.chs"
	Bits uint32
	Map  []byte
}

// Set は先頭から n ビットを既読にする。
func (r *ReadMap) Set(n int) {
	for i := 0; i < n; i++ {
		r.Map[i>>3] |= 1 << (i & 7)
	}
}

// Count は既読ビットの数を返す。
func (r *ReadMap) Count() int {
	c := 0
	for _, b := range r.Map {
		for ; b != 0; b &= b - 1 {
			c++
		}
	}
	return c
}

// File は展開した Witch.gdb。
type File struct {
	Header []byte
	Read   []*ReadMap
	Vars   [NumVars]uint32
	Flags  [NumFlags / 8]byte
	CGs    []string
	Tail   []byte
}

// Decode は SDC 符号化された Witch.gdb を読む。
func Decode(b []byte) (*File, error) {
	g, err := sdc.Decode(b)
	if err != nil {
		return nil, err
	}
	return Parse(g)
}

// Parse は展開済みの Witch.gdb を読む。
func Parse(g []byte) (*File, error) {
	if len(g) < headerSize || !bytes.HasPrefix(g, []byte("WitchProject_")) {
		return nil, errors.New("Witch.gdb ではない")
	}
	var h [9]uint32
	for i := range h {
		h[i] = binary.LittleEndian.Uint32(g[0x24+4*i:])
	}
	if int(h[8])+headerSize > len(g) {
		return nil, errors.New("セクションが範囲外")
	}
	sec := func(i int) []byte {
		return g[headerSize+int(h[2*i]) : headerSize+int(h[2*i])+int(h[2*i+1])]
	}
	f := &File{Header: append([]byte{}, g[:headerSize]...), Tail: append([]byte{}, g[headerSize+int(h[8]):]...)}

	s := sec(0)
	n := binary.LittleEndian.Uint32(s)
	p := 4
	for i := uint32(0); i < n; i++ {
		e := bytes.IndexByte(s[p:], 0)
		if e < 0 || p+e+9 > len(s) {
			return nil, errors.New("既読セクションが壊れている")
		}
		r := &ReadMap{Name: string(s[p : p+e])}
		p += e + 1
		r.Bits = binary.LittleEndian.Uint32(s[p:])
		nb := int(binary.LittleEndian.Uint32(s[p+4:]))
		p += 8
		if p+nb > len(s) {
			return nil, errors.New("既読セクションが壊れている")
		}
		r.Map = append([]byte{}, s[p:p+nb]...)
		p += nb
		f.Read = append(f.Read, r)
	}

	a := sec(1)
	if len(a) != 4+4*NumVars || binary.LittleEndian.Uint32(a) != NumVars {
		return nil, errors.New("A 領域の形式が違う")
	}
	for i := range f.Vars {
		f.Vars[i] = binary.LittleEndian.Uint32(a[4+4*i:])
	}
	fl := sec(2)
	if len(fl) != 4+NumFlags/8 || binary.LittleEndian.Uint32(fl) != NumFlags {
		return nil, errors.New("B 領域の形式が違う")
	}
	copy(f.Flags[:], fl[4:])

	c := sec(3)
	cn := int(binary.LittleEndian.Uint32(c))
	parts := bytes.Split(c[4:], []byte{0})
	if len(parts) < cn {
		return nil, errors.New("CG セクションが壊れている")
	}
	for _, x := range parts[:cn] {
		f.CGs = append(f.CGs, string(x))
	}
	return f, nil
}

// Bytes は展開済みの形に戻す（ヘッダのセクション位置も更新する）。
func (f *File) Bytes() []byte {
	var s0 []byte
	s0 = binary.LittleEndian.AppendUint32(s0, uint32(len(f.Read)))
	for _, r := range f.Read {
		s0 = append(append(s0, r.Name...), 0)
		s0 = binary.LittleEndian.AppendUint32(s0, r.Bits)
		s0 = binary.LittleEndian.AppendUint32(s0, uint32(len(r.Map)))
		s0 = append(s0, r.Map...)
	}
	s1 := binary.LittleEndian.AppendUint32(nil, NumVars)
	for _, v := range f.Vars {
		s1 = binary.LittleEndian.AppendUint32(s1, v)
	}
	s2 := append(binary.LittleEndian.AppendUint32(nil, NumFlags), f.Flags[:]...)
	s3 := binary.LittleEndian.AppendUint32(nil, uint32(len(f.CGs)))
	for _, c := range f.CGs {
		s3 = append(append(s3, c...), 0)
	}
	h := append([]byte{}, f.Header...)
	pos := 0
	for i, s := range [][]byte{s0, s1, s2, s3} {
		binary.LittleEndian.PutUint32(h[0x24+8*i:], uint32(pos))
		binary.LittleEndian.PutUint32(h[0x28+8*i:], uint32(len(s)))
		pos += len(s)
	}
	binary.LittleEndian.PutUint32(h[0x44:], uint32(pos))
	out := append(h, s0...)
	out = append(append(append(out, s1...), s2...), s3...)
	return append(out, f.Tail...)
}

// Encode は SDC 符号化した Witch.gdb を返す。
func (f *File) Encode() []byte { return sdc.Encode(f.Bytes()) }

// ReadMapFor は名前で既読ビットマップを探す。なければ bits ビットで追加する。
func (f *File) ReadMapFor(name string, bits int) (*ReadMap, error) {
	for _, r := range f.Read {
		if r.Name == name {
			if int(r.Bits) != bits {
				return nil, fmt.Errorf("%s: ビット数が違う (%d != %d)。ゲームのバージョンが違う？", name, r.Bits, bits)
			}
			return r, nil
		}
	}
	r := &ReadMap{Name: name, Bits: uint32(bits), Map: make([]byte, (bits+7)/8)}
	f.Read = append(f.Read, r)
	return r, nil
}

// Flag は B 領域のビット n を返す。
func (f *File) Flag(n int) bool { return f.Flags[n/8]>>(n%8)&1 == 1 }

// SetFlag は B 領域のビット n を立てる。
func (f *File) SetFlag(n int) { f.Flags[n/8] |= 1 << (n % 8) }

// AddCG は CG 一覧になければ追加し、追加したかどうかを返す。
func (f *File) AddCG(name string) bool {
	for _, c := range f.CGs {
		if c == name {
			return false
		}
	}
	f.CGs = append(f.CGs, name)
	return true
}
