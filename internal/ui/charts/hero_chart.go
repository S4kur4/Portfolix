package charts

import (
	_ "embed"
	"math"
	"time"

	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	//go:embed neon_glow_h.kage
	neonGlowHSource string
	//go:embed neon_glow_v.kage
	neonGlowVSource string
	//go:embed dot_matrix.kage
	dotMatrixSource string

	neonGlowHShader = shader.MustCompile(neonGlowHSource)
	neonGlowVShader = shader.MustCompile(neonGlowVSource)
	dotMatrixShader = shader.MustCompile(dotMatrixSource)

	uGlowHSigma = neonGlowHShader.Uniform("Sigma")
	uGlowHStep  = neonGlowHShader.Uniform("Step")
	uGlowVSigma = neonGlowVShader.Uniform("Sigma")
	uGlowVStep  = neonGlowVShader.Uniform("Step")
	uGlowVSlope = neonGlowVShader.Uniform("Slope")

	uDotColor   = dotMatrixShader.Uniform("DotColor")
	uDotRadius  = dotMatrixShader.Uniform("DotRadius")
	uGridStep   = dotMatrixShader.Uniform("GridStep")
	uFadeTop    = dotMatrixShader.Uniform("FadeTop")
	uFadeBottom = dotMatrixShader.Uniform("FadeBottom")
)

// HeroChartData supplies the series and axis ticks for the Overview Hero Profit & Drawdown Chart.
type HeroChartData struct {
	Empty          bool
	EmptyMessage   string
	Dates          []string
	AxisTicks      []string
	ProfitSeries   []float32 // Signed unrealized P&L values (>= 0 浮盈, < 0 浮亏)
	DrawdownSeries []float32 // Drawdown values <= 0
	MaxDDLabel     string    // Optional legacy combined label
	MaxDDPrefix    string    // R6-N2: Muted prefix (e.g. "最大回撤 ")
	MaxDDValue     string    // R6-N2: Primary-ink 11px SemiBold value (e.g. "-3.42%")
	EndValueLabel  string
	FormatYAxis    func(cny float64) string // Optional compact right-hand Y-axis formatter
	ReducedMotion  bool
}

// ProfitPoint is one interpolated vertex along a sign-contiguous P&L segment.
type ProfitPoint struct {
	X float32
	V float32
}

// ProfitSignRun represents a contiguous >=0 (浮盈) or <0 (浮亏) segment bounded by exact linear zero crossings.
type ProfitSignRun struct {
	IsPos  bool
	Points []ProfitPoint
}

// SplitProfitSignRuns splits a P&L series into contiguous positive (>=0) and negative (<0) segments
// with exact linear zero-crossing vertices (1:1 parity with v0.1.15 ProfitAreaSeries.make & Design Spec §10.12).
func SplitProfitSignRuns(vals []float32, xAt func(int) float32) []ProfitSignRun {
	if len(vals) == 0 {
		return nil
	}
	var runs []ProfitSignRun
	start := 0
	for start < len(vals) {
		isPos := vals[start] >= 0
		end := start
		for end+1 < len(vals) && (vals[end+1] >= 0) == isPos {
			end++
		}
		pts := make([]ProfitPoint, 0, end-start+3)
		if start > 0 && vals[start] != 0 {
			v0, v1 := vals[start-1], vals[start]
			if denom := v0 - v1; denom != 0 {
				frac := v0 / denom
				x0, x1 := xAt(start-1), xAt(start)
				pts = append(pts, ProfitPoint{X: x0 + (x1-x0)*frac, V: 0})
			}
		}
		for i := start; i <= end; i++ {
			pts = append(pts, ProfitPoint{X: xAt(i), V: vals[i]})
		}
		if end+1 < len(vals) && vals[end] != 0 {
			v0, v1 := vals[end], vals[end+1]
			if denom := v0 - v1; denom != 0 {
				frac := v0 / denom
				x0, x1 := xAt(end), xAt(end+1)
				pts = append(pts, ProfitPoint{X: x0 + (x1-x0)*frac, V: 0})
			}
		}
		runs = append(runs, ProfitSignRun{IsPos: isPos, Points: pts})
		start = end + 1
	}
	return runs
}

