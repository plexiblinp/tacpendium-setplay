// Command okitable は、起き攻めの 3 つの目的が「キャラ × KA(ダウン後の有利フレーム)」で成り立つかの表を作る。
//
//	go run ./cmd/okitable                    # 全キャラ。data/derived/oki.json を書き直す
//	go run ./cmd/okitable -chars ryu,ken     # 一部だけ計算し直す(ほかのキャラは今の表から使い回す)
//
// 表はほかのサービス(コンボのクイズ)が、問題の条件「起き攻めで安全飛びが成立する」などの目安に使う。
// 計算はエンジン(engine)に問い合わせるだけで、ここには書かない。当てる技の候補も、エンジンの自動列挙と同じ関数
// (internal/service/setplay の ProjectCandidates)で選ぶ。表の意味と回し方は docs/oki-table.md。
//
// 1 文字の意味(KA 0〜maxKa の 1 文字ずつ):
//
//	o 成り立つ / x 成り立たない(エンジンは全部を見た) / ? 分からない(エンジンの上限で切れて、見つからなかった)
//
// ★`?` を `x` に寄せない(AGENTS §8-7。読む側は `x` にだけ警告を出す)。
//
// 出力は決定的(時刻・コミットを入れない。同じ入力から同じバイト列)。計算に効くコードの指紋(engineKey)と
// キャラの calcFingerprint が今の表と同じキャラは計算し直さない。
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/plexiblinp/tacpendium-setplay/engine"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
	"github.com/plexiblinp/tacpendium-setplay/internal/service/setplay"
)

// queryLimit は 1 回の問い合わせで返させる件数(エンジンの limit の上限)。これで切れたら「分からない」とする。
const queryLimit = 3000

// 表の 1 文字。
const (
	yes     = 'o'
	no      = 'x'
	unknown = '?'
)

// 目的の名前(表のキー)。
const (
	PurposeMeaty       = "oki_meaty"
	PurposeSafeJump    = "oki_safe_jump"
	PurposeStrikeThrow = "oki_strike_throw"
)

// 表の定まった項目。
const (
	tableSource      = "https://github.com/plexiblinp/tacpendium-setplay"
	tableLicense     = "CC-BY-SA-4.0"
	tableAttribution = "Tacpendium contributors（セットプレイの計算: Tacpendium-Setplay）"
)

// 既定のパス(リポジトリの根からの相対)。
const (
	defaultMovesDir = "data/moves"
	defaultOut      = "data/derived/oki.json"
)

// EngineKeyDirs は engineKey に入れるコードの置き場(リポジトリの根からの相対)。
// cmd/okitable が使うこのモジュールのパッケージ全部と、cmd/okitable 自身。
// ★一致は TestEngineKeyDirsCoverDeps が `go list -deps` で見る(パッケージを足したら赤になる)。
var EngineKeyDirs = []string{
	"cmd/okitable",
	"engine",
	"internal/model",
	"internal/repository/setplay",
	"internal/service/setplay",
}

// Table は表のファイルの形。
type Table struct {
	Source           string `json:"source"`
	TacpendiumCommit string `json:"tacpendiumCommit"`
	// EngineKey は計算に効くコードの指紋(EngineKeyDirs の .go〔テストを除く〕の中身と maxKa の sha256)。
	EngineKey   string               `json:"engineKey"`
	MaxKa       int                  `json:"maxKa"`
	License     string               `json:"license"`
	Attribution string               `json:"attribution"`
	Characters  map[string]CharTable `json:"characters"`
}

// CharTable はキャラ 1 人分。
type CharTable struct {
	CalcFingerprint string           `json:"calcFingerprint"`
	SafeJump        *engine.SafeJump `json:"safeJump"`
	// Purposes は目的ごとの 1 文字の列(長さ maxKa+1)。
	Purposes map[string]string `json:"purposes"`
}

// Targets は当てる技の候補(打撃と投げ)。
type Targets struct {
	Strikes []string
	Throws  []string
}

// TargetSelector はキャラから当てる技の候補を選ぶ。試験は候補の条件を壊したものに差し替える。
type TargetSelector func(c *setplayrepo.Character) (Targets, error)

