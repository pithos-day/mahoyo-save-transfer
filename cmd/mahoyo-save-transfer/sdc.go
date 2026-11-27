package main

import (
	"os"

	"github.com/pithos-day/mahoyo-save-transfer/internal/sdc"
)

func init() {
	register(command{"sdc", "SDC FORMAT 1.00 (Witch.gdb など) を展開・符号化する", runSDC})
}

func runSDC(args []string) error {
	fs := newFlags("sdc", "decode|encode <入力> <出力>")
	fs.Parse(args)
	if fs.NArg() != 3 || (fs.Arg(0) != "decode" && fs.Arg(0) != "encode") {
		fs.Usage()
		os.Exit(2)
	}
	b, err := os.ReadFile(fs.Arg(1))
	if err != nil {
		return err
	}
	var out []byte
	if fs.Arg(0) == "decode" {
		if out, err = sdc.Decode(b); err != nil {
			return err
		}
	} else {
		out = sdc.Encode(b)
	}
	return os.WriteFile(fs.Arg(2), out, 0o644)
}