// HeroChartState keeps hover and 220ms ease-out path morph state across frames (M-2).
type HeroChartState struct {
	HoverIndex  int // -1 when not hovering
	checkedGPU  bool
	accelerated bool
	tightHVals  *shader.Values
	tightVVals  *shader.Values
	wideHVals   *shader.Values
	wideVVals   *shader.Values
	dotBgVals   *shader.Values
	dotUpVals   *shader.Values
	dotDnVals   *shader.Values

	// M-2: Smooth 220ms curve morph interpolation state
	fromProfit   []float32
	fromDD       []float32
	targetProfit []float32
	targetDD     []float32
	curProfit    []float32
	curDD        []float32
	animStart    time.Time
	animating    bool
}

// NewHeroChartState initializes reusable shader uniform containers for a Hero Chart instance.
func NewHeroChartState() *HeroChartState {
	return &HeroChartState{
		HoverIndex:  -1,
		accelerated: true,
		tightHVals:  neonGlowHShader.NewValues(),
		tightVVals:  neonGlowVShader.NewValues(),
		wideHVals:   neonGlowHShader.NewValues(),
		wideVVals:   neonGlowVShader.NewValues(),
		dotBgVals:   dotMatrixShader.NewValues(),
		dotUpVals:   dotMatrixShader.NewValues(),
		dotDnVals:   dotMatrixShader.NewValues(),
	}
}

// DrawDotBanner renders a subtle 8px dot-matrix banner texture (used on AI header and About card).
func DrawDotBanner(p *ui.Painter, r ui.Rect, t theme.Tokens) {
	if !t.Texture || r.W <= 0 || r.H <= 0 {
		return
	}
	alpha := float32(0.14)
	if !t.Dark {
		alpha = 0.12
	}
	col := ui.RGBA(t.DotRGB[0], t.DotRGB[1], t.DotRGB[2], alpha)
	dotMatrixShader.Draw(p, r, shader.Options{
		Uniforms: map[string]any{
			"DotColor":   col,
			"DotRadius":  float32(1.05),
			"GridStep":   float32(8.0),
			"FadeTop":    float32(1.0),
			"FadeBottom": float32(0.15),
		},
	})
}

