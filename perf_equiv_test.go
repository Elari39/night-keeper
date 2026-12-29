package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Reference implementations copied verbatim from the pre-perf linear versions.
// Equivalence tests compare optimized code against these exact outputs.

func referenceWrapCJK(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) []string {
	span := styleSpan(ui.Span{Text: text, Size: size, Weight: weight, Color: uiPaper, Font: fontSans})
	measure := func(s string) float64 {
		span.Text = s
		w, _ := pt.MeasureText(0, span)
		return float64(w)
	}
	if measure(text) <= maxWidth {
		return []string{text}
	}
	var out []string
	for _, paragraph := range strings.Split(text, "\n") {
		runes := []rune(paragraph)
		start := 0
		for start < len(runes) {
			for start < len(runes) && runes[start] == ' ' {
				start++
			}
			if start >= len(runes) {
				break
			}
			end := start + 1
			for end <= len(runes) && measure(string(runes[start:end])) <= maxWidth {
				end++
			}
			cut := end - 1
			if cut <= start {
				cut = start + 1
			}
			if cut < len(runes) && runes[cut-1] > ' ' && runes[cut] > ' ' &&
				runes[cut-1] < 0x2e80 && runes[cut] < 0x2e80 {
				for k := cut - 1; k > start; k-- {
					if runes[k] == ' ' {
						cut = k
						break
					}
				}
			}
			for cut < len(runes) && strings.ContainsRune("，。；：、！？）》」』%", runes[cut]) {
				cut++
			}
			if cut > len(runes) {
				cut = len(runes)
			}
			line := strings.TrimSpace(string(runes[start:cut]))
			if line != "" {
				out = append(out, line)
			}
			start = cut
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func referenceFitText(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) string {
	span := styleSpan(ui.Span{Text: text, Size: size, Weight: weight, Color: uiPaper, Font: fontSans})
	span.Text = text
	w, _ := pt.MeasureText(0, span)
	if float64(w) <= maxWidth {
		return text
	}
	runes := []rune(text)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		span.Text = string(runes) + "…"
		w, _ = pt.MeasureText(0, span)
		if float64(w) <= maxWidth {
			return span.Text
		}
	}
	return "…"
}

func TestWrapAndFitTextMatchLinearReference(t *testing.T) {
	texts := []string{
		"",
		"短文本",
		"   前置空格与中英文混排 Chinese and English mixed line wrapping with spaces   ",
		"这是一个非常长的中文句子用于验证标点不会孤立在行首，包括逗号、句号、顿号、括号（测试）以及「引号」和『双引号』的效果！",
		"Line one of text\n\nLine three after blank line with 多字节字符 mixed",
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA long unbroken latin word followed by text",
		"1234567890 0123456789 -25% ×0.85 → ×0.72",
	}
	for _, def := range upgradeDefs {
		texts = append(texts, def.desc, def.short, def.name)
	}
	for _, def := range weaponDefs {
		texts = append(texts, def.primary, def.ultimate, def.tagline)
	}
	for _, def := range heroDefs {
		texts = append(texts, def.desc, def.name+def.title+def.trait)
	}
	// Randomized synthetic strings combining CJK, Latin words, digits, spaces and punctuation.
	rng := rand.New(rand.NewPCG(7, 99))
	tokens := []string{"灯", "印", "夜", "行", " abc ", "XY", "12", "，", "。", "（", "）", "%", "、", " ", "「", "」", "\n"}
	for range 120 {
		var sb strings.Builder
		n := 10 + rng.IntN(90)
		for range n {
			sb.WriteString(tokens[rng.IntN(len(tokens))])
		}
		texts = append(texts, sb.String())
	}

	widths := []float64{36, 64, 96, 132, 180, 220, 272, 328, 500}
	sizes := []float32{13, 15, 18}
	measureOnPainter(t, func(pt *ui.Painter) {
		mismatches := 0
		for ti, s := range texts {
			for _, wd := range widths {
				for _, sz := range sizes {
					got := wrapCJK(pt, s, sz, 500, wd)
					want := referenceWrapCJK(pt, s, sz, 500, wd)
					if !slices.Equal(got, want) {
						mismatches++
						if mismatches <= 5 {
							t.Errorf("wrapCJK mismatch (text=%d width=%v size=%v):\n got=%q\nwant=%q", ti, wd, sz, got, want)
						}
					}
					gotF := fitText(pt, s, sz, 500, wd)
					wantF := referenceFitText(pt, s, sz, 500, wd)
					if gotF != wantF {
						mismatches++
						if mismatches <= 5 {
							t.Errorf("fitText mismatch: got %q, want %q", gotF, wantF)
						}
					}
				}
			}
		}
		if mismatches > 0 {
			t.Fatalf("total wrap/fit mismatches: %d", mismatches)
		}
	})
}

func TestCirclePointsBitIdenticalToOriginalFormula(t *testing.T) {
	pts := make([][2]float32, circleSegments+1)
	for _, tc := range [][3]float64{{100, 200, 24}, {640, 400, 95}, {10, 10, 2.5}, {500, 300, 250}} {
		cx, cy, r := tc[0], tc[1], tc[2]
		fillCirclePoints(pts, cx, cy, r)
		for i := range circleSegments + 1 {
			a := 2 * math.Pi * float64(i) / 72
			wx := float32(cx + r*math.Cos(a))
			wy := float32(cy + r*math.Sin(a))
			if pts[i][0] != wx || pts[i][1] != wy {
				t.Fatalf("circle point %d differs: got (%v,%v) want (%v,%v)", i, pts[i][0], pts[i][1], wx, wy)
			}
		}
	}
}

func TestInsertionSortActorsMatchesSliceStable(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 17))
	for trial := 0; trial < 30; trial++ {
		n := rng.IntN(45)
		a := make([]renderActor, n)
		for i := range a {
			// Quantised footY creates plenty of ties to test stability.
			a[i] = renderActor{footY: math.Round(rng.Float64() * 20), index: i}
		}
		b := append([]renderActor(nil), a...)
		insertionSortActors(a)
		sort.SliceStable(b, func(i, j int) bool { return b[i].footY < b[j].footY })
		if !slices.Equal(a, b) {
			t.Fatalf("trial %d insertionSort differs from sort.SliceStable", trial)
		}
	}
}
