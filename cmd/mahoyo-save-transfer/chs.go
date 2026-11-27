package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pithos-day/mahoyo-save-transfer/internal/chs"
	"github.com/pithos-day/mahoyo-save-transfer/internal/lenzu"
)

func init() {
	register(command{"chs", "スクリプト (.chs) の命令や Witch.gdb への効果を表示する", runCHS})
}

func runCHS(args []string) error {
	fs := newFlags("chs", "dump|effects <.chs ファイル>")
	if len(args) == 0 {
		fs.Usage()
		os.Exit(2)
	}
	sub := args[0]
	fs.Parse(args[1:])
	if fs.NArg() != 1 || (sub != "dump" && sub != "effects") {
		fs.Usage()
		os.Exit(2)
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	if lenzu.IsCompressed(b) {
		if b, err = lenzu.Decompress(b); err != nil {
			return err
		}
	}
	s, err := chs.Parse(filepath.Base(fs.Arg(0)), b)
	if err != nil {
		return err
	}
	if sub == "dump" {
		for _, in := range s.Instrs() {
			var a []string
			for _, x := range in.Args {
				if v, ok := s.String(x.Value); ok && x.Type == chs.TypeString {
					a = append(a, fmt.Sprintf("%q", v))
				} else {
					a = append(a, fmt.Sprintf("%d:%#x", x.Type, x.Value))
				}
			}
			fmt.Printf("%#07x L%-5d op %#05x  %s\n", in.Pos, in.Line, in.Op, strings.Join(a, " "))
		}
		return nil
	}
	e := s.Effects(0)
	fmt.Println("章クリア:", e.Chapters)
	fmt.Println("BGM:", e.BGM)
	keys := make([]int, 0, len(e.SysVars))
	for k := range e.SysVars {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	for _, k := range keys {
		fmt.Printf("システム変数 %#x = %d\n", k, e.SysVars[uint32(k)])
	}
	fmt.Println("CG:", len(e.Images))
	fmt.Println("ジャンプ先:", s.Jumps())
	return nil
}
