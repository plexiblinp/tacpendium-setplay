package setplay

import (
	"context"
	"math/rand"
	"reflect"
	"testing"
)

// 本ファイルは公開版 tacpendium 0.5.0(本家 M54-03 ・監査 F-02)の search_prune_test.go のうち、エンジン単体の試験を移したもの。
//
//  1. searchDepth の上限側の枝刈り——**結果(行の集合と順)を変えない**こと。
//     upperPruneEnabled を切り替えて、枝刈りの有無で出力が同一であることを確かめる。
//  2. 探索の節数の上限(Options.MaxNodes)——到達したら止まり、それまでに見つかった行を返すこと。
//
// ★単体版はサービスに節数の上限(engineNodeCap)をまだ入れていない(Options.MaxNodes は 0 ＝上限なし)。
// そのため、本家のサービス側の試験(実データの DB ・engineNodeCap ・TruncatedReason)は移していない。
// 実データで結果が変わらないことは、engine/ の適合性試験(conformance)と golden が見る。

// withUpperPrune は枝刈りの有無を切り替えて f を回し、元へ戻す。
func withUpperPrune(t *testing.T, on bool, f func()) {
	t.Helper()
	orig := upperPruneEnabled
	upperPruneEnabled = on
	defer func() { upperPruneEnabled = orig }()
	f()
}

// --- 1. 枝刈りの有無で結果が同一(合成の入力) ---

// 乱数(固定のシード)で作った候補 ・KA ・受理帯 ・設定の組で、エンジンの出力が枝刈りの有無で同一。
// 受理帯は meaty(NMin ・Active)と一般の帯(Band。負の Lo ・幅 0 を含む)の両方を作る。
func TestUpperPrune_SameResults_Synthetic(t *testing.T) {
	rng := rand.New(rand.NewSource(5403))
	const cases = 3000
	pruned := 0
	for c := 0; c < cases; c++ {
		n := rng.Intn(9) // 0 ＝空の候補も含める
		moves := make([]Move, n)
		for i := range moves {
			moves[i] = Move{Name: string(rune('a' + i)), TotalFrames: 2 + rng.Intn(29)}
		}
		target := Target{Name: "t", Startup: 1 + rng.Intn(20), Active: 1 + rng.Intn(8)}
		opt := Options{
			AllowRepeat: rng.Intn(2) == 0,
			MaxFillers:  1 + rng.Intn(6),
			NMin:        rng.Intn(4),
		}
		ka := rng.Intn(120)
		if rng.Intn(6) == 0 {
			// MaxFillers 0(上限なし)。手数が予算 ÷ 最短まで伸びるため、KA を小さく抑える。
			opt.MaxFillers = 0
			ka = rng.Intn(30)
		}
		if rng.Intn(3) == 0 {
			opt.MaxResults = 1 + rng.Intn(20) // MaxResults で止まる位置も変わらないこと
		}
		if rng.Intn(3) == 0 {
			lo := -3 + rng.Intn(10)
			opt.Band = &NBand{Lo: lo, Hi: lo + rng.Intn(6)}
		}

		var want, got []Suggestion
		var wantStats, gotStats SearchStats
		var wantErr, gotErr error
		withUpperPrune(t, false, func() {
			want, wantStats, wantErr = SuggestContextWithStats(context.Background(), ka, moves, target, opt)
		})
		withUpperPrune(t, true, func() {
			got, gotStats, gotErr = SuggestContextWithStats(context.Background(), ka, moves, target, opt)
		})
		if (wantErr == nil) != (gotErr == nil) {
			t.Fatalf("case %d: 誤りの有無が変わった: off=%v on=%v", c, wantErr, gotErr)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("case %d: 枝刈りで結果が変わった: ka=%d moves=%v target=%+v opt=%+v band=%v\n off=%d 件 on=%d 件",
				c, ka, moves, target, opt, opt.Band, len(want), len(got))
		}
		if gotStats.Nodes > wantStats.Nodes {
			t.Fatalf("case %d: 枝刈りで節が増えた: off=%d on=%d", c, wantStats.Nodes, gotStats.Nodes)
		}
		if gotStats.Nodes < wantStats.Nodes {
			pruned++
		}
	}
	// 比べが空振りしていない(枝刈りが実際に効いた入力を含む)ことも主張する。
	if pruned == 0 {
		t.Fatal("枝刈りが効いた入力が 1 つも無い(比べになっていない)")
	}
	t.Logf("%d 件中 %d 件で枝刈りが節を減らした(結果はすべて同一)", cases, pruned)
}

