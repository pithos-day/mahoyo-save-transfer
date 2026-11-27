package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pithos-day/mahoyo-save-transfer/internal/chs"
	"github.com/pithos-day/mahoyo-save-transfer/internal/gdb"
	"github.com/pithos-day/mahoyo-save-transfer/internal/ios"
)

func init() {
	register(command{"gdb-dump", "Witch.gdb の中身（既読・フラグ・CG）を表示する", runGDBDump})
	register(command{"gdb-build", "iOS の savesys.dat から進行状況を Witch.gdb に足す", runGDBBuild})
}

func readGDB(path string) (*gdb.File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return gdb.Decode(b)
}

func runGDBDump(args []string) error {
	fs := newFlags("gdb-dump", "<Witch.gdb>")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	f, err := readGDB(fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("既読 (%d 本):\n", len(f.Read))
	for _, r := range f.Read {
		fmt.Printf("  %-20s %7d / %7d\n", r.Name, r.Count(), r.Bits)
	}
	fmt.Print("システム変数:")
	for i, v := range f.Vars {
		if v != 0 {
			fmt.Printf(" %#x=%d", i, v)
		}
	}
	fmt.Print("\n章クリア:")
	for i := 0; i < gdb.BGMFlagBase; i++ {
		if f.Flag(i) {
			fmt.Printf(" %d", i)
		}
	}
	fmt.Print("\nBGM 開放:")
	for i := gdb.BGMFlagBase; i < gdb.NumFlags; i++ {
		if f.Flag(i) {
			fmt.Printf(" %d", i-gdb.BGMFlagBase)
		}
	}
	fmt.Printf("\nCG: %d 枚\n", len(f.CGs))
	return nil
}

func runGDBBuild(args []string) error {
	fs := newFlags("gdb-build", "-game <ゲームフォルダ> -savesys <savesys.dat> [-gdb 元の Witch.gdb] -o <出力> [-stop スクリプト:テキスト番号]")
	game := fs.String("game", "", "Steam 版のインストール先（data01000.hfa などがあるフォルダ）")
	savesys := fs.String("savesys", "", "ios-extract で取り出した savesys.dat")
	base := fs.String("gdb", "", "元にする Witch.gdb（省略時は <ゲームフォルダ>/Witch.gdb）")
	out := fs.String("o", "", "出力先")
	stopArg := fs.String("stop", "", "途中まで読んだスクリプトとテキスト番号 (例 7_1:8656)。その行の手前までを既読にする")
	fs.Parse(args)
	if *game == "" || *savesys == "" || *out == "" || fs.NArg() != 0 {
		fs.Usage()
		os.Exit(2)
	}
	var stop *gdb.Stop
	if *stopArg != "" {
		name, num, ok := strings.Cut(*stopArg, ":")
		id, err := strconv.Atoi(num)
		if !ok || err != nil {
			return errors.New("-stop は <スクリプト>:<テキスト番号> の形で書く (例 7_1:8656)")
		}
		stop = &gdb.Stop{Script: name, TextID: id}
	}
	if *base == "" {
		*base = filepath.Join(*game, "Witch.gdb")
	}
	f, err := readGDB(*base)
	if err != nil {
		return fmt.Errorf("%s: %w", *base, err)
	}
	sb, err := os.ReadFile(*savesys)
	if err != nil {
		return err
	}
	db, err := ios.ParseDB(sb)
	if err != nil {
		return err
	}
	sys, err := db.Sys()
	if err != nil {
		return err
	}
	scripts, err := chs.LoadGame(*game)
	if err != nil {
		return err
	}
	rep, warns, err := gdb.Migrate(f, sys, scripts, stop)
	for _, w := range warns {
		fmt.Fprintln(os.Stderr, w)
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, f.Encode(), 0o644); err != nil {
		return err
	}
	fmt.Println("既読にしたスクリプト:", rep.Scripts)
	if rep.Stop != nil {
		fmt.Printf("途中まで: %s ($%06d の手前)\n", rep.Stop.Script, rep.Stop.TextID)
	}
	fmt.Println("章クリア:", rep.Chapters)
	fmt.Println("BGM 開放:", rep.BGM)
	fmt.Println("システム変数:", rep.SysVars)
	fmt.Printf("CG 追加: %d 枚（合計 %d 枚）\n", len(rep.NewCGs), len(f.CGs))
	fmt.Println("書き出し:", *out)
	return nil
}