// EngineTargets はエンジンの自動列挙と同じ条件で候補を選ぶ(条件を書き写さない)。
// 打撃は既定の種別(通常技・特殊技・飛び道具の必殺技)、投げは target_types=throw。
func EngineTargets(c *setplayrepo.Character) (Targets, error) {
	pick := func(q url.Values) ([]string, error) {
		pq, err := engine.ParseQuery(q)
		if err != nil {
			return nil, fmt.Errorf("parse query: %w", err)
		}
		return setplay.ProjectCandidates(c.Candidates, c.Derivations, pq.Params).TargetCodes, nil
	}
	strikes, err := pick(url.Values{})
	if err != nil {
		return Targets{}, err
	}
	throws, err := pick(url.Values{engine.QueryTargetTypes: {setplay.TargetTypeThrow}})
	if err != nil {
		return Targets{}, err
	}
	return Targets{Strikes: strikes, Throws: throws}, nil
}

func main() {
	root := flag.String("root", ".", "リポジトリの根")
	chars := flag.String("chars", "", "計算し直すキャラ(カンマ区切り。空なら変わったキャラだけ)")
	all := flag.Bool("all", false, "全キャラを計算し直す(今の表を使い回さない)")
	out := flag.String("out", "", "書く先(空なら <root>/"+defaultOut+")")
	maxKA := flag.Int("max-ka", engine.SiteMaxKnockdownAdvantage, "KA の上限")
	flag.Parse()
	opt := Options{Root: *root, Out: *out, MaxKA: *maxKA, All: *all, Selector: EngineTargets, Log: os.Stderr}
	if *chars != "" {
		opt.Chars = strings.Split(*chars, ",")
	}
	if err := Run(opt); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Options は Run の入力。
type Options struct {
	Root     string
	MovesDir string // 空なら Root/data/moves
	Out      string // 空なら Root/data/derived/oki.json
	MaxKA    int
	// Chars は必ず計算し直すキャラ。ほかのキャラは engineKey と calcFingerprint が今の表と同じなら使い回す。
	Chars    []string
	All      bool
	Selector TargetSelector
	Log      io.Writer // 進み具合(nil なら出さない)
}

// Run は表を作って書く。
func Run(opt Options) error {
	movesDir := opt.MovesDir
	if movesDir == "" {
		movesDir = filepath.Join(opt.Root, defaultMovesDir)
	}
	out := opt.Out
	if out == "" {
		out = filepath.Join(opt.Root, defaultOut)
	}
	key, err := EngineKey(opt.Root, opt.MaxKA)
	if err != nil {
		return err
	}
	dataVersion, codes, err := readIndex(movesDir)
	if err != nil {
		return err
	}
	force := map[string]bool{}
	for _, c := range opt.Chars {
		if !contains(codes, c) {
			return fmt.Errorf("キャラ %q は %s に無い", c, movesDir)
		}
		force[c] = true
	}
	prev := readPrev(out)

	t := Table{
		Source: tableSource, TacpendiumCommit: dataVersion, EngineKey: key, MaxKa: opt.MaxKA,
		License: tableLicense, Attribution: tableAttribution, Characters: map[string]CharTable{},
	}
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		errs []error
		sem  = make(chan struct{}, runtime.NumCPU())
	)
	computed := 0
	for _, code := range codes {
		data, err := os.ReadFile(filepath.Join(movesDir, code+".json"))
		if err != nil {
			return fmt.Errorf("read moves: %w", err)
		}
		c, err := setplayrepo.ParseCharacter(data)
		if err != nil {
			return fmt.Errorf("%s: %w", code, err)
		}
		if old, ok := prev.reusable(code, c.CalcFingerprint, key, opt.MaxKA); ok && !opt.All && !force[code] {
			t.Characters[code] = old
			continue
		}
		computed++
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ct, err := Scan(data, opt.MaxKA, opt.Selector)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			t.Characters[code] = ct
			if opt.Log != nil {
				fmt.Fprintf(opt.Log, "%s done\n", code)
			}
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if v := CheckTable(t); len(v) > 0 {
		return fmt.Errorf("表の検査で違反 %d 件: %s", len(v), strings.Join(v, " / "))
	}
	b, err := Encode(t)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if opt.Log != nil {
		fmt.Fprintf(opt.Log, "キャラ %d(計算 %d・使い回し %d)→ %s\n", len(codes), computed, len(codes)-computed, out)
	}
	return nil
}

// CheckTable は表の形と不変条件を見て、違反を 1 件 1 文で返す(キャラの昇順)。
//   - 目的が 3 つそろい、どれも長さ maxKa+1 で、文字は o・x・? だけ。
//   - すべての KA で、oki_strike_throw が o なら oki_meaty も o(打撃が重ならない繋ぎで打投の択は成り立たない)。
func CheckTable(t Table) []string {
	var v []string
	codes := make([]string, 0, len(t.Characters))
	for c := range t.Characters {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, code := range codes {
		p := t.Characters[code].Purposes
		ok := true
		for _, name := range []string{PurposeMeaty, PurposeSafeJump, PurposeStrikeThrow} {
			s, has := p[name]
			switch {
			case !has:
				v = append(v, fmt.Sprintf("%s: %s が無い", code, name))
				ok = false
			case len(s) != t.MaxKa+1:
				v = append(v, fmt.Sprintf("%s %s: 長さ %d、want %d", code, name, len(s), t.MaxKa+1))
				ok = false
			case strings.Trim(s, string([]byte{yes, no, unknown})) != "":
				v = append(v, fmt.Sprintf("%s %s: o・x・? 以外の文字", code, name))
				ok = false
			}
		}
		if !ok || len(p) != 3 {
			continue
		}
		meaty, mix := p[PurposeMeaty], p[PurposeStrikeThrow]
		for ka := 0; ka <= t.MaxKa; ka++ {
			if mix[ka] == yes && meaty[ka] != yes {
				v = append(v, fmt.Sprintf("%s KA %d: %s が o なのに %s が %c", code, ka, PurposeStrikeThrow, PurposeMeaty, meaty[ka]))
			}
		}
	}
	return v
}

// Encode は表をファイルのバイト列にする(2 字下げ・末尾に改行。map のキーは昇順)。
func Encode(t Table) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(t); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return buf.Bytes(), nil
}

// Scan は 1 キャラの表を作る。
//
// 目的の読み方:
//   - oki_safe_jump: 安全飛び(true＝全リバーサルに安全)だけを見る。繋ぎだけ(mode=filler)で remain＝そのキャラの
//     値の行があるか、KA がその値と等しい(繋ぎ無しでそのまま飛ぶ。エンジンは remain ≥ KA で 0 件を返すため)。
//     KA が値より小さければ x。キャラに値が無ければ全部 ?。
//   - oki_meaty: 打撃を重ねる(既定のクエリ＝mode=meaty。当てる技の種別はエンジンの既定)。
//   - oki_strike_throw: 同じ繋ぎの後に、打撃の重ねと投げの重ねのどちらも出せる。
//     全部の当てる技をまとめた 1 回の問い合わせは KA 60 台から件数の上限で切れるので、当てる技ごとに問い合わせ、
//     繋ぎ(recipeKey の最後の | より前)が打撃と投げで一致する組があるかを見る。
//
// ★当てる技を target_move で明示すると、エンジンは自動列挙の除外をかけない。候補は sel が自動列挙と同じ条件で選ぶ。
// 選び方のずれに備え、自動列挙が切れていない KA では「自動列挙に出る当てる技の集合」と「技ごとの問い合わせで
// 行のあった技の集合」が同じことを確かめ、違えば止める(打撃・投げの両方)。
func Scan(data []byte, maxKA int, sel TargetSelector) (CharTable, error) {
	c, err := setplayrepo.ParseCharacter(data)
	if err != nil {
		return CharTable{}, fmt.Errorf("parse: %w", err)
	}
	tg, err := sel(c)
	if err != nil {
		return CharTable{}, fmt.Errorf("%s: targets: %w", c.Code, err)
	}
	e := engine.New()
	code, err := e.Load(data)
	if err != nil {
		return CharTable{}, err
	}
	sj, err := e.SafeJump(code)
	if err != nil {
		return CharTable{}, err
	}
	s := scanner{e: e, code: code, tg: tg, sj: sj}

	safe := make([]byte, maxKA+1)
	meaty := make([]byte, maxKA+1)
	mix := make([]byte, maxKA+1)
	for ka := 0; ka <= maxKA; ka++ {
		if safe[ka], err = s.safeJumpAt(ka); err != nil {
			return CharTable{}, err
		}
		auto, err := s.ask(ka, url.Values{engine.QueryLimit: {queryLimitText}})
		if err != nil {
			return CharTable{}, err
		}
		meaty[ka] = verdict(auto.TotalFound > 0, !auto.Truncated)
		if mix[ka], err = s.strikeThrowAt(ka, auto); err != nil {
			return CharTable{}, err
		}
	}
	return CharTable{
		CalcFingerprint: c.CalcFingerprint,
		SafeJump:        sj,
		Purposes: map[string]string{
			PurposeSafeJump:    string(safe),
			PurposeMeaty:       string(meaty),
			PurposeStrikeThrow: string(mix),
		},
	}, nil
}

// queryLimitText は queryLimit をクエリの値にしたもの。
var queryLimitText = strconv.Itoa(queryLimit)

// scanner は 1 キャラの表を作るあいだの状態(エンジン・キャラ・当てる技の候補・安全飛びの値)。
// 目的ごとの読み方は Scan のコメント。
type scanner struct {
	e    *engine.Engine
	code string
	tg   Targets
	sj   *engine.SafeJump
}

// ask はエンジンに 1 回問い合わせる。
func (s scanner) ask(ka int, q url.Values) (*engine.Response, error) {
	pq, err := engine.ParseQuery(q)
	if err != nil {
		return nil, fmt.Errorf("parse query: %w", err)
	}
	r, err := s.e.Suggest(context.Background(), s.code, ka, pq)
	if err != nil {
		return nil, fmt.Errorf("%s KA %d: %w", s.code, ka, err)
	}
	return r, nil
}

// safeJumpAt は oki_safe_jump の 1 文字を返す。
func (s scanner) safeJumpAt(ka int) (byte, error) {
	switch {
	case s.sj == nil:
		return unknown, nil
	case ka == s.sj.True:
		return yes, nil
	case ka < s.sj.True:
		return no, nil
	}
	r, err := s.ask(ka, url.Values{engine.QueryMode: {string(setplay.ModeFiller)}, engine.QueryRemain: {strconv.Itoa(s.sj.True)}, engine.QueryLimit: {"1"}})
	if err != nil {
		return 0, err
	}
	return verdict(r.TotalFound > 0, !r.Truncated), nil
}

// strikeThrowAt は oki_strike_throw の 1 文字を返す。auto は既定のクエリ(打撃の自動列挙)の結果で、打撃の候補の
// 突き合わせに使う。投げの自動列挙はここで問い合わせる。
func (s scanner) strikeThrowAt(ka int, auto *engine.Response) (byte, error) {
	st, err := s.perTarget(ka, s.tg.Strikes)
	if err != nil {
		return 0, err
	}
	if err := s.crossCheck(ka, "打撃", auto, st.hit); err != nil {
		return 0, err
	}
	th, err := s.perTarget(ka, s.tg.Throws)
	if err != nil {
		return 0, err
	}
	autoThrow, err := s.ask(ka, url.Values{engine.QueryTargetTypes: {setplay.TargetTypeThrow}, engine.QueryLimit: {queryLimitText}})
	if err != nil {
		return 0, err
	}
	if err := s.crossCheck(ka, "投げ", autoThrow, th.hit); err != nil {
		return 0, err
	}
	return verdict(sharesKey(th.fillers, st.fillers), th.all && st.all), nil
}

// targetScan は当てる技ごとに問い合わせた結果: 繋ぎの集合・行のあった技・全部を見たか。
type targetScan struct {
	fillers map[string]bool
	hit     map[string]bool
	all     bool
}

// perTarget は当てる技ごとに問い合わせ、繋ぎの集合・行のあった技・全部を見たかを返す。
func (s scanner) perTarget(ka int, targets []string) (targetScan, error) {
	out := targetScan{fillers: map[string]bool{}, hit: map[string]bool{}, all: true}
	for _, t := range targets {
		r, err := s.ask(ka, url.Values{engine.QueryTargetMove: {t}, engine.QueryLimit: {queryLimitText}})
		if err != nil {
			return targetScan{}, err
		}
		out.all = out.all && complete(r)
		if len(r.Items) > 0 {
			out.hit[t] = true
		}
		for _, it := range r.Items {
			out.fillers[fillerKey(it.RecipeKey)] = true
		}
	}
	return out, nil
}

// crossCheck は自動列挙が切れていなければ、自動列挙に出る当てる技と技ごとに行のあった技が同じことを確かめる。
func (s scanner) crossCheck(ka int, kind string, auto *engine.Response, hit map[string]bool) error {
	if !complete(auto) {
		return nil
	}
	autoHit := map[string]bool{}
	for _, it := range auto.Items {
		autoHit[targetKey(it.RecipeKey)] = true
	}
	if !sameSet(autoHit, hit) {
		return fmt.Errorf("%s KA %d: %sの候補がエンジンの自動列挙と違う(自動 %v / 技ごと %v)", s.code, ka, kind, keys(autoHit), keys(hit))
	}
	return nil
}

// sharesKey は a と b に共通の鍵があるか。
func sharesKey(a, b map[string]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

// complete は返った行で全部か(件数の上限・エンジンの安全上限で切れていないか)。
func complete(r *engine.Response) bool { return !r.Truncated && len(r.Items) == r.TotalFound }

// verdict は見つかったか・全部見たかから 1 文字を返す(見つからず全部を見ていないなら「分からない」)。
func verdict(found, all bool) byte {
	switch {
	case found:
		return yes
	case all:
		return no
	default:
		return unknown
	}
}

// targetKey はレシピの鍵(繋ぎの code を「,」で連結「|」当てる技)から当てる技の code を取り出す。
func targetKey(recipeKey string) string {
	if i := strings.LastIndex(recipeKey, "|"); i >= 0 {
		return recipeKey[i+1:]
	}
	return ""
}

// fillerKey はレシピの鍵から繋ぎの部分を取り出す。
func fillerKey(recipeKey string) string {
	if i := strings.LastIndex(recipeKey, "|"); i >= 0 {
		return recipeKey[:i]
	}
	return recipeKey
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// EngineKey は計算に効くコードの指紋を返す: EngineKeyDirs の直下の .go(_test.go を除く)を
// パスの昇順に「パス TAB 中身の sha256」の行で並べ、最後に maxKa の行を足したものの sha256。
func EngineKey(root string, maxKA int) (string, error) {
	var lines []string
	for _, dir := range EngineKeyDirs {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			return "", fmt.Errorf("engine key: %w", err)
		}
		for _, en := range entries {
			name := en.Name()
			if en.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, dir, name))
			if err != nil {
				return "", fmt.Errorf("engine key: %w", err)
			}
			sum := sha256.Sum256(b)
			lines = append(lines, dir+"/"+name+"\t"+hex.EncodeToString(sum[:]))
		}
	}
	sort.Strings(lines)
	lines = append(lines, "maxKa\t"+strconv.Itoa(maxKA))
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n") + "\n"))
	return hex.EncodeToString(sum[:]), nil
}

