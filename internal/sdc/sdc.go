// Package sdc は Steam 版（WoH.exe）がセーブ類に使う "SDC FORMAT 1.00" を扱う。
//
//	[16] "SDC FORMAT 1.00\0"
//	u32 seed, u32 符号化後サイズ, u32 展開後サイズ, u16 和, u16 XOR（どちらも符号化後のバイト列に対して）
//	[...] 符号化後のバイト列
//
// 符号化後の各バイトは、平文 + 鍵ストリーム。鍵ストリームは m = s*0x15A4E35; k = (m>>16)&0xff; s = m+1。
// 平文は LZ 圧縮されている。
//
//	t & 0x80 != 0: 後方参照。長さ ((t>>3)&0xf)+2、距離 ((t&7)<<8 | 次のバイト)+2
//	それ以外:       リテラル。続く t+1 バイトをそのまま出す
package sdc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// Magic はファイル先頭の識別子。
var Magic = []byte("SDC FORMAT 1.00\x00")

const headerSize = 32

// DefaultSeed は Encode が使う鍵の初期値（ゲームはどの値でも読める）。
const DefaultSeed = 0x12345678

type keystream uint32

func (s *keystream) next() byte {
	m := uint32(*s) * 0x15A4E35
	*s = keystream(m + 1)
	return byte(m >> 16)
}

// Header は SDC のヘッダ。
type Header struct {
	Seed, EncodedSize, Size uint32
	Sum, Xor                uint16
}

// ReadHeader は先頭 32 バイトを読む。
func ReadHeader(b []byte) (Header, error) {
	if len(b) < headerSize || !bytes.Equal(b[:16], Magic) {
		return Header{}, errors.New("SDC FORMAT 1.00 ではない")
	}
	return Header{
		binary.LittleEndian.Uint32(b[16:]), binary.LittleEndian.Uint32(b[20:]), binary.LittleEndian.Uint32(b[24:]),
		binary.LittleEndian.Uint16(b[28:]), binary.LittleEndian.Uint16(b[30:]),
	}, nil
}

// TotalSize は、b の先頭にある SDC ブロック全体のバイト数を返す。
func TotalSize(b []byte) (int, error) {
	h, err := ReadHeader(b)
	if err != nil {
		return 0, err
	}
	return headerSize + int(h.EncodedSize), nil
}

// Decode は b の先頭にある SDC ブロックを展開する（後ろに続くデータは無視する）。
func Decode(b []byte) ([]byte, error) {
	h, err := ReadHeader(b)
	if err != nil {
		return nil, err
	}
	if uint64(len(b)) < headerSize+uint64(h.EncodedSize) {
		return nil, errors.New("データが途中で切れている")
	}
	body := b[headerSize : headerSize+h.EncodedSize]
	p := make([]byte, len(body))
	ks := keystream(h.Seed)
	var sum uint16
	var x byte
	for i, c := range body {
		p[i] = c - ks.next()
		sum += uint16(c)
		x ^= c
	}
	if sum != h.Sum || uint16(x) != h.Xor {
		return nil, errors.New("チェックサムが一致しない")
	}
	out := make([]byte, 0, h.Size)
	for i := 0; i < len(p); {
		t := p[i]
		if t&0x80 != 0 {
			if i+1 >= len(p) {
				return nil, errors.New("後方参照が途中で切れている")
			}
			n := int(t>>3&0xf) + 2
			off := int(t&7)<<8 | int(p[i+1])
			off += 2
			if off > len(out) {
				return nil, errors.New("後方参照が範囲外")
			}
			for k := 0; k < n; k++ {
				out = append(out, out[len(out)-off])
			}
			i += 2
		} else {
			end := i + 2 + int(t)
			if end > len(p) {
				return nil, errors.New("リテラルが途中で切れている")
			}
			out = append(out, p[i+1:end]...)
			i = end
		}
	}
	if len(out) != int(h.Size) {
		return nil, fmt.Errorf("展開後サイズが一致しない (%d != %d)", len(out), h.Size)
	}
	return out, nil
}

// Encode は data を SDC にする。
func Encode(data []byte) []byte { return EncodeSeed(data, DefaultSeed) }

// EncodeSeed は鍵の初期値を指定して SDC にする。
func EncodeSeed(data []byte, seed uint32) []byte {
	const (
		maxLen  = 17   // ((t>>3)&0xf)+2 の最大
		maxDist = 2049 // ((t&7)<<8 | 0xff)+2 の最大
		tries   = 16   // 同じ 2 バイトから始まる直近の候補をいくつ試すか
	)
	var p, lit []byte
	flush := func() {
		for len(lit) > 0 {
			n := min(len(lit), 128)
			p = append(p, byte(n-1))
			p = append(p, lit[:n]...)
			lit = lit[n:]
		}
	}
	table := map[uint16][]int{}
	key := func(i int) (uint16, bool) {
		if i+2 > len(data) {
			return 0, false
		}
		return uint16(data[i])<<8 | uint16(data[i+1]), true
	}
	push := func(i int) {
		if k, ok := key(i); ok {
			table[k] = append(table[k], i)
		}
	}
	for i := 0; i < len(data); {
		best, bestOff := 0, 0
		if k, ok := key(i); ok {
			cands := table[k]
			if len(cands) > tries {
				cands = cands[len(cands)-tries:]
			}
			for _, c := range cands {
				off := i - c
				if off < 2 || off > maxDist {
					continue
				}
				l := 0
				for l < maxLen && i+l < len(data) && data[c+l] == data[i+l] {
					l++
				}
				if l > best {
					best, bestOff = l, off
				}
			}
		}
		if best >= 3 {
			flush()
			o := bestOff - 2
			p = append(p, 0x80|byte(best-2)<<3|byte(o>>8), byte(o))
			for k := i; k < i+best; k++ {
				push(k)
			}
			i += best
		} else {
			push(i)
			lit = append(lit, data[i])
			i++
		}
	}
	flush()
	ks := keystream(seed)
	var sum uint16
	var x byte
	enc := make([]byte, len(p))
	for i, v := range p {
		enc[i] = v + ks.next()
		sum += uint16(enc[i])
		x ^= enc[i]
	}
	out := append([]byte{}, Magic...)
	out = binary.LittleEndian.AppendUint32(out, seed)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(p)))
	out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
	out = binary.LittleEndian.AppendUint16(out, sum)
	out = binary.LittleEndian.AppendUint16(out, uint16(x))
	return append(out, enc...)
}
