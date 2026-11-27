package gdb

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/pithos-day/mahoyo-save-transfer/internal/chs"
	"github.com/pithos-day/mahoyo-save-transfer/internal/ios"
)

// Stop は途中まで読んだスクリプトと、その位置のテキスト番号。
type Stop struct {
	Script string // 例 "7_1"
	TextID int    // この行の手前までを既読にする
}

// Report は Migrate で入れた内容。
type Report struct {
	Scripts  []string
	Stop     *Stop
	Chapters []int
	BGM      []int
	SysVars  map[int]int
	NewCGs   []string
}

// PCScriptName は iOS のスクリプト名 ("1.5-2.ks") を PC の名前 ("1dot5_2") にする。
func PCScriptName(ks string) string {
	n := strings.TrimSuffix(ks, ".ks")
	return strings.ReplaceAll(strings.ReplaceAll(n, "1.5", "1dot5"), "-", "_")
}

// Migrate は iOS の既読状況から、f に進行フラグを足す（既存のものは消さない）。
//
//   - iOS で既読のスクリプト、通過した TEA TIME、start_script を全部既読にする
//   - stop があれば、そのスクリプトをその行の手前まで既読にする
//   - 既読範囲の命令から、章クリア・BGM 開放・システム変数・CG を集めて入れる
func Migrate(f *File, sys *ios.SysState, scripts chs.Set, stop *Stop) (*Report, []string, error) {
	var warn []string
	done := map[string]bool{"start_script": true}
	teatime := false
	for ks := range sys.ReadScripts() {
		n := PCScriptName(ks)
		switch {
		case n == "teatime":
			teatime = true // iOS は TEA TIME が 1 ファイルなので、下で章の進み具合から決める
		case scripts[n] != nil:
			done[n] = true
		default:
			warn = append(warn, "対応する PC スクリプトなし: "+ks)
		}
	}
	reached := map[string]bool{}
	for n := range done {
		reached[strings.ToUpper(n)] = true
	}
	if stop != nil {
		reached[strings.ToUpper(stop.Script)] = true
	}
	if teatime {
		// TEA TIME は、その次の章に進んでいれば見ている
		for n, s := range scripts {
			if strings.HasPrefix(n, "teatime") && slices.ContainsFunc(s.Jumps(), func(j string) bool { return reached[j] }) {
				done[n] = true
			}
		}
	}

	type job struct {
		name  string
		limit int
	}
	var jobs []job
	for _, n := range slices.Sorted(maps.Keys(done)) {
		jobs = append(jobs, job{n, 0})
	}
	if stop != nil {
		s := scripts[stop.Script]
		if s == nil {
			return nil, warn, fmt.Errorf("%s が見つからない", stop.Script)
		}
		pos, err := s.TextPos(stop.TextID)
		if err != nil {
			return nil, warn, err
		}
		jobs = append(jobs, job{stop.Script, pos})
	}

	rep := &Report{Stop: stop, SysVars: map[int]int{}}
	chap, bgm := map[int]bool{}, map[int]bool{}
	for _, j := range jobs {
		s := scripts[j.name]
		rm, err := f.ReadMapFor(j.name+".chs", s.Bits())
		if err != nil {
			return nil, warn, err
		}
		if j.limit > 0 {
			rm.Set(j.limit - chs.Base)
		} else {
			rm.Set(s.Bits())
			rep.Scripts = append(rep.Scripts, j.name)
		}
		e := s.Effects(j.limit)
		for _, c := range e.Chapters {
			chap[int(c)] = true
		}
		for _, b := range e.BGM {
			bgm[int(b)] = true
		}
		for k, v := range e.SysVars {
			rep.SysVars[int(k)] = int(v)
		}
		for _, img := range e.Images {
			if f.AddCG(img) {
				rep.NewCGs = append(rep.NewCGs, img)
			}
		}
	}
	for c := range chap {
		if c >= BGMFlagBase {
			return nil, warn, fmt.Errorf("章クリアフラグ %d が範囲外", c)
		}
		f.SetFlag(c)
	}
	for b := range bgm {
		if BGMFlagBase+b >= NumFlags {
			return nil, warn, fmt.Errorf("BGM %d が範囲外", b)
		}
		f.SetFlag(BGMFlagBase + b)
	}
	for k, v := range rep.SysVars {
		if k >= NumVars {
			return nil, warn, fmt.Errorf("システム変数 %#x が範囲外", k)
		}
		if v != 0 { // start_script の初期化などの 0 代入で、既存の値は消さない
			f.Vars[k] = uint32(v)
		}
	}
	rep.Chapters = slices.Sorted(maps.Keys(chap))
	rep.BGM = slices.Sorted(maps.Keys(bgm))
	return rep, warn, nil
}