// --- 1. 枝刈りの有無で結果が同一(実データ) ---

// --- 2. 節数の上限(エンジン) ---

// 上限ちょうどなら止まらず結果は上限なしと同じ。1 つ少ないと止まり、返る行は上限なしの行の先頭部分である。
func TestMaxNodes_Boundary(t *testing.T) {
	moves, target, opt := engineHeavyInput()
	const ka = 80
	full, fullStats, err := SuggestContextWithStats(context.Background(), ka, moves, target, opt)
	if err != nil {
		t.Fatal(err)
	}
	if fullStats.NodeCapReached {
		t.Fatal("上限なしで NodeCapReached が立った")
	}
	if len(full) == 0 || fullStats.Nodes < 100 {
		t.Fatalf("入力が軽すぎて境界を見られない: 行 %d ・節 %d", len(full), fullStats.Nodes)
	}

	opt.MaxNodes = fullStats.Nodes
	exact, exactStats, err := SuggestContextWithStats(context.Background(), ka, moves, target, opt)
	if err != nil {
		t.Fatal(err)
	}
	if exactStats.NodeCapReached || !reflect.DeepEqual(exact, full) {
		t.Errorf("上限ちょうど(%d)で止まった ／ 結果が変わった: reached=%v 行 %d / %d", opt.MaxNodes, exactStats.NodeCapReached, len(exact), len(full))
	}

	opt.MaxNodes = fullStats.Nodes - 1
	cut, cutStats, err := SuggestContextWithStats(context.Background(), ka, moves, target, opt)
	if err != nil {
		t.Fatalf("上限に当たったときは誤りにしない: %v", err)
	}
	if !cutStats.NodeCapReached {
		t.Errorf("上限 %d(全体 %d 節)で NodeCapReached が立たない", opt.MaxNodes, fullStats.Nodes)
	}
	if cutStats.Nodes > opt.MaxNodes {
		t.Errorf("上限を超えて節を訪れた: %d > %d", cutStats.Nodes, opt.MaxNodes)
	}
	if len(cut) > len(full) || !reflect.DeepEqual(cut, full[:len(cut)]) {
		t.Errorf("上限で止めた行が、上限なしの行の先頭部分になっていない(%d 行 / %d 行)", len(cut), len(full))
	}

	// 途中で止めても、それまでに見つかった行は返す(半分の上限で行が残る)。
	opt.MaxNodes = fullStats.Nodes / 2
	half, halfStats, err := SuggestContextWithStats(context.Background(), ka, moves, target, opt)
	if err != nil || !halfStats.NodeCapReached {
		t.Fatalf("半分の上限: err=%v reached=%v", err, halfStats.NodeCapReached)
	}
	if len(half) == 0 || len(half) >= len(full) || !reflect.DeepEqual(half, full[:len(half)]) {
		t.Errorf("半分の上限で、見つかった行の先頭部分を返していない: %d 行 / %d 行", len(half), len(full))
	}
}

// MaxNodes 0 以下は上限なし(既存の呼び出し ・DefaultOptions の振る舞いを変えない)。
func TestMaxNodes_ZeroMeansUnlimited(t *testing.T) {
	if DefaultOptions().MaxNodes != 0 {
		t.Fatalf("DefaultOptions は節数の上限を持たない(SP ・既存の呼び出しへ効かせない): %d", DefaultOptions().MaxNodes)
	}
	moves, target, opt := engineHeavyInput()
	for _, n := range []int{0, -1} {
		opt.MaxNodes = n
		_, st, err := SuggestContextWithStats(context.Background(), 80, moves, target, opt)
		if err != nil || st.NodeCapReached {
			t.Errorf("MaxNodes=%d: err=%v reached=%v", n, err, st.NodeCapReached)
		}
	}
}

// 上限に当たっていても、取り消しは今までどおり誤りで返る(取り消しが優先する)。
func TestMaxNodes_CancelStillWins(t *testing.T) {
	moves, target, opt := engineHeavyInput()
	opt.MaxNodes = 1 << 30
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, _, err := SuggestContextWithStats(ctx, 80, moves, target, opt)
	if err != context.Canceled || res != nil {
		t.Fatalf("取り消しが効かない: err=%v 行=%d", err, len(res))
	}
}
