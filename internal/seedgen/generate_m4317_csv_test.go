package seedgen

import (
	"fmt"
	"strings"
)

// readCSVBeforeM4317 は 1 キャラの CSV を「000019(M43-17)より前」の形で読む: M43-17 が足した行
// (M4317NewRowCodes)を除き、M4317Changes の値を旧へ戻し、印 M4317GameVersion を消して、RowIndex を
// startRowIndex から振り直す。
//
// ★000019 より前のマイグレを CSV から作り直す凍結 golden のテストは、これで(readCSVBeforeM5404 経由で)読む。
// それらのマイグレの時点では CSV の値は旧であり、足した行も無かった(凍結 golden は適用済みのマイグレの写しであり、
// 書き換えない＝E-1011)。
// ★足した行は各キャラの CSV の末尾にある。⇒ 除いても残りの行の順は変わらず、振り直した RowIndex は
// 足す前の CSV の RowIndex と同じになる。
// ★今の CSV の値が M4317Changes の「新」と違えば誤りを返す(CSV と本表のずれを黙って戻さない)。
func readCSVBeforeM4317(path string, startRowIndex int) ([]MoveRow, error) {
	rows, err := ReadFile(path, 0)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return rows, nil
	}
	char := rows[0].CharacterCode
	drop := map[string]bool{}
	for _, m := range M4317NewRowCodes[char] {
		drop[m] = true
	}
	byMove := map[string][]M4317Change{}
	for _, c := range M4317Changes() {
		if c.Char == char {
			byMove[c.Move] = append(byMove[c.Move], c)
		}
	}
	out := make([]MoveRow, 0, len(rows))
	seen := map[string]bool{}
	for _, r := range rows {
		if drop[r.MoveCode] {
			continue
		}
		for _, c := range byMove[r.MoveCode] {
			p := m4317Col(&r, c.Col)
			if p == nil {
				return nil, fmt.Errorf("%s/%s: unknown column %q", char, r.MoveCode, c.Col)
			}
			if *p == nil || **p != c.New {
				return nil, fmt.Errorf("%s/%s %s: CSV = %s, want M4317Changes の新 %d", char, r.MoveCode, c.Col, intStr(*p), c.New)
			}
			old := c.Old
			*p = &old
			seen[r.MoveCode] = true
		}
		if strings.TrimSpace(r.LastChangedGameVersion) == M4317GameVersion {
			r.LastChangedGameVersion = ""
		}
		r.RowIndex = startRowIndex + len(out)
		out = append(out, r)
	}
	for m := range byMove {
		if !seen[m] {
			return nil, fmt.Errorf("%s/%s: M4317Changes の行が CSV に無い", char, m)
		}
	}
	return out, nil
}

// m4317Col は列名から MoveRow の *int の欄を返す(M4317Changes が使う列だけ)。
func m4317Col(r *MoveRow, col string) **int {
	switch col {
	case "startup":
		return &r.Startup
	case "active":
		return &r.Active
	case "recovery":
		return &r.Recovery
	case "total":
		return &r.Total
	case "on_hit":
		return &r.OnHit
	case "on_block":
		return &r.OnBlock
	case "damage":
		return &r.Damage
	case "chain_cancel_total":
		return &r.ChainCancelTotal
	}
	return nil
}