// HeroChart builds the dual-layer neon glow + OKX dot-matrix profit/drawdown chart widget.
// Returns the currently hovered data index (-1 if none).
func HeroChart(c *ui.Context, st *HeroChartState, data HeroChartData, t theme.Tokens) int {
	if st == nil {
		st = NewHeroChartState()
	}

	root := ui.Box(c).Fill()
	if data.Empty || len(data.ProfitSeries) < 2 {
		root.Cursor(ui.CursorDefault)
		st.HoverIndex = -1
		st.animating = false
		st.curProfit = nil
		st.curDD = nil
		st.targetProfit = nil
		st.targetDD = nil
		root.Draw(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + r.H*0.58
			dash := (&ui.Path{}).MoveTo(r.X+2, y).LineTo(r.X+r.W-2, y).Dash(0, 4, 4)
			p.StrokePath(dash, 1, t.Hair)
			msg := data.EmptyMessage
			if msg == "" {
				msg = "暂无收益与回撤数据 · 添加资产后开始记录快照"
			}
			sp := ui.Span{Text: msg, Size: 12, Weight: 500, Color: t.Mute}
			mw, mh := p.MeasureText(0, sp)
			p.RichText(r.X+(r.W-mw)/2, y-mh-10, 0, sp)
		})
		return -1
	}
	// P1-A: Crosshair cursor on interactive curve canvas when data is present.
	root.Cursor(ui.CursorCrosshair)

	// M-2: 220ms ease-out cubic path morph when switching time ranges (exempt when ReducedMotion).
	drawProfit, drawDD := st.resolveMorphedSeries(c, data.ProfitSeries, data.DrawdownSeries, data.ReducedMotion)

	// Track pointer hover to compute crosshair index across the plot width (excluding right Y-axis labels).
	const plotPadL = float32(2)
	const plotPadR = float32(52)
	prevHover := st.HoverIndex
	if px, _, ok := root.PointerPosition(); ok && root.Hovered() {
		bounds := root.Bounds()
		plotW := max(1, bounds.W-plotPadL-plotPadR)
		if bounds.W > plotPadL+plotPadR+4 {
			ratio := (px - plotPadL) / plotW
			if ratio < 0 {
				ratio = 0
			} else if ratio > 1 {
				ratio = 1
			}
			idx := int(math.Round(float64(ratio) * float64(len(data.ProfitSeries)-1)))
			st.HoverIndex = idx
		}
	} else {
		st.HoverIndex = -1
	}
	if st.HoverIndex != prevHover {
		c.AnimationFrame()
	}

	// Dual-Band Stacked Architecture (§10.12 NEW-2, 1:1 parity with v0.1.15 PerformanceRiskCard):
	// Upper Band (~68%): Unrealized P&L (浮盈 >= 0 above own ¥0 line in t.Up; 浮亏 < 0 below own ¥0 line in t.Down).
	// Lower Band (~25%): Independent Drawdown (<= 0 hanging from its own ¥0 ceiling in t.Down; NEVER collides with 浮亏!).
	rawMaxPnl := float32(0)
	rawMinPnl := float32(0)
	for _, v := range drawProfit {
		if v > rawMaxPnl {
			rawMaxPnl = v
		}
		if v < rawMinPnl {
			rawMinPnl = v
		}
	}
	hasLoss := rawMinPnl < -0.01
	hasProfit := rawMaxPnl > 0.01
	var maxPnl, minPnl float32
	if hasProfit {
		maxPnl = max(float32(10), rawMaxPnl*1.15)
		if hasLoss {
			minPnl = min(float32(-6), rawMinPnl*1.22)
		}
	} else if hasLoss {
		// R6-B2: Pure-loss portfolio anchors upper bound directly at ¥0 (no fabricated positive tick above zero).
		maxPnl = 0
		minPnl = min(float32(-10), rawMinPnl*1.20)
	} else {
		// Flat zero baseline: keep ¥0 at bottom of upper band with subtle headroom above.
		maxPnl = 10
		minPnl = 0
	}
	pnlSpan := max(float32(1), maxPnl-minPnl)

	rawMinDD := float32(0)
	for _, v := range drawDD {
		if v < rawMinDD {
			rawMinDD = v
		}
	}
	hasDD := rawMinDD < -0.01
	maxAbsDD := max(float32(10), float32(math.Abs(float64(rawMinDD)))*1.22)

	type dualGeom struct {
		pL, pR, pT, pB, bandGap float32
		plotW                   float32
		pnlTop, pnlH, pnlBot    float32
		pnlZeroY                float32
		ddTop, ddH, ddBot       float32
		xAt                     func(int) float32
		yP                      func(float32) float32
		yD                      func(float32) float32
	}

	buildGeom := func(r ui.Rect) dualGeom {
		g := dualGeom{pL: plotPadL, pR: plotPadR, pT: 14, pB: 20, bandGap: 10}
		g.plotW = max(1, r.W-g.pL-g.pR)
		innerH := max(52, r.H-g.pT-g.pB-g.bandGap)
		g.pnlTop = r.Y + g.pT
		g.pnlH = float32(math.Round(float64(innerH) * 0.68))
		g.pnlBot = g.pnlTop + g.pnlH
		g.ddTop = g.pnlBot + g.bandGap
		g.ddBot = r.Y + r.H - g.pB
		g.ddH = max(22, g.ddBot-g.ddTop)
		n := len(drawProfit)
		g.xAt = func(i int) float32 {
			return r.X + g.pL + (float32(i)/float32(n-1))*g.plotW
		}
		g.yP = func(v float32) float32 {
			return g.pnlTop + ((maxPnl-v)/pnlSpan)*g.pnlH
		}
		g.pnlZeroY = float32(math.Round(float64(g.yP(0))))
		g.yD = func(v float32) float32 {
			neg := float32(0)
			if v < 0 {
				neg = -v
			}
			return g.ddTop + (neg/maxAbsDD)*g.ddH
		}
		return g
	}

	buildRunPaths := func(g dualGeom) (posLines, negLines, posAreas, negAreas, ddActiveLines, ddZeroLines []ui.Path, ddArea ui.Path) {
		runs := SplitProfitSignRuns(drawProfit, g.xAt)
		for _, run := range runs {
			if len(run.Points) < 2 {
				continue
			}
			var line, area ui.Path
			for idx, pt := range run.Points {
				py := g.yP(pt.V)
				if idx == 0 {
					line.MoveTo(pt.X, py)
					area.MoveTo(pt.X, py)
				} else {
					line.LineTo(pt.X, py)
					area.LineTo(pt.X, py)
				}
			}
			lastPt := run.Points[len(run.Points)-1]
			firstPt := run.Points[0]
			area.LineTo(lastPt.X, g.pnlZeroY).LineTo(firstPt.X, g.pnlZeroY).Close()
			if run.IsPos {
				posLines = append(posLines, line)
				posAreas = append(posAreas, area)
			} else {
				negLines = append(negLines, line)
				negAreas = append(negAreas, area)
			}
		}
		// Split drawdown segments so flat 0% peak runs render in calm neutral mute (no green loss glow),
		// while genuine drawdown segments (< -0.01) light up in t.Down.
		const ddZeroEps = -0.01
		var curActive, curZero ui.Path
		inActive, inZero := false, false
		flushActive := func() {
			if inActive {
				ddActiveLines = append(ddActiveLines, curActive)
				curActive = ui.Path{}
				inActive = false
			}
		}
		flushZero := func() {
			if inZero {
				ddZeroLines = append(ddZeroLines, curZero)
				curZero = ui.Path{}
				inZero = false
			}
		}
		for i := 0; i < len(drawDD); i++ {
			x, y := g.xAt(i), g.yD(drawDD[i])
			if i == 0 {
				ddArea.MoveTo(x, y)
			} else {
				ddArea.LineTo(x, y)
				prevX, prevY := g.xAt(i-1), g.yD(drawDD[i-1])
				isFlatZero := drawDD[i-1] >= ddZeroEps && drawDD[i] >= ddZeroEps
				if isFlatZero {
					flushActive()
					if !inZero {
						curZero.MoveTo(prevX, prevY)
						inZero = true
					}
					curZero.LineTo(x, y)
				} else {
					flushZero()
					if !inActive {
						curActive.MoveTo(prevX, prevY)
						inActive = true
					}
					curActive.LineTo(x, y)
				}
			}
		}
		flushActive()
		flushZero()
		n := len(drawDD)
		if n >= 2 {
			ddArea.LineTo(g.xAt(n-1), g.ddTop).LineTo(g.xAt(0), g.ddTop).Close()
		}
		return
	}

	// Layer 1: Dual-band neutral dot matrices + sign-split clipped washes/dots + independent dashed ¥0 lines + X/Y axis labels.
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 40 || r.H < 60 {
			return
		}
		st.checkedGPU = true
		st.accelerated = p.Accelerated()
		g := buildGeom(r)
		_, _, posAreas, negAreas, _, _, ddArea := buildRunPaths(g)

		pnlBandRect := ui.Rect{X: r.X + g.pL, Y: g.pnlTop - 4, W: g.plotW, H: max(1, g.pnlH+4)}
		upRect := ui.Rect{X: r.X + g.pL, Y: g.pnlTop, W: g.plotW, H: max(1, g.pnlZeroY-g.pnlTop)}
		lossRect := ui.Rect{X: r.X + g.pL, Y: g.pnlZeroY, W: g.plotW, H: max(1, g.pnlBot-g.pnlZeroY)}
		ddBandRect := ui.Rect{X: r.X + g.pL, Y: g.ddTop, W: g.plotW, H: max(1, g.ddH)}

		drawDots := func(rect ui.Rect, col ui.Color, radius, fadeTop, fadeBot float32, vals *shader.Values) {
			if rect.W <= 1 || rect.H <= 1 {
				return
			}
			if p.Accelerated() {
				vals.
					Color(uDotColor, col).
					Float(uDotRadius, radius).
					Float(uGridStep, 8.0).
					Float(uFadeTop, fadeTop).
					Float(uFadeBottom, fadeBot)
				dotMatrixShader.Draw(p, rect, shader.Options{Values: vals})
				return
			}
			// Fast CPU rasterizer path (identically spaced 8px grid, <1ms in headless tests).
			d := radius * 2
			for y := rect.Y + 4; y < rect.Y+rect.H; y += 8 {
				tFrac := (y - rect.Y) / max(1, rect.H)
				fade := fadeTop + (fadeBot-fadeTop)*tFrac
				cCol := ui.RGBA(col.R, col.G, col.B, float32(col.A)/255.0*fade)
				for x := rect.X + 4; x < rect.X+rect.W; x += 8 {
					p.Fill(ui.Rect{X: x - radius, Y: y - radius, W: d, H: d}, cCol, radius)
				}
			}
		}

		if t.Texture {
			bgAlpha := float32(0.16)
			if t.Dark {
				bgAlpha = 0.22
			}
			bgCol := ui.RGBA(t.Mute.R, t.Mute.G, t.Mute.B, bgAlpha)
			drawDots(pnlBandRect, bgCol, 1.0, 1.0, 1.0, st.dotBgVals)
			drawDots(ddBandRect, bgCol, 1.0, 1.0, 1.0, st.dotBgVals)
		}

		washAlpha := float32(0.22)
		if t.Texture {
			washAlpha = 0.18
		}
		upDotAlpha := float32(0.58)
		dnDotAlpha := float32(0.52)
		if t.Dark {
			upDotAlpha = 0.72
			dnDotAlpha = 0.64
		}

		// Upper Band: Positive P&L (浮盈 >= 0)
		for i := range posAreas {
			if upRect.H <= 1 {
				continue
			}
			p.ClipPath(&posAreas[i], func() {
				p.Fill(upRect, t.Canvas, 0)
				p.FillGradient(upRect, ui.LinearGradient{
					From:  ui.RGBA(t.Up.R, t.Up.G, t.Up.B, washAlpha),
					To:    ui.RGBA(t.Up.R, t.Up.G, t.Up.B, 0.02),
					Angle: 180,
				}, 0)
				if t.Texture {
					drawDots(upRect, ui.RGBA(t.Up.R, t.Up.G, t.Up.B, upDotAlpha), 1.15, 1.0, 0.24, st.dotUpVals)
				}
			})
		}

		// Upper Band: Negative P&L (浮亏 < 0)
		for i := range negAreas {
			if lossRect.H <= 1 {
				continue
			}
			p.ClipPath(&negAreas[i], func() {
				p.Fill(lossRect, t.Canvas, 0)
				p.FillGradient(lossRect, ui.LinearGradient{
					From:  ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.02),
					To:    ui.RGBA(t.Down.R, t.Down.G, t.Down.B, washAlpha),
					Angle: 180,
				}, 0)
				if t.Texture {
					drawDots(lossRect, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, dnDotAlpha), 1.15, 0.30, 1.0, st.dotDnVals)
				}
			})
		}

		// Lower Band: Independent Drawdown (回撤 <= 0)
		if hasDD {
			p.ClipPath(&ddArea, func() {
				p.Fill(ddBandRect, t.Canvas, 0)
				p.FillGradient(ddBandRect, ui.LinearGradient{
					From:  ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.02),
					To:    ui.RGBA(t.Down.R, t.Down.G, t.Down.B, washAlpha),
					Angle: 180,
				}, 0)
				if t.Texture {
					drawDots(ddBandRect, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, dnDotAlpha), 1.15, 0.35, 1.0, st.dotDnVals)
				}
			})
		}

		// Independent dashed ¥0 baselines for Upper P&L Band & Lower Drawdown Band.
		pnlZeroLine := (&ui.Path{}).MoveTo(r.X+g.pL, g.pnlZeroY).LineTo(r.X+g.pL+g.plotW, g.pnlZeroY).Dash(0, 3, 4)
		p.StrokePath(pnlZeroLine, 1, t.Hair)
		ddZeroLine := (&ui.Path{}).MoveTo(r.X+g.pL, g.ddTop).LineTo(r.X+g.pL+g.plotW, g.ddTop).Dash(0, 3, 4)
		p.StrokePath(ddZeroLine, 1, t.Hair)

		// Compact right-hand Y-axis reference labels for both bands (R6-B2: zero-collision vertical spacing & no fabricated positive tick in pure-loss mode).
		if data.FormatYAxis != nil {
			yAxisRight := r.X + r.W - 2
			drawRightLabel := func(y float32, txt string) {
				if txt == "" {
					return
				}
				sp := ui.Span{Text: txt, Size: 9, Weight: 500, Color: t.Mute, Features: "tnum"}
				tw, th := p.MeasureText(0, sp)
				p.RichText(yAxisRight-tw, y-th/2, 0, sp)
			}
			zeroLbl := data.FormatYAxis(0)
			upperZeroY := max(g.pnlTop+4, min(g.pnlBot-4, g.pnlZeroY))
			if hasProfit && upperZeroY-(g.pnlTop+4) >= 12 {
				drawRightLabel(g.pnlTop+4, data.FormatYAxis(float64(maxPnl)))
			}
			drawRightLabel(upperZeroY, zeroLbl)
			upperBotY := g.pnlBot - 4
			if hasLoss && upperBotY-upperZeroY >= 12 {
				drawRightLabel(upperBotY, data.FormatYAxis(float64(minPnl)))
			}
			// Guarantee >=16px vertical clearance between upper-band bottom label (g.pnlBot-4) and lower-band ¥0 label (g.ddTop+5).
			lowerZeroY := g.ddTop + 5
			drawRightLabel(lowerZeroY, zeroLbl)
			if hasDD && (g.ddBot-2)-lowerZeroY >= 12 {
				drawRightLabel(g.ddBot-2, data.FormatYAxis(-float64(maxAbsDD)))
			}
		}

		// Date axis ticks along bottom (aligned to plotW).
		if len(data.AxisTicks) >= 2 {
			for idx, lbl := range data.AxisTicks {
				tx := r.X + g.pL + (float32(idx)/float32(len(data.AxisTicks)-1))*g.plotW
				sp := ui.Span{Text: lbl, Size: 9.5, Weight: 500, Color: t.Mute, Features: "tnum"}
				tw, th := p.MeasureText(0, sp)
				xPos := tx - tw/2
				if idx == 0 {
					xPos = tx
				} else if idx == len(data.AxisTicks)-1 {
					xPos = tx - tw
				}
				p.RichText(xPos, r.Y+r.H-th-2, 0, sp)
			}
		}
	})

	// Layer 2: True separable 2D Gaussian diffused neon glow (wide ambient bloom + tight neon bloom),
	// followed by Layer 3 crisp unblurred sign-colored curves, end-dot halo, annotations & dual-band hover crosshair.
	tightSlope, wideSlope := float32(0.75), float32(1.45)
	if t.Dark {
		tightSlope, wideSlope = 1.15, 2.25
	}
	st.wideHVals.Float(uGlowHSigma, 7.5).Float(uGlowHStep, 1.6)
	st.wideVVals.Float(uGlowVSigma, 7.5).Float(uGlowVStep, 1.6).Float(uGlowVSlope, wideSlope)
	st.tightHVals.Float(uGlowHSigma, 2.8).Float(uGlowHStep, 0.85)
	st.tightVVals.Float(uGlowVSigma, 2.8).Float(uGlowVStep, 0.85).Float(uGlowVSlope, tightSlope)

	if !st.checkedGPU {
		c.AnimationFrame()
	}

	root.Children(func() {
		if st.checkedGPU && st.accelerated {
			// Wide velvety ambient halo (2-pass separable Gaussian, ±19.2 DIPs)
			ui.Box(c).Absolute().Fill().IgnoreInput(true).Effect(neonGlowVShader.Effect(shader.Options{
				Values:          st.wideVVals,
				MaxSampleOffset: ui.Point{X: 0, Y: 20},
			})).Children(func() {
				ui.Box(c).Absolute().Fill().IgnoreInput(true).Effect(neonGlowHShader.Effect(shader.Options{
					Values:          st.wideHVals,
					MaxSampleOffset: ui.Point{X: 20, Y: 0},
				})).Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W < 40 || r.H < 60 || !p.Accelerated() {
						return
					}
					posLines, negLines, _, _, ddActiveLines, _, _ := buildRunPaths(buildGeom(r))
					for i := range posLines {
						p.StrokePath(&posLines[i], 3.4, t.Up)
					}
					for i := range negLines {
						p.StrokePath(&negLines[i], 3.4, t.Down)
					}
					if hasDD {
						for i := range ddActiveLines {
							p.StrokePath(&ddActiveLines[i], 2.2, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.80))
						}
					}
				})
			})

			// Tight inner neon aura (2-pass separable Gaussian, ±10.2 DIPs)
			ui.Box(c).Absolute().Fill().IgnoreInput(true).Effect(neonGlowVShader.Effect(shader.Options{
				Values:          st.tightVVals,
				MaxSampleOffset: ui.Point{X: 0, Y: 12},
			})).Children(func() {
				ui.Box(c).Absolute().Fill().IgnoreInput(true).Effect(neonGlowHShader.Effect(shader.Options{
					Values:          st.tightHVals,
					MaxSampleOffset: ui.Point{X: 12, Y: 0},
				})).Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W < 40 || r.H < 60 || !p.Accelerated() {
						return
					}
					posLines, negLines, _, _, ddActiveLines, _, _ := buildRunPaths(buildGeom(r))
					for i := range posLines {
						p.StrokePath(&posLines[i], 2.6, t.Up)
					}
					for i := range negLines {
						p.StrokePath(&negLines[i], 2.6, t.Down)
					}
					if hasDD {
						for i := range ddActiveLines {
							p.StrokePath(&ddActiveLines[i], 1.9, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.85))
						}
					}
				})
			})
		}

		// Layer 3: Crisp unblurred sign-colored curves + end dot + annotations & dual-band crosshair overlay.
		ui.Box(c).Absolute().Fill().IgnoreInput(true).Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 40 || r.H < 60 {
				return
			}
			g := buildGeom(r)
			posLines, negLines, _, _, ddActiveLines, ddZeroLines, _ := buildRunPaths(g)
			if !p.Accelerated() {
				widths := [4]float32{18, 12, 7.5, 4.5}
				alphas := [4]float32{0.04, 0.07, 0.12, 0.20}
				if t.Dark {
					alphas = [4]float32{0.07, 0.12, 0.20, 0.30}
				}
				for wi := range widths {
					for i := range posLines {
						p.StrokePath(&posLines[i], widths[wi], ui.RGBA(t.Up.R, t.Up.G, t.Up.B, alphas[wi]))
					}
					for i := range negLines {
						p.StrokePath(&negLines[i], widths[wi], ui.RGBA(t.Down.R, t.Down.G, t.Down.B, alphas[wi]))
					}
					if hasDD {
						for i := range ddActiveLines {
							p.StrokePath(&ddActiveLines[i], widths[wi]*0.78, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, alphas[wi]*0.80))
						}
					}
				}
			}
			for i := range posLines {
				p.StrokePath(&posLines[i], 2.4, t.Up)
			}
			for i := range negLines {
				p.StrokePath(&negLines[i], 2.4, t.Down)
			}
			// Flat 0% drawdown segments render as a calm neutral baseline (no misleading loss-green glow).
			ddZeroCol := ui.RGBA(t.Mute.R, t.Mute.G, t.Mute.B, 0.48)
			for i := range ddZeroLines {
				p.StrokePath(&ddZeroLines[i], 1.5, ddZeroCol)
			}
			if hasDD {
				for i := range ddActiveLines {
					p.StrokePath(&ddActiveLines[i], 1.8, ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.92))
				}
			}

			// End-point subtle halo + dot matching sign color
			endIdx := len(drawProfit) - 1
			endVal := drawProfit[endIdx]
			endCol := t.Up
			if endVal < -0.01 {
				endCol = t.Down
			} else if endVal <= 0.01 {
				endCol = t.Mute
			}
			ex, ey := g.xAt(endIdx), g.yP(endVal)
			p.FillPath((&ui.Path{}).Circle(ex, ey, 7.5), ui.RGBA(endCol.R, endCol.G, endCol.B, 0.22))
			endDot := (&ui.Path{}).Circle(ex, ey, 3.6)
			p.FillPath(endDot, endCol)
			p.StrokePath(endDot, 1.6, t.Canvas)

			if st.HoverIndex >= 0 && st.HoverIndex < len(drawProfit) {
				hx := g.xAt(st.HoverIndex)
				pv := drawProfit[st.HoverIndex]
				hyP := g.yP(pv)
				dv := drawDD[st.HoverIndex]
				hyD := g.yD(dv)
				cross := (&ui.Path{}).MoveTo(hx, g.pnlTop-4).LineTo(hx, g.ddBot+2).Dash(0, 3, 3)
				p.StrokePath(cross, 1, ui.RGBA(t.Mute.R, t.Mute.G, t.Mute.B, 0.75))

				pCol := t.Up
				if pv < -0.01 {
					pCol = t.Down
				} else if pv <= 0.01 {
					pCol = t.Mute
				}
				pDot := (&ui.Path{}).Circle(hx, hyP, 4.0)
				p.FillPath(pDot, pCol)
				p.StrokePath(pDot, 1.8, t.Canvas)

				dCol := t.Mute
				if dv < -0.01 {
					dCol = t.Down
				}
				dDot := (&ui.Path{}).Circle(hx, hyD, 3.2)
				p.FillPath(dDot, dCol)
				p.StrokePath(dDot, 1.6, t.Canvas)
				return
			}

			// Resting annotations: drawdown trough marker (unified jewel-dot style matching upper endpoint) + latest profit/loss label.
			if hasDD {
				troughIdx := 0
				minDD := drawDD[0]
				for i, v := range drawDD {
					if v < minDD {
						minDD = v
						troughIdx = i
					}
				}
				tx, ty := g.xAt(troughIdx), g.yD(minDD)
				p.FillPath((&ui.Path{}).Circle(tx, ty, 6.5), ui.RGBA(t.Down.R, t.Down.G, t.Down.B, 0.22))
				tDot := (&ui.Path{}).Circle(tx, ty, 3.2)
				p.FillPath(tDot, t.Down)
				p.StrokePath(tDot, 1.5, t.Canvas)
				if data.MaxDDPrefix != "" && data.MaxDDValue != "" {
					// R6-N2: Dual-span annotation — muted prefix (11px Medium) + primary-ink value (11px SemiBold tnum).
					spPre := ui.Span{Text: data.MaxDDPrefix, Size: 11, Weight: 500, Color: t.Mute}
					spVal := ui.Span{Text: data.MaxDDValue, Size: 11, Weight: 600, Color: t.Ink, Features: "tnum"}
					lw, lh := p.MeasureText(0, spPre, spVal)
					lx := min(r.X+g.pL+g.plotW-lw-4, tx+7)
					ly := min(g.ddBot-lh-1, ty-lh/2)
					p.RichText(lx, ly, 0, spPre, spVal)
				} else if data.MaxDDLabel != "" {
					sp := ui.Span{Text: data.MaxDDLabel, Size: 11, Weight: 600, Color: t.Ink, Features: "tnum"}
					lw, lh := p.MeasureText(0, sp)
					lx := min(r.X+g.pL+g.plotW-lw-4, tx+7)
					ly := min(g.ddBot-lh-1, ty-lh/2)
					p.RichText(lx, ly, 0, sp)
				}
			}
			if data.EndValueLabel != "" {
				// R6-N2: Unified 11px SemiBold primary-ink tnum matching MaxDDValue.
				sp := ui.Span{Text: data.EndValueLabel, Size: 11, Weight: 600, Color: t.Ink, Features: "tnum"}
				lw, lh := p.MeasureText(0, sp)
				ly := max(g.pnlTop+2, ey-lh-6)
				p.RichText(ex-lw-9, ly, 0, sp)
			}
		})
	})

	return st.HoverIndex
}

