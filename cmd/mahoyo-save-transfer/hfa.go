package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pithos-day/mahoyo-save-transfer/internal/hfa"
	"github.com/pithos-day/mahoyo-save-transfer/internal/lenzu"
)

func init() {
	register(command{"hfa", "Steam 版のアーカイブ (data*.hfa) を一覧・展開する", runHFA})
}

func runHFA(args []string) error {
	fs := newFlags("hfa", "list <data*.hfa> | extract [-o 出力先] [-raw] <data*.hfa> [名前...]")
	out := fs.String("o", ".", "extract の出力先フォルダ")
	raw := fs.Bool("raw", false, "LenZu 圧縮を展開せずにそのまま書き出す")
	if len(args) == 0 {
		fs.Usage()
		os.Exit(2)
	}
	sub := args[0]
	fs.Parse(args[1:])
	if fs.NArg() < 1 || (sub != "list" && sub != "extract") {
		fs.Usage()
		os.Exit(2)
	}
	a, err := hfa.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer a.Close()
	if sub == "list" {
		for _, e := range a.Entries {
			fmt.Printf("%-40s %10d %10d\n", e.Name, e.Offset, e.Size)
		}
		return nil
	}
	want := map[string]bool{}
	for _, n := range fs.Args()[1:] {
		want[n] = true
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for _, e := range a.Entries {
		if len(want) > 0 && !want[e.Name] {
			continue
		}
		b, err := a.Read(e)
		if err != nil {
			return err
		}
		if !*raw && lenzu.IsCompressed(b) {
			if b, err = lenzu.Decompress(b); err != nil {
				return fmt.Errorf("%s: %w", e.Name, err)
			}
		}
		if err := os.WriteFile(filepath.Join(*out, filepath.Base(e.Name)), b, 0o644); err != nil {
			return err
		}
		fmt.Printf("%s (%d バイト)\n", e.Name, len(b))
	}
	return nil
}
