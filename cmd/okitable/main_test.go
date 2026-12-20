package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/plexiblinp/tacpendium-setplay/engine"
	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

const repoRoot = "../.."

// scanMaxKA は試験で計算する KA の上限(全 KA は重いので低い KA だけ。低い KA は件数の上限で切れないので
// 突き合わせが全部の KA で効く)。
const scanMaxKA = 30

// checkChar は試験で計算するキャラ(当てる技の候補の誤りが最初に見つかったキャラの 1 つ)。
const checkChar = "alex"

func readCommitted(t *testing.T) Table {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, defaultOut))
	if err != nil {
		t.Fatalf("read table: %v", err)
	}
	var tb Table
	if err := json.Unmarshal(b, &tb); err != nil {
		t.Fatalf("parse table: %v", err)
	}
	return tb
}

func readMoves(t *testing.T, code string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, defaultMovesDir, code+".json"))
	if err != nil {
		t.Fatalf("read moves: %v", err)
	}
	return b
}

// TestCommittedTable_Fresh は、コミットした表が今のコードとデータから作ったものであることを見る
// (engineKey・tacpendiumCommit・キャラの集合・calcFingerprint・安全飛びの値)。赤なら `go run ./cmd/okitable` で作り直す。
func TestCommittedTable_Fresh(t *testing.T) {
	tb := readCommitted(t)
	key, err := EngineKey(repoRoot, tb.MaxKa)
	if err != nil {
		t.Fatal(err)
	}
	if tb.EngineKey != key {
		t.Errorf("engineKey が今のコードと違う(表 %s / 今 %s)。go run ./cmd/okitable で作り直す", tb.EngineKey, key)
	}
	if tb.MaxKa != engine.SiteMaxKnockdownAdvantage {
		t.Errorf("maxKa = %d、want %d", tb.MaxKa, engine.SiteMaxKnockdownAdvantage)
	}
	dv, codes, err := readIndex(filepath.Join(repoRoot, defaultMovesDir))
	if err != nil {
		t.Fatal(err)
	}
	if tb.TacpendiumCommit != dv {
		t.Errorf("tacpendiumCommit = %s、want %s", tb.TacpendiumCommit, dv)
	}
	got := make([]string, 0, len(tb.Characters))
	for c := range tb.Characters {
		got = append(got, c)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(codes, ",") {
		t.Fatalf("キャラが data/moves と違う(表 %v / moves %v)", got, codes)
	}
	for _, code := range codes {
		data := readMoves(t, code)
		c, err := setplayrepo.ParseCharacter(data)
		if err != nil {
			t.Fatal(err)
		}
		ct := tb.Characters[code]
		if ct.CalcFingerprint != c.CalcFingerprint {
			t.Errorf("%s: calcFingerprint が data/moves と違う。go run ./cmd/okitable で作り直す", code)
		}
		e := engine.New()
		if _, err := e.Load(data); err != nil {
			t.Fatal(err)
		}
		sj, err := e.SafeJump(code)
		if err != nil {
			t.Fatal(err)
		}
		if (sj == nil) != (ct.SafeJump == nil) || (sj != nil && *sj != *ct.SafeJump) {
			t.Errorf("%s: safeJump = %v、want %v", code, ct.SafeJump, sj)
		}
	}
	if tb.Source != tableSource || tb.License != tableLicense || tb.Attribution != tableAttribution {
		t.Errorf("定まった項目が違う: %q %q %q", tb.Source, tb.License, tb.Attribution)
	}
}

// TestCommittedTable_Invariants はコミットした表の形と不変条件を見る。
func TestCommittedTable_Invariants(t *testing.T) {
	if v := CheckTable(readCommitted(t)); len(v) > 0 {
		t.Errorf("違反 %d 件: %v", len(v), v)
	}
}

// TestCheckTable_FindsViolations は CheckTable が狙いどおりに違反を見つけることを見る(AGENTS §8-3)。
func TestCheckTable_FindsViolations(t *testing.T) {
	ok := Table{MaxKa: 2, Characters: map[string]CharTable{"a": {Purposes: map[string]string{
		PurposeMeaty: "xoo", PurposeSafeJump: "x?o", PurposeStrikeThrow: "xxo",
	}}}}
	if v := CheckTable(ok); len(v) != 0 {
		t.Fatalf("正しい表で違反: %v", v)
	}
	cases := map[string]map[string]string{
		"打投が o なのに打撃が x": {PurposeMeaty: "xxo", PurposeSafeJump: "xxx", PurposeStrikeThrow: "xoo"},
		"打投が o なのに打撃が ?": {PurposeMeaty: "x?o", PurposeSafeJump: "xxx", PurposeStrikeThrow: "xoo"},
		"長さが違う":          {PurposeMeaty: "xo", PurposeSafeJump: "xxx", PurposeStrikeThrow: "xxx"},
		"知らない文字":         {PurposeMeaty: "xo-", PurposeSafeJump: "xxx", PurposeStrikeThrow: "xxx"},
		"目的が欠ける":         {PurposeMeaty: "xoo", PurposeSafeJump: "xxx"},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			bad := Table{MaxKa: 2, Characters: map[string]CharTable{"a": {Purposes: p}}}
			if v := CheckTable(bad); len(v) != 1 {
				t.Errorf("違反 %d 件、want 1: %v", len(v), v)
			}
		})
	}
}

