package setplay

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// 当てる技の種別キーと、ジャンプ攻撃の接頭辞の、画面の写しとの同期を固定する(M54-04)。
//
// ★どちらも internal/model の外(サービス層のコード値)に在るため、scripts/check-enum-sync.sh は見ない。
// ⇒ docs/process/rules-machine-checks.md の注記「check-enum-sync.sh が見ない値の同期」の型で、正本の側(Go)が
// 写しを読んで突き合わせる。★0 件で緑にしない(読めた件数を主張する)。

// selfDir は本ファイルの在るディレクトリである。
func selfDir(t *testing.T) string {
	t.Helper()
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	return filepath.Dir(self)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

// quotedKeys は src の re の 1 番目の捕獲から、"..." の値を集めて並べる。
func quotedKeys(t *testing.T, src, re, what string) []string {
	t.Helper()
	m := regexp.MustCompile(re).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("%s が見つからない(%s)", what, re)
	}
	var keys []string
	for _, q := range regexp.MustCompile(`"([a-z_]+)"`).FindAllStringSubmatch(m[1], -1) {
		keys = append(keys, q[1])
	}
	sort.Strings(keys)
	return keys
}

// TestTargetTypeKeysMatchWeb は、本パッケージの TargetType* の const ブロック(正本)と、画面の写し
// (web/src/features/setplay/types.ts の SetplayTargetType ・TARGET_TYPE_ORDER)が同じ集合であることを固定する。
//
// 単体版: 画面の写しは web/src/lib/conditions.ts の TARGET_TYPE_ORDER(型 TargetType はこの配列から作るので 1 本だけ見る)。
//
// ★正本の集合は service.go の const ブロックを読んで作る(手で並べると、Go に足して表に足し忘れたときに
// 画面側との不一致を見逃す＝M54-04 レビュー L-1)。
func TestTargetTypeKeysMatchWeb(t *testing.T) {
	dir := selfDir(t)
	want := quotedKeys(t, readFile(t, filepath.Join(dir, "service.go")),
		`(?s)// 対象種別\(target type\)キー。[^\n]*\nconst \((.*?)\n\)`, "service.go の TargetType* の const ブロック")
	// 足し忘れの検出の床: 今の 8 種別(M54-04 で special_rush を足した)。
	if len(want) != 8 {
		t.Fatalf("service.go の TargetType* = %d 個 %v, want 8(読み方が壊れていないか)", len(want), want)
	}
	for _, k := range []string{TargetTypeNormal, TargetTypeUnique, TargetTypeSpecial, TargetTypeSpecialProjectile,
		TargetTypeThrow, TargetTypeNormalRush, TargetTypeUniqueRush, TargetTypeSpecialRush} {
		if i := sort.SearchStrings(want, k); i >= len(want) || want[i] != k {
			t.Fatalf("const ブロックの読み取りに %q が無い: %v", k, want)
		}
	}

	types := readFile(t, filepath.Join(dir, "..", "..", "..", "web", "src", "lib", "conditions.ts"))
	for name, got := range map[string][]string{
		"TARGET_TYPE_ORDER": quotedKeys(t, types, `(?s)export const TARGET_TYPE_ORDER = \[(.*?)\] as const;`, "TARGET_TYPE_ORDER"),
	} {
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s = %v, want %v(Go の TargetType* と同じ集合)", name, got, want)
		}
	}
}

// TestJumpAttackPrefixMatchesWeb は、ジャンプ攻撃の判定に使う特殊技の code の接頭辞が、BE(isJumpAttack)と
// 画面(advantage.ts の JUMP_ATTACK_UNIQUE_PREFIX ・isJumpAttackMove)で同じであることを固定する(M54-04 レビュー L-3)。
// 単体版: 画面の写しは web/src/lib/advantage.ts。
// ★通常技の is_aerial の枝は両側とも category と列の値だけで、写しに定数を持たない。
func TestJumpAttackPrefixMatchesWeb(t *testing.T) {
	src := readFile(t, filepath.Join(selfDir(t), "..", "..", "..", "web", "src", "lib", "advantage.ts"))
	m := regexp.MustCompile(`export const JUMP_ATTACK_UNIQUE_PREFIX = "([^"]+)";`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("advantage.ts に JUMP_ATTACK_UNIQUE_PREFIX が見つからない")
	}
	if m[1] != jumpAttackUniquePrefix {
		t.Errorf("画面の接頭辞 %q, want %q(BE の jumpAttackUniquePrefix)", m[1], jumpAttackUniquePrefix)
	}
	if !strings.Contains(src, "move.code.startsWith(JUMP_ATTACK_UNIQUE_PREFIX)") {
		t.Error("advantage.ts の isJumpAttackMove が接頭辞の定数を使っていない")
	}
}