// readIndex は data/moves/index.json から全体の版とキャラの code(昇順)を読む。
func readIndex(movesDir string) (string, []string, error) {
	b, err := os.ReadFile(filepath.Join(movesDir, "index.json"))
	if err != nil {
		return "", nil, fmt.Errorf("read index: %w", err)
	}
	var idx struct {
		DataVersion string `json:"dataVersion"`
		Characters  []struct {
			Code string `json:"code"`
		} `json:"characters"`
	}
	if err := json.Unmarshal(b, &idx); err != nil {
		return "", nil, fmt.Errorf("parse index: %w", err)
	}
	if idx.DataVersion == "" || len(idx.Characters) == 0 {
		return "", nil, errors.New("index.json に dataVersion かキャラが無い")
	}
	codes := make([]string, len(idx.Characters))
	for i, c := range idx.Characters {
		codes[i] = c.Code
	}
	sort.Strings(codes)
	return idx.DataVersion, codes, nil
}

// prevTable は今の表(無いか壊れていれば空。使い回さない)。
type prevTable struct{ t *Table }

func readPrev(path string) prevTable {
	b, err := os.ReadFile(path)
	if err != nil {
		return prevTable{} // 無い・読めないときは全キャラを計算する
	}
	var t Table
	if json.Unmarshal(b, &t) != nil {
		return prevTable{}
	}
	return prevTable{t: &t}
}

// reusable は今の表のそのキャラを使い回せるか(engineKey・maxKa・calcFingerprint が同じ)。
func (p prevTable) reusable(code, fingerprint, key string, maxKA int) (CharTable, bool) {
	if p.t == nil || p.t.EngineKey != key || p.t.MaxKa != maxKA {
		return CharTable{}, false
	}
	c, ok := p.t.Characters[code]
	if !ok || c.CalcFingerprint != fingerprint {
		return CharTable{}, false
	}
	return c, true
}