// TestSharesKey は打投の判定(同じ繋ぎが打撃と投げの両方にあるか)を見る。
func TestSharesKey(t *testing.T) {
	set := func(ks ...string) map[string]bool {
		m := map[string]bool{}
		for _, k := range ks {
			m[k] = true
		}
		return m
	}
	cases := []struct {
		name string
		a, b map[string]bool
		want bool
	}{
		{"共通の繋ぎがある", set("a,b", "c"), set("x", "c"), true},
		{"共通の繋ぎが無い", set("a,b"), set("a", "b"), false},
		{"片方が空", set(), set("a"), false},
		{"値が false の鍵は数えない", map[string]bool{"a": true}, map[string]bool{"a": false}, false},
	}
	for _, c := range cases {
		if got := sharesKey(c.a, c.b); got != c.want {
			t.Errorf("%s: sharesKey = %v、want %v", c.name, got, c.want)
		}
	}
}

// TestSafeJumpAt_WithoutQuery は、エンジンに問い合わせずに決まる安全飛びの 3 つの場合を見る
// (値が無い → ?、KA が値と等しい → o、KA が値より小さい → x)。e が nil なので、問い合わせればパニックする。
func TestSafeJumpAt_WithoutQuery(t *testing.T) {
	cases := []struct {
		name string
		sj   *engine.SafeJump
		ka   int
		want byte
	}{
		{"値が無い", nil, 40, unknown},
		{"KA が値と等しい", &engine.SafeJump{True: 43}, 43, yes},
		{"KA が値より小さい", &engine.SafeJump{True: 43}, 42, no},
	}
	for _, c := range cases {
		got, err := scanner{sj: c.sj}.safeJumpAt(c.ka)
		if err != nil || got != c.want {
			t.Errorf("%s: safeJumpAt(%d) = %c, %v、want %c", c.name, c.ka, got, err, c.want)
		}
	}
}

// TestScan_MatchesCommitted は CLI の計算 → 表の配線を見る: 1 キャラを低い KA だけ計算し、コミットした表の先頭と同じ。
// 同じ入力で 2 回計算して同じバイト列になること(決定性)も見る。
func TestScan_MatchesCommitted(t *testing.T) {
	tb := readCommitted(t)
	data := readMoves(t, checkChar)
	a, err := Scan(data, scanMaxKA, EngineTargets)
	if err != nil {
		t.Fatal(err)
	}
	for p, s := range a.Purposes {
		if want := tb.Characters[checkChar].Purposes[p][:scanMaxKA+1]; s != want {
			t.Errorf("%s %s:\n got  %s\n want %s", checkChar, p, s, want)
		}
	}
	b, err := Scan(data, scanMaxKA, EngineTargets)
	if err != nil {
		t.Fatal(err)
	}
	ea, _ := Encode(Table{Characters: map[string]CharTable{checkChar: a}})
	eb, _ := Encode(Table{Characters: map[string]CharTable{checkChar: b}})
	if !bytes.Equal(ea, eb) {
		t.Error("同じ入力で 2 回計算してバイト列が違う")
	}
}

// prefixMaxKA は全キャラで計算し直して表と比べる KA の上限。手元で全キャラ直列 KA 0〜50 が約 8 秒・0〜60 が約 27 秒・
// 0〜70 が約 100 秒(2026-11-29 に測った)なので 50 にした。50 より上は作り直したときの差分で見る(docs/oki-table.md)。
const prefixMaxKA = 50

