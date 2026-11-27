package ios

import (
	"encoding/json"
	"errors"
	"fmt"
)

// BacklogEntry はバックログ（既読テキストの履歴）の 1 行。
type BacklogEntry struct {
	File        string `json:"filename"`
	Page        int    `json:"page"`
	Line        int    `json:"line"`
	Story       string `json:"storystr"`
	TranslateID string `json:"translateid"`
}

// Scenario はセーブスロットの kag_scenario。
type Scenario struct {
	Chapter int            `json:"kag_chapter"`
	Backlog []BacklogEntry `json:"kag_backlog"`
}

// Scenario はセーブスロット (save*.dat) の kag_scenario を読む。
func (d *DB) Scenario() (*Scenario, error) {
	r, ok := d.Get("kag_scenario")
	if !ok {
		return nil, errors.New("kag_scenario がない（セーブスロットではない？）")
	}
	var s Scenario
	if err := json.Unmarshal([]byte(r.String()), &s); err != nil {
		return nil, fmt.Errorf("kag_scenario: %w", err)
	}
	return &s, nil
}

// Last はバックログの最後（セーブ時点で表示していたテキスト）を返す。
func (s *Scenario) Last() (BacklogEntry, bool) {
	if len(s.Backlog) == 0 {
		return BacklogEntry{}, false
	}
	return s.Backlog[len(s.Backlog)-1], true
}
