// Package ios は iOS 版「魔法使いの夜」(com.aniplex.mahoyo) のセーブデータを読む。
//
// セーブは Documents 以下の udat.bin / udat_auto.bin にまとめて入っている。
//
//	[16]     残り全体の MD5
//	[0x1008] 目次（難読化済み）
//	[...]    データ本体
//
// 目次は 32 バイト鍵との XOR、偶数バイトへの (i & 0xE0) の XOR、直前バイトとの連鎖 XOR で隠されている。
// 復号後は u64 BE の件数に続き、32 バイトのエントリ（名前 16 + u64 BE オフセット + u64 BE サイズ）が並ぶ。
//
// 各データは u64 BE の展開後サイズと zlib 圧縮データで、zlib 部分は
// md5(ファイル名)[i&15] ^ (i&0xff) との XOR と連鎖 XOR でスクランブルされている。
// この方式は Fate/stay night REMASTERED（同じエンジン）の実行ファイルから調べた。
package ios

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const tocSize = 0x1008

var tocKey = [32]byte{
	0x55, 0x14, 0xa2, 0xde, 0x9a, 0x8e, 0xa6, 0x9e, 0x32, 0xfd, 0x5a, 0x3b, 0x08, 0xed, 0xda, 0x27,
	0x62, 0x33, 0x95, 0xf9, 0xad, 0xa9, 0x91, 0xb9, 0x05, 0xda, 0x6d, 0x1c, 0x3f, 0xca, 0xed, 0x00,
}

// Entry はコンテナ内の 1 ファイル。
type Entry struct {
	Name string
	Data []byte
}

// unchain は連鎖 XOR（c[i] ^= c[i-1]、元の値で）を外す。
func unchain(c []byte) []byte {
	out := make([]byte, len(c))
	for i := range c {
		if i == 0 {
			out[i] = c[i]
		} else {
			out[i] = c[i] ^ c[i-1]
		}
	}
	return out
}

func descramble(name string, c []byte) []byte {
	k := md5.Sum([]byte(name))
	p := unchain(c)
	for i := range p {
		p[i] ^= k[i&15] ^ byte(i)
	}
	return p
}

// ReadContainer は udat*.bin を展開する。
func ReadContainer(b []byte) ([]Entry, error) {
	if len(b) < 16+tocSize {
		return nil, errors.New("ファイルが短すぎる")
	}
	if sum := md5.Sum(b[16:]); !bytes.Equal(sum[:], b[:16]) {
		return nil, errors.New("MD5 が一致しない")
	}
	h := make([]byte, tocSize)
	for i, x := range b[16 : 16+tocSize] {
		v := x ^ tocKey[i%32]
		if i%2 == 0 {
			v ^= byte(i & 0xE0)
		}
		h[i] = v
	}
	t := unchain(h)
	n := binary.BigEndian.Uint64(t[:8])
	if 8+32*n > uint64(len(t)) {
		return nil, fmt.Errorf("目次の件数が不正: %d", n)
	}
	var out []Entry
	for e := uint64(0); e < n; e++ {
		ent := t[8+32*e : 40+32*e]
		name := string(bytes.TrimRight(ent[:16], "\x00"))
		off := binary.BigEndian.Uint64(ent[16:24])
		size := binary.BigEndian.Uint64(ent[24:32])
		if off+size > uint64(len(b)) || size < 8 {
			return nil, fmt.Errorf("%s: 範囲外", name)
		}
		blob := b[off : off+size]
		usz := binary.BigEndian.Uint64(blob[:8])
		zr, err := zlib.NewReader(bytes.NewReader(descramble(name, blob[8:])))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		data, err := io.ReadAll(zr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if uint64(len(data)) != usz {
			return nil, fmt.Errorf("%s: 展開後サイズが一致しない (%d != %d)", name, len(data), usz)
		}
		out = append(out, Entry{name, data})
	}
	return out, nil
}
