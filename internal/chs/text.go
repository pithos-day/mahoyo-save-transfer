package chs

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/pithos-day/mahoyo-save-transfer/internal/hfa"
	"github.com/pithos-day/mahoyo-save-transfer/internal/lenzu"
)

// TextArchive は本文 (script_text_*.ctd) が入っているアーカイブ。
const TextArchive = "data00200.hfa"

// LoadText は本文を読む。添字がテキスト番号 ($NNNNNN) になる。
func LoadText(gameDir, lang string) ([]string, error) {
	name := "script_text_" + lang + ".ctd"
	a, err := hfa.Open(filepath.Join(gameDir, TextArchive))
	if err != nil {
		return nil, err
	}
	defer a.Close()
	e, ok := a.Find(name)
	if !ok {
		return nil, fmt.Errorf("%s に %s がない", TextArchive, name)
	}
	b, err := a.Read(e)
	if err == nil && lenzu.IsCompressed(b) {
		b, err = lenzu.Decompress(b)
	}
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	return strings.Split(string(b), "\r\n"), nil
}

var textIDRe = regexp.MustCompile(`^\$(\d{6})`)

// TextIDs はスクリプトが参照しているテキスト番号を返す。
func (s *Script) TextIDs() []int {
	var out []int
	seen := map[int]bool{}
	for _, v := range s.strs {
		if m := textIDRe.FindStringSubmatch(v); m != nil {
			id, _ := strconv.Atoi(m[1])
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

var (
	rubyRe    = regexp.MustCompile(`<([^|>]*)\|[^>]*>`)  // PC 版: <漢字|かな>
	iosRubyRe = regexp.MustCompile(`</?fzruby\w*[^>]*>`) // iOS 版: <fzrubyC "かな">漢字</fzrubyC>
)

// NormalizeText は比較用に、ルビと空白・改行を取り除く（PC 版・iOS 版のどちらの書き方も）。
func NormalizeText(s string) string {
	s = rubyRe.ReplaceAllString(s, "$1")
	s = iosRubyRe.ReplaceAllString(s, "")
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '　', '\n', '\r', '\t':
			return -1
		}
		return r
	}, s)
}
