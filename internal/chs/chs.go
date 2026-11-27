// Package chs は Steam 版のスクリプト ("HunexCompiledScriptVer1.00", *.chs) を読む。
//
// ファイル先頭 0x30 バイトがヘッダで、その後ろは u32 の列。
// 命令は「(type, value) の引数ペアの並び + opcode」で、各命令の前に
// 行マーカー 0x7f, <ソースファイル名の文字列>, <行番号> が入る。
// type 0 は整数、type 3 は文字列（value は 0x30 起点のバイトオフセット）。
//
// 分かっている opcode:
//
//	0x128 (0,n)                           章クリアフラグ n を立てる（Witch.gdb の B 領域ビット n）
//	0x180 (..., 0,n)                      BGM n を再生する（B 領域ビット 256+n が BGM 開放）
//	0xe9  (0,値, 3,"eq", 0,変数, 0,scope) 変数への代入。scope=1 はシステム変数（A 領域）
//	0xf6 3,"ラベル" 0xf3                  別スクリプトへジャンプ
//
// 既読ビットマップ（Witch.gdb）はコード領域 1 バイトにつき 1 ビットで、ビット i がファイル位置 0x30+i に当たる。
package chs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"regexp"
)

// Base はコード領域の開始位置。文字列オフセットもここが起点。
const Base = 0x30

// Magic はファイル先頭の識別子。
var Magic = []byte("HunexCompiledScriptVer1.00")

const (
	OpSetVar    = 0xE9
	OpChapter   = 0x128
	OpBGM       = 0x180
	opMarker    = 0x7F
	opJump      = 0xF6
	opJumpEnd   = 0xF3
	TypeInt     = 0
	TypeString  = 3
	ScopeSystem = 1
)

// Arg は命令の引数 1 つ。
type Arg struct{ Type, Value uint32 }

// Instr は命令 1 つ。Pos は行マーカーのファイル内バイト位置。
type Instr struct {
	Pos  int
	Line uint32
	Op   uint32
	Args []Arg
}

// Script は読み込んだスクリプト。
type Script struct {
	Name string
	Data []byte
	w    []uint32
	strs map[uint32]string
}

// Parse はスクリプトを読む。
func Parse(name string, b []byte) (*Script, error) {
	if !bytes.HasPrefix(b, Magic) || len(b) < Base {
		return nil, fmt.Errorf("%s: HunexCompiledScriptVer1.00 ではない", name)
	}
	s := &Script{Name: name, Data: b, strs: map[uint32]string{}}
	n := (len(b) - Base) / 4
	s.w = make([]uint32, n)
	for i := range s.w {
		s.w[i] = binary.LittleEndian.Uint32(b[Base+4*i:])
	}
	// NUL 終端の文字列を拾う（コード部分の偶然の並びも含まれるが、参照されなければ害はない）
	for i := 0; i < len(b); {
		if b[i] == 0 {
			i++
			continue
		}
		e := bytes.IndexByte(b[i:], 0)
		if e < 0 {
			break
		}
		if i >= Base {
			s.strs[uint32(i-Base)] = string(b[i : i+e])
		}
		i += e + 1
	}
	return s, nil
}

// String は文字列オフセットの文字列を返す。
func (s *Script) String(off uint32) (string, bool) {
	v, ok := s.strs[off]
	return v, ok
}

// Bits は既読ビットマップのビット数。
func (s *Script) Bits() int { return len(s.Data) - Base }

func (s *Script) isMarker(i int) bool {
	if s.w[i] != opMarker || i+2 >= len(s.w) {
		return false
	}
	src, ok := s.strs[s.w[i+1]]
	return ok && (hasSuffix(src, ".hss") || hasSuffix(src, ".h"))
}

func hasSuffix(s, suf string) bool { return len(s) >= len(suf) && s[len(s)-len(suf):] == suf }

// Instrs は命令を順に返す。
func (s *Script) Instrs() []Instr {
	var marks []int
	for i := range s.w {
		if s.isMarker(i) {
			marks = append(marks, i)
		}
	}
	var out []Instr
	for k, a := range marks {
		end := len(s.w)
		if k+1 < len(marks) {
			end = marks[k+1]
		}
		body := s.w[a+3 : end]
		if len(body)%2 != 1 {
			continue
		}
		in := Instr{Pos: Base + 4*a, Line: s.w[a+2], Op: body[len(body)-1]}
		for j := 0; j+1 < len(body); j += 2 {
			in.Args = append(in.Args, Arg{body[j], body[j+1]})
		}
		out = append(out, in)
	}
	return out
}

// TextPos はテキスト $NNNNNN を最初に参照する位置（ファイル内バイト位置）を返す。
func (s *Script) TextPos(id int) (int, error) {
	so := bytes.Index(s.Data, []byte(fmt.Sprintf("$%06d\x00", id)))
	if so < Base {
		return 0, fmt.Errorf("%s: $%06d がない", s.Name, id)
	}
	want := uint32(so - Base)
	for i, v := range s.w {
		if v == want {
			return Base + 4*i, nil
		}
	}
	return 0, fmt.Errorf("%s: $%06d を参照する命令がない", s.Name, id)
}

// Jumps はジャンプ先のラベル（スクリプト名の大文字）を返す。
func (s *Script) Jumps() []string {
	var out []string
	for i := 0; i+3 < len(s.w); i++ {
		if s.w[i] == opJump && s.w[i+1] == TypeString && s.w[i+3] == opJumpEnd {
			if v, ok := s.strs[s.w[i+2]]; ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// Effects は、スクリプトを実行したときに Witch.gdb に残る効果。
type Effects struct {
	Chapters []uint32          // 章クリアフラグ
	BGM      []uint32          // 再生した BGM 番号
	SysVars  map[uint32]uint32 // システム変数への定数代入（後勝ち）
	Images   []string          // 表示した CG (img####.mzp)
}

var imgRe = regexp.MustCompile(`^img\d{4}$`)

// Effects は limit（ファイル内バイト位置、0 なら最後まで）より前の命令の効果を集める。
func (s *Script) Effects(limit int) Effects {
	e := Effects{SysVars: map[uint32]uint32{}}
	for _, in := range s.Instrs() {
		if limit > 0 && in.Pos >= limit {
			break
		}
		a := in.Args
		switch {
		case in.Op == OpChapter && len(a) == 1 && a[0].Type == TypeInt:
			e.Chapters = append(e.Chapters, a[0].Value)
		case in.Op == OpBGM && len(a) > 0 && a[len(a)-1].Type == TypeInt:
			e.BGM = append(e.BGM, a[len(a)-1].Value)
		case in.Op == OpSetVar && len(a) == 4 && a[0].Type == TypeInt && a[2].Type == TypeInt &&
			a[3] == (Arg{TypeInt, ScopeSystem}):
			e.SysVars[a[2].Value] = a[0].Value
		}
		for _, x := range a {
			if x.Type == TypeString {
				if v, ok := s.strs[x.Value]; ok && imgRe.MatchString(v) {
					e.Images = append(e.Images, v+".mzp")
				}
			}
		}
	}
	return e
}