// TestScan_AllCharsPrefixMatchCommitted は、全キャラの KA 0〜prefixMaxKA を計算し直し、コミットした表の先頭と同じことを見る
// (表を手で書き換えた・作り直し忘れを、CI で 1 行の半分まで見つける)。
func TestScan_AllCharsPrefixMatchCommitted(t *testing.T) {
	tb := readCommitted(t)
	_, codes, err := readIndex(filepath.Join(repoRoot, defaultMovesDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range codes {
		t.Run(code, func(t *testing.T) {
			t.Parallel()
			ct, err := Scan(readMoves(t, code), prefixMaxKA, EngineTargets)
			if err != nil {
				t.Fatal(err)
			}
			for p, s := range ct.Purposes {
				if want := tb.Characters[code].Purposes[p][:prefixMaxKA+1]; s != want {
					t.Errorf("%s %s:\n got  %s\n want %s", code, p, s, want)
				}
			}
		})
	}
}

// TestScan_StopsWhenTargetRuleBreaks は、当てる技の候補の条件を 1 つ外すと、自動列挙との突き合わせで止まることを見る。
// 外すのは「通し値でない派生技(is_derived)を除く」。alex では sweep_combination が打撃に入る。
// ★公開版 0.6.0(M54-04)から、ジャンプ攻撃は fastestUnreachable でも当てる技に入る。そのため以前の壊し方
// (fastestUnreachable を外す)では、alex の既定の種別に差が出なくなった(残る該当は飛び道具でない必殺技だけ)。
func TestScan_StopsWhenTargetRuleBreaks(t *testing.T) {
	withoutDerivedRule := func(c *setplayrepo.Character) (Targets, error) {
		cands := make([]setplayrepo.MoveCandidate, len(c.Candidates))
		copy(cands, c.Candidates)
		for i := range cands {
			cands[i].IsDerived = false
		}
		broken := *c
		broken.Candidates = cands
		return EngineTargets(&broken)
	}
	_, err := Scan(readMoves(t, checkChar), scanMaxKA, withoutDerivedRule)
	if err == nil {
		t.Fatal("候補の条件を外しても止まらなかった")
	}
	t.Logf("止まった: %v", err)
	if !strings.Contains(err.Error(), "打撃の候補がエンジンの自動列挙と違う") || !strings.Contains(err.Error(), "sweep_combination") {
		t.Errorf("誤りの文が違う: %v", err)
	}
}

// TestScan_StopsWhenThrowRuleBreaks は投げの側の突き合わせも効くことを見る(投げの候補に打撃の技を混ぜる)。
func TestScan_StopsWhenThrowRuleBreaks(t *testing.T) {
	mixed := func(c *setplayrepo.Character) (Targets, error) {
		tg, err := EngineTargets(c)
		tg.Throws = append(tg.Throws, tg.Strikes...)
		return tg, err
	}
	_, err := Scan(readMoves(t, checkChar), scanMaxKA, mixed)
	if err == nil || !strings.Contains(err.Error(), "投げの候補がエンジンの自動列挙と違う") {
		t.Errorf("投げの候補を壊しても止まらなかった: %v", err)
	}
}

// TestEngineTargets_SplitsStrikesAndThrows は、エンジンの関数で選んだ候補が打撃と投げに分かれていることを見る。
func TestEngineTargets_SplitsStrikesAndThrows(t *testing.T) {
	c, err := setplayrepo.ParseCharacter(readMoves(t, checkChar))
	if err != nil {
		t.Fatal(err)
	}
	tg, err := EngineTargets(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(tg.Strikes) == 0 || len(tg.Throws) == 0 {
		t.Fatalf("候補が空: %+v", tg)
	}
	cat := map[string]string{}
	for _, m := range c.Candidates {
		cat[m.Code] = m.Category
	}
	for _, s := range tg.Throws {
		if cat[s] != model.MoveCategoryThrow {
			t.Errorf("投げの候補に %s(%s)", s, cat[s])
		}
	}
	for _, s := range tg.Strikes {
		if cat[s] == model.MoveCategoryThrow {
			t.Errorf("打撃の候補に投げ %s", s)
		}
	}
}

// TestEngineKeyDirsCoverDeps は、engineKey に入れる置き場が cmd/okitable の使うこのモジュールのパッケージと一致することを見る。
func TestEngineKeyDirsCoverDeps(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	const mod = "github.com/plexiblinp/tacpendium-setplay/"
	var got []string
	for _, l := range strings.Fields(string(out)) {
		if strings.HasPrefix(l, mod) {
			got = append(got, strings.TrimPrefix(l, mod))
		}
	}
	sort.Strings(got)
	want := append([]string(nil), EngineKeyDirs...)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("EngineKeyDirs = %v、使うパッケージ = %v", want, got)
	}
}

// TestRun_ReusesUnchanged は、コードもデータも変わっていなければ計算せずに同じバイト列を書くことを見る。
func TestRun_ReusesUnchanged(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot, defaultOut))
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "oki.json")
	if err := os.WriteFile(out, src, 0o644); err != nil {
		t.Fatal(err)
	}
	calls := 0
	never := func(c *setplayrepo.Character) (Targets, error) {
		calls++
		return Targets{}, nil
	}
	var log bytes.Buffer
	if err := Run(Options{Root: repoRoot, Out: out, MaxKA: engine.SiteMaxKnockdownAdvantage, Selector: never, Log: &log}); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Errorf("計算したキャラ %d、want 0", calls)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, src) {
		t.Error("使い回しただけなのにバイト列が変わった")
	}
}
