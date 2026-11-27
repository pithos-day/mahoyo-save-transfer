package sud

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// DCFSMagic は状態データ（フレーム列）の識別子。
var DCFSMagic = []byte("DCFS FORMAT 1.00")

func varint(b []byte, p int) (int, int, error) {
	v, s := 0, 0
	for {
		if p >= len(b) {
			return 0, p, errors.New("可変長整数が途中で切れている")
		}
		c := b[p]
		p++
		v |= int(c&0x7f) << s
		s += 7
		if c < 0x80 {
			return v, p, nil
		}
	}
}

func putVarint(o []byte, v int) []byte {
	for v >= 0x80 {
		o = append(o, byte(v)|0x80)
		v >>= 7
	}
	return append(o, byte(v))
}

// DecodeDCFS はフレーム列を取り出す。
//
//	[16] "DCFS FORMAT 1.00", u32 n, u32 サイズ×n, フレーム 0 の生データ
//	フレーム 1 以降: 「同じ長さ」「違う長さ + 生バイト」を可変長整数で交互に並べた差分
//
// 差分の参照先は直前フレームの同じ位置ではなく、連結したストリーム上で len(フレーム 0) バイト前（ゲームの実装どおり）。
func DecodeDCFS(b []byte) ([][]byte, error) {
	if len(b) < 20 || !bytes.Equal(b[:16], DCFSMagic) {
		return nil, errors.New("DCFS FORMAT 1.00 ではない")
	}
	n := int(binary.LittleEndian.Uint32(b[16:]))
	p := 20 + 4*n
	if n == 0 || p > len(b) {
		return nil, errors.New("フレーム数が不正")
	}
	sizes := make([]int, n)
	for i := range sizes {
		sizes[i] = int(binary.LittleEndian.Uint32(b[20+4*i:]))
	}
	d := sizes[0]
	if p+d > len(b) {
		return nil, errors.New("フレーム 0 が途中で切れている")
	}
	stream := append([]byte{}, b[p:p+d]...)
	p += d
	starts := []int{0}
	for k := 1; k < n; k++ {
		s0 := len(stream)
		starts = append(starts, s0)
		same := true
		for len(stream)-s0 < sizes[k] {
			c, np, err := varint(b, p)
			if err != nil {
				return nil, err
			}
			p = np
			if same {
				for i := 0; i < c; i++ {
					stream = append(stream, stream[len(stream)-d])
				}
			} else {
				if p+c > len(b) {
					return nil, errors.New("差分が途中で切れている")
				}
				stream = append(stream, b[p:p+c]...)
				p += c
			}
			same = !same
		}
		if len(stream)-s0 != sizes[k] {
			return nil, errors.New("フレームのサイズが一致しない")
		}
	}
	out := make([][]byte, n)
	for i := range out {
		out[i] = stream[starts[i] : starts[i]+sizes[i]]
	}
	return out, nil
}

// EncodeDCFS はフレーム列を DCFS にする（ゲームが書き出すものとバイト単位で同じになる）。
func EncodeDCFS(frames [][]byte) []byte {
	d := len(frames[0])
	stream := bytes.Join(frames, nil)
	o := append([]byte{}, DCFSMagic...)
	o = binary.LittleEndian.AppendUint32(o, uint32(len(frames)))
	for _, f := range frames {
		o = binary.LittleEndian.AppendUint32(o, uint32(len(f)))
	}
	o = append(o, frames[0]...)
	pos := d
	for k := 1; k < len(frames); k++ {
		end := pos + len(frames[k])
		prev := len(frames[k-1])
		eq := func(j int) bool { return j-pos < prev && stream[j] == stream[j-d] }
		same := true
		for i := pos; i < end; {
			j := i
			for j < end && eq(j) == same {
				j++
			}
			o = putVarint(o, j-i)
			if !same {
				o = append(o, stream[i:j]...)
			}
			i, same = j, !same
		}
		pos = end
	}
	return o
}

// DecodeFrame はフレーム 1 つ（ゼロ連続長の圧縮）を展開する。
//
//	u32 1, u32 展開後サイズ, u32 本体サイズ
//	本体: 可変長整数で展開後サイズ、以降「0 の個数」「リテラル長 + バイト列」を交互
func DecodeFrame(f []byte) ([]byte, error) {
	if len(f) < 12 {
		return nil, errors.New("フレームが短すぎる")
	}
	raw := int(binary.LittleEndian.Uint32(f[4:]))
	cl := int(binary.LittleEndian.Uint32(f[8:]))
	if 12+cl > len(f) {
		return nil, errors.New("フレームが途中で切れている")
	}
	b := f[12 : 12+cl]
	n, p, err := varint(b, 0)
	if err != nil {
		return nil, err
	}
	if n != raw {
		return nil, errors.New("フレームのサイズが一致しない")
	}
	out := make([]byte, 0, raw)
	zero := true
	for p < len(b) {
		c, np, err := varint(b, p)
		if err != nil {
			return nil, err
		}
		p = np
		if zero {
			out = append(out, make([]byte, c)...)
		} else {
			if p+c > len(b) {
				return nil, errors.New("リテラルが途中で切れている")
			}
			out = append(out, b[p:p+c]...)
			p += c
		}
		zero = !zero
	}
	if len(out) > raw {
		return nil, errors.New("フレームが長すぎる")
	}
	return append(out, make([]byte, raw-len(out))...), nil
}
