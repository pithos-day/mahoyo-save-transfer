package chs

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pithos-day/mahoyo-save-transfer/internal/hfa"
	"github.com/pithos-day/mahoyo-save-transfer/internal/lenzu"
)

// ScriptArchives はスクリプトが入っているアーカイブ。
var ScriptArchives = []string{"data01000.hfa", "data01100.hfa", "data01200.hfa", "data01300.hfa", "data01400.hfa"}

// Set はゲームの全スクリプト。キーは拡張子なしの名前（例 "1_0", "teatime1"）。
type Set map[string]*Script

// LoadGame はゲームフォルダのアーカイブから .chs を全部読む。
func LoadGame(gameDir string) (Set, error) {
	set := Set{}
	for _, name := range ScriptArchives {
		a, err := hfa.Open(filepath.Join(gameDir, name))
		if err != nil {
			return nil, err
		}
		for _, e := range a.Entries {
			if !strings.HasSuffix(e.Name, ".chs") {
				continue
			}
			b, err := a.Read(e)
			if err == nil && lenzu.IsCompressed(b) {
				b, err = lenzu.Decompress(b)
			}
			if err != nil {
				a.Close()
				return nil, fmt.Errorf("%s/%s: %w", name, e.Name, err)
			}
			s, err := Parse(e.Name, b)
			if err != nil {
				a.Close()
				return nil, err
			}
			set[strings.TrimSuffix(e.Name, ".chs")] = s
		}
		a.Close()
	}
	return set, nil
}

// ByLabel はジャンプ先ラベル（大文字）からスクリプトを探す。
func (s Set) ByLabel(label string) (*Script, bool) {
	v, ok := s[strings.ToLower(label)]
	return v, ok
}
