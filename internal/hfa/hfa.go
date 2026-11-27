// Package hfa は Steam 版のアーカイブ (data*.hfa, "HUNEXGGEFA10") を読む。
//
//	[12] "HUNEXGGEFA10", u32 件数
//	件数 × 0x80 バイトのエントリ: 名前 [0x60], u32 オフセット, u32 サイズ, 予約 [0x18]
//	データ本体（オフセットは 16 + 0x80*件数 からの相対）
package hfa

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// Entry はアーカイブ内の 1 ファイル。Offset はファイル先頭からの絶対位置。
type Entry struct {
	Name   string
	Offset int64
	Size   int64
}

// Archive は開いたアーカイブ。
type Archive struct {
	f       *os.File
	Entries []Entry
}

// Open はアーカイブを開いて目次を読む。
func Open(path string) (*Archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	a, err := read(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return a, nil
}

func read(f *os.File) (*Archive, error) {
	h := make([]byte, 16)
	if _, err := io.ReadFull(f, h); err != nil {
		return nil, err
	}
	if !bytes.Equal(h[:12], []byte("HUNEXGGEFA10")) {
		return nil, errors.New("HUNEXGGEFA10 ではない")
	}
	n := binary.LittleEndian.Uint32(h[12:])
	t := make([]byte, 0x80*int64(n))
	if _, err := io.ReadFull(f, t); err != nil {
		return nil, err
	}
	base := int64(16 + 0x80*int64(n))
	a := &Archive{f: f}
	for i := 0; i < int(n); i++ {
		e := t[0x80*i : 0x80*i+0x80]
		a.Entries = append(a.Entries, Entry{
			Name:   string(bytes.TrimRight(e[:0x60], "\x00")),
			Offset: base + int64(binary.LittleEndian.Uint32(e[0x60:])),
			Size:   int64(binary.LittleEndian.Uint32(e[0x64:])),
		})
	}
	return a, nil
}

// Close はアーカイブを閉じる。
func (a *Archive) Close() error { return a.f.Close() }

// Read はエントリの中身をそのまま読む（多くは LenZu 圧縮されている）。
func (a *Archive) Read(e Entry) ([]byte, error) {
	b := make([]byte, e.Size)
	_, err := a.f.ReadAt(b, e.Offset)
	return b, err
}

// Find は名前でエントリを探す。
func (a *Archive) Find(name string) (Entry, bool) {
	for _, e := range a.Entries {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}
