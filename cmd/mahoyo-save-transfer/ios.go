package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/pithos-day/mahoyo-save-transfer/internal/ios"
)

func init() {
	register(command{"ios-extract", "iOS の udat*.bin からセーブファイルを取り出す", runIOSExtract})
	register(command{"ios-dump", "iOS のセーブファイル (save*.dat, savesys.dat) の項目を一覧する", runIOSDump})
}

func runIOSExtract(args []string) error {
	fs := newFlags("ios-extract", "[-o 出力先] <udat.bin があるフォルダ または udat*.bin>...")
	out := fs.String("o", ".", "出力先フォルダ")
	fs.Parse(args)
	if fs.NArg() == 0 {
		fs.Usage()
		os.Exit(2)
	}
	var files []string
	for _, a := range fs.Args() {
		if st, err := os.Stat(a); err == nil && st.IsDir() {
			m, _ := filepath.Glob(filepath.Join(a, "udat*.bin"))
			files = append(files, m...)
		} else {
			files = append(files, a)
		}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		ents, err := ios.ReadContainer(b)
		if err != nil {
			// udat_rel.bin など別形式のファイルは飛ばす
			fmt.Fprintf(os.Stderr, "%s: スキップ (%v)\n", filepath.Base(f), err)
			continue
		}
		for _, e := range ents {
			if err := os.WriteFile(filepath.Join(*out, e.Name), e.Data, 0o644); err != nil {
				return err
			}
			fmt.Printf("%s: %s (%d バイト)\n", filepath.Base(f), e.Name, len(e.Data))
		}
	}
	return nil
}

func runIOSDump(args []string) error {
	fs := newFlags("ios-dump", "[-full] <セーブファイル>")
	full := fs.Bool("full", false, "文字列を省略せずに表示する（kag_scenario の JSON など）")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	d, err := ios.ParseDB(b)
	if err != nil {
		return err
	}
	for _, r := range d.Records {
		var v string
		switch {
		case r.Type == 1 && len(r.Value) == 8:
			v = fmt.Sprint(int64(binary.BigEndian.Uint64(r.Value)))
		case r.Type == 2 && utf8.Valid(r.Value):
			s := r.String()
			if !*full && utf8.RuneCountInString(s) > 80 {
				s = string([]rune(s)[:80]) + "…"
			}
			v = fmt.Sprintf("%q", s)
		default:
			v = fmt.Sprintf("(%d バイト)", len(r.Value))
		}
		fmt.Printf("%d %-40s %s\n", r.Type, r.Name, v)
	}
	return nil
}