func seriesChanged(a, b []float32) bool {
	if len(a) != len(b) {
		return true
	}
	if len(a) == 0 {
		return false
	}
	mid := len(a) / 2
	return math.Abs(float64(a[0]-b[0])) > 0.01 ||
		math.Abs(float64(a[mid]-b[mid])) > 0.01 ||
		math.Abs(float64(a[len(a)-1]-b[len(b)-1])) > 0.01
}

func resampleSeries(src []float32, n int) []float32 {
	out := make([]float32, n)
	if len(src) == 0 || n == 0 {
		return out
	}
	if len(src) == 1 || n == 1 {
		for i := range out {
			out[i] = src[0]
		}
		return out
	}
	last := float32(len(src) - 1)
	for i := 0; i < n; i++ {
		pos := (float32(i) / float32(n-1)) * last
		lo := int(pos)
		hi := min(len(src)-1, lo+1)
		frac := pos - float32(lo)
		out[i] = src[lo] + (src[hi]-src[lo])*frac
	}
	return out
}

func (st *HeroChartState) resolveMorphedSeries(c *ui.Context, profit, dd []float32, reduced bool) ([]float32, []float32) {
	if reduced || len(profit) < 2 || len(dd) != len(profit) {
		st.animating = false
		st.targetProfit = append(st.targetProfit[:0], profit...)
		st.targetDD = append(st.targetDD[:0], dd...)
		st.curProfit = append(st.curProfit[:0], profit...)
		st.curDD = append(st.curDD[:0], dd...)
		return profit, dd
	}
	if seriesChanged(st.targetProfit, profit) || seriesChanged(st.targetDD, dd) {
		if len(st.curProfit) >= 2 && len(st.curDD) >= 2 {
			st.fromProfit = resampleSeries(st.curProfit, len(profit))
			st.fromDD = resampleSeries(st.curDD, len(dd))
			st.animStart = c.Now()
			st.animating = true
		} else {
			st.curProfit = append(st.curProfit[:0], profit...)
			st.curDD = append(st.curDD[:0], dd...)
		}
		st.targetProfit = append(st.targetProfit[:0], profit...)
		st.targetDD = append(st.targetDD[:0], dd...)
	}
	if !st.animating {
		return profit, dd
	}
	elapsed := c.Now().Sub(st.animStart)
	const dur = 220 * time.Millisecond
	if elapsed >= dur {
		st.animating = false
		st.curProfit = append(st.curProfit[:0], profit...)
		st.curDD = append(st.curDD[:0], dd...)
		return profit, dd
	}
	raw := float64(elapsed) / float64(dur)
	if raw < 0 {
		raw = 0
	}
	e := float32(1.0 - math.Pow(1.0-raw, 3))
	if len(st.curProfit) != len(profit) {
		st.curProfit = make([]float32, len(profit))
	}
	if len(st.curDD) != len(dd) {
		st.curDD = make([]float32, len(dd))
	}
	for i := range profit {
		st.curProfit[i] = st.fromProfit[i] + (profit[i]-st.fromProfit[i])*e
		st.curDD[i] = st.fromDD[i] + (dd[i]-st.fromDD[i])*e
	}
	c.AnimationFrame()
	return st.curProfit, st.curDD
}
