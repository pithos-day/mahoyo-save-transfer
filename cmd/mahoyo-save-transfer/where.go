package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/pithos-day/mahoyo-save-transfer/internal/chs"
	"github.com/pithos-day/mahoyo-save-transfer/internal/gdb"
	"github.com/pithos-day/mahoyo-save-transfer/internal/ios"
)

func init() {
	register(command{"ios-where", "iOS のセーブスロットが PC 版のどのテキストに当たるかを調べる", runIOSWhere})
}

func runIOSWhere(args []string) error {
	fs := newFlags("ios-where", "-game <ゲームフォルダ> <save*.dat>...")
	game := fs.String("game", "", "Steam 版のインストール先")
	fs.Parse(args)
	if *game == "" || fs.NArg() == 0 {
		fs.Usage()
		os.Exit(2)
	}
	scripts, err := chs.LoadGame(*game)
	if err != nil {
		return err
	}
	text, err := chs.LoadText(*game, "ja")
	if err != nil {
		return err
	}
	for _, p := range fs.Args() {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		db, err := ios.ParseDB(b)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		sc, err := db.Scenario()
		if err != nil {
			fmt.Printf("%s: スキップ (%v)\n", filepath.Base(p), err)
			continue
		}
		last, ok := sc.Last()
		if !ok {
			fmt.Printf("%s: バックログが空\n", filepath.Base(p))
			continue
		}
		name := gdb.PCScriptName(last.File)
		s := scripts[name]
		if s == nil {
			fmt.Printf("%s: %s に対応する PC スクリプトがない\n", filepath.Base(p), last.File)
			continue
		}
		want := chs.NormalizeText(last.Story)
		var hits []int
		for _, id := range s.TextIDs() {
			if id < len(text) && chs.NormalizeText(text[id]) == want {
				hits = append(hits, id)
			}
		}
		slices.Sort(hits)
		switch len(hits) {
		case 0:
			fmt.Printf("%s: %s の中で本文が一致するテキストがない: %q\n", filepath.Base(p), name, last.Story)
		default:
			fmt.Printf("%s: %s $%06d  -stop %s:%d  %s\n", filepath.Base(p), name, hits[0], name, hits[0], text[hits[0]])
			if len(hits) > 1 {
				fmt.Printf("  （同じ本文が他にもある: %v）\n", hits[1:])
			}
		}
	}
	return nil
}
