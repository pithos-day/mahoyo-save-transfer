package main

import (
	"fmt"
	"os"

	"github.com/pithos-day/mahoyo-save-transfer/internal/sud"
)

func init() {
	register(command{"sud-dump", "セーブスロット (.sud) のヘッダと状態データを表示する", runSUDDump})
}

func runSUDDump(args []string) error {
	fs := newFlags("sud-dump", "<WitchOnTheHolyNight###.sud>...")
	fs.Parse(args)
	if fs.NArg() == 0 {
		fs.Usage()
		os.Exit(2)
	}
	for _, p := range fs.Args() {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s, err := sud.Parse(b)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		fmt.Printf("%s: %s %-8s %-12s pos=%#x no=%d page=%d フレーム=%d 章頭=%d\n",
			p, s.Time.Local().Format("2006-01-02 15:04:05"), s.Text, s.Script, s.Pos, s.ScriptNo, s.Page,
			len(s.Frames), len(s.Snapshots))
	}
	return nil
}
