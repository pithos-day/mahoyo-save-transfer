// Package sud は Steam 版のセーブスロット (UserData/WitchOnTheHolyNight###.sud) を読む。
//
//	0x000 u32 0x00010000
//	0x004 u16×8 年, 月, 曜日 (0=日), 日, 時, 分, 秒, ミリ秒（UTC）
//	0x014 u32   状態フレームの raw[0x1107c]
//	0x018 [256] 表示中のテキスト "$NNNNNN"（script_text_*.ctd の行番号）
//	0x118 u32   raw[0x12164]
//	0x11c [128] スクリプト名 (例 "1_5.chs")
//	0x19c u32   スクリプト内の位置 (= raw[0x1010])
//	0x1a0 u32   スクリプト番号 (data01100.hfa の並び順 + 1)
//	0x1a4 i32   ページ (= raw[0x121a8])
//	0x200       248×140 BGR サムネイル + 4 バイト
//	0x198e4     SDC(DCFS(フレーム列))。フレームは 1 テキストごとの巻き戻し履歴で、最後の 2 つがセーブ時点
//	以降        u32 n、n>0 なら SDC(DCFS(章頭スナップショット))、最後に 512 バイト
//
// 履歴フレームはテキスト命令の実行直前、セーブ時点のフレームは表示し終えたクリック待ちの状態。
// iOS のセーブから .sud を作る試みは、ロード時にエラーになり完成していない。
package sud

import (
	"bytes"
	"encoding/binary"
	"errors"
	"time"

	"github.com/pithos-day/mahoyo-save-transfer/internal/sdc"
)

const (
	ThumbOffset = 0x200
	ThumbWidth  = 248
	ThumbHeight = 140
	StateOffset = 0x198E4
)

// Save は読み込んだセーブスロット。
type Save struct {
	Time      time.Time
	Text      string // "$NNNNNN"
	Script    string
	Pos       uint32
	ScriptNo  uint32
	Page      int32
	Thumbnail []byte // BGR
	Frames    [][]byte
	Snapshots [][]byte
}

func cstr(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// Parse はセーブスロットを読む。フレームは DecodeFrame で展開できる。
func Parse(b []byte) (*Save, error) {
	if len(b) < StateOffset+32 || binary.LittleEndian.Uint32(b) != 0x00010000 {
		return nil, errors.New(".sud ではない")
	}
	u16 := func(i int) int { return int(binary.LittleEndian.Uint16(b[4+2*i:])) }
	s := &Save{
		Time:      time.Date(u16(0), time.Month(u16(1)), u16(3), u16(4), u16(5), u16(6), u16(7)*int(time.Millisecond), time.UTC),
		Text:      cstr(b[0x18:0x118]),
		Script:    cstr(b[0x11C:0x19C]),
		Pos:       binary.LittleEndian.Uint32(b[0x19C:]),
		ScriptNo:  binary.LittleEndian.Uint32(b[0x1A0:]),
		Page:      int32(binary.LittleEndian.Uint32(b[0x1A4:])),
		Thumbnail: b[ThumbOffset : ThumbOffset+ThumbWidth*ThumbHeight*3],
	}
	st, err := sdc.Decode(b[StateOffset:])
	if err != nil {
		return nil, err
	}
	if s.Frames, err = DecodeDCFS(st); err != nil {
		return nil, err
	}
	n, err := sdc.TotalSize(b[StateOffset:])
	if err != nil {
		return nil, err
	}
	p := StateOffset + n
	if p+4 <= len(b) && binary.LittleEndian.Uint32(b[p:]) != 0 {
		st, err := sdc.Decode(b[p+4:])
		if err != nil {
			return nil, err
		}
		if s.Snapshots, err = DecodeDCFS(st); err != nil {
			return nil, err
		}
	}
	return s, nil
}
