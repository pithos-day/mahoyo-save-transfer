package ios

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
)

// Record はセーブ (save00000.dat, savesys.dat など) の 1 項目。
//
//	u64 BE type, u64 BE n, u64 BE size, 名前 (NUL 終端), 値 (size バイト)
//
// type 1 は 8 バイトの整数、2 は文字列 (NUL 終端)、3 はバイナリ。
type Record struct {
	Type  uint64
	N     uint64
	Name  string
	Value []byte
}

// DB はセーブ 1 ファイル分の項目。
type DB struct {
	Records []Record
	byName  map[string]int
}

// ParseDB はセーブ 1 ファイルを読む。
func ParseDB(b []byte) (*DB, error) {
	d := &DB{byName: map[string]int{}}
	p := 0
	for p < len(b) {
		if p+24 > len(b) {
			return nil, errors.New("項目ヘッダが途中で切れている")
		}
		var r Record
		r.Type = binary.BigEndian.Uint64(b[p:])
		r.N = binary.BigEndian.Uint64(b[p+8:])
		size := binary.BigEndian.Uint64(b[p+16:])
		p += 24
		e := bytes.IndexByte(b[p:], 0)
		if e < 0 {
			return nil, errors.New("項目名が終端していない")
		}
		r.Name = string(b[p : p+e])
		p += e + 1
		if uint64(len(b)-p) < size {
			return nil, fmt.Errorf("%s: 値が途中で切れている", r.Name)
		}
		r.Value = b[p : p+int(size)]
		p += int(size)
		d.byName[r.Name] = len(d.Records)
		d.Records = append(d.Records, r)
	}
	return d, nil
}

// Get は名前で項目を探す。
func (d *DB) Get(name string) (Record, bool) {
	i, ok := d.byName[name]
	if !ok {
		return Record{}, false
	}
	return d.Records[i], true
}

// Int は type 1 の値を返す。
func (r Record) Int() int64 {
	if len(r.Value) != 8 {
		return 0
	}
	return int64(binary.BigEndian.Uint64(r.Value))
}

// String は type 2 の値を返す。
func (r Record) String() string {
	return string(bytes.TrimRight(r.Value, "\x00"))
}

// SysState は savesys の sys_krkr_string（吉里吉里の JSON）。
type SysState struct {
	Already     []map[string]bool `json:"kag_already"`
	PictureFlag []map[string]bool `json:"kag_pictureflag"`
}

// Sys は savesys.dat の sys_krkr_string を読む。
func (d *DB) Sys() (*SysState, error) {
	r, ok := d.Get("sys_krkr_string")
	if !ok {
		return nil, errors.New("sys_krkr_string がない（savesys.dat ではない？）")
	}
	var s SysState
	if err := json.Unmarshal([]byte(r.String()), &s); err != nil {
		return nil, fmt.Errorf("sys_krkr_string: %w", err)
	}
	return &s, nil
}

// ReadScripts は既読のスクリプト名 (例 "1-0.ks") を返す。
func (s *SysState) ReadScripts() map[string]bool {
	out := map[string]bool{}
	for _, e := range s.Already {
		for k := range e {
			if len(k) > 3 && k[len(k)-3:] == ".ks" {
				out[k] = true
			}
		}
	}
	return out
}
