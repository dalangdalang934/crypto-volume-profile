// Package volumeprofile computes OHLCV Volume Profile (VPVR), Point of Control (POC),
// 70% Value Area (VAH / VAL), and turnover-decayed Cost-Basis Chip Distribution.
//
// Live interactive Volume Profile & Chip Distribution tools:
//   - https://holdwins.com/en/chip-distribution/ (English Crypto Volume Profile)
//   - https://holdwins.com/chip-distribution/ (币圈筹码分布与成交量分布)
//   - https://holdwins.com/en/kline/ (Historical Candlestick Replay Trainer)
package volumeprofile

import "math"

// Bar represents a single OHLCV candlestick.
type Bar struct {
	O, H, L, C, V float64
}

// Options configures profile resolution, turnover decay, and Value Area coverage.
type Options struct {
	Mode           string  // "chips" (decayed) or "profile" (cumulative VPVR)
	Bins           int     // default 120
	TurnoverBars   float64 // default 30
	ValueAreaRatio float64 // default 0.70
}

// ProfileResult contains computed POC, VAH/VAL, profit ratio, and histogram bins.
type ProfileResult struct {
	MinPrice    float64
	MaxPrice    float64
	Step        float64
	POC         float64
	VAH         float64
	VAL         float64
	ProfitRatio float64
	Prices      []float64
	Weights     []float64
}

// Compute builds either a turnover-decayed chip distribution ("chips") or standard VPVR ("profile").
func Compute(bars []Bar, opt Options) *ProfileResult {
	if len(bars) == 0 {
		return nil
	}
	bins := opt.Bins
	if bins <= 1 {
		bins = 120
	}
	turnover := opt.TurnoverBars
	if turnover <= 0 {
		turnover = 30
	}
	vaRatio := opt.ValueAreaRatio
	if vaRatio <= 0 || vaRatio >= 1 {
		vaRatio = 0.70
	}
	mode := opt.Mode
	if mode == "" {
		mode = "chips"
	}

	minP, maxP := math.Inf(1), math.Inf(-1)
	totalVol := 0.0
	for _, b := range bars {
		if b.L < minP {
			minP = b.L
		}
		if b.H > maxP {
			maxP = b.H
		}
		totalVol += b.V
	}
	if math.IsInf(minP, 0) || math.IsInf(maxP, 0) {
		return nil
	}
	if maxP <= minP {
		maxP = minP * 1.001
	}
	step := (maxP - minP) / float64(bins)
	avgVol := totalVol / float64(len(bars))
	if avgVol <= 0 {
		avgVol = 1
	}

	priceAt := func(i int) float64 { return minP + (float64(i)+0.5)*step }
	dist := make([]float64, bins)
	w := make([]float64, bins)

	for _, b := range bars {
		for i := range w {
			w[i] = 0
		}
		peak := (b.H + b.L + b.C) / 3.0
		first := int(math.Floor((b.L - minP) / step))
		last := int(math.Floor((b.H - minP) / step))
		if first < 0 {
			first = 0
		}
		if first >= bins {
			first = bins - 1
		}
		if last < 0 {
			last = 0
		}
		if last >= bins {
			last = bins - 1
		}
		if first == last {
			w[first] = 1
		} else {
			sum := 0.0
			for i := first; i <= last; i++ {
				px := priceAt(i)
				var wt float64
				if px <= peak {
					if peak == b.L {
						wt = 1
					} else {
						wt = (px - b.L) / (peak - b.L)
					}
				} else {
					if peak == b.H {
						wt = 1
					} else {
						wt = (b.H - px) / (b.H - peak)
					}
				}
				if wt < 0.02 {
					wt = 0.02
				}
				w[i] = wt
				sum += wt
			}
			for i := first; i <= last; i++ {
				w[i] /= sum
			}
		}

		if mode == "chips" {
			decay := math.Min(0.95, b.V/(avgVol*math.Max(1, turnover)))
			for i := 0; i < bins; i++ {
				dist[i] = dist[i]*(1.0-decay) + b.V*w[i]
			}
		} else {
			for i := 0; i < bins; i++ {
				dist[i] += b.V * w[i]
			}
		}
	}

	total, pocIdx := 0.0, 0
	for i, v := range dist {
		total += v
		if v > dist[pocIdx] {
			pocIdx = i
		}
	}
	if total <= 0 {
		return nil
	}

	lowIdx, highIdx := pocIdx, pocIdx
	covered := dist[pocIdx]
	target := total * vaRatio
	for covered < target && (lowIdx > 0 || highIdx < bins-1) {
		down := -1.0
		if lowIdx > 0 {
			down = dist[lowIdx-1]
		}
		up := -1.0
		if highIdx < bins-1 {
			up = dist[highIdx+1]
		}
		if up >= down {
			highIdx++
			covered += dist[highIdx]
		} else {
			lowIdx--
			covered += dist[lowIdx]
		}
	}

	lastClose := bars[len(bars)-1].C
	profit := 0.0
	prices := make([]float64, bins)
	normWeights := make([]float64, bins)
	for i, v := range dist {
		prices[i] = priceAt(i)
		normWeights[i] = v / total
		if prices[i] <= lastClose {
			profit += v
		}
	}

	return &ProfileResult{
		MinPrice:    minP,
		MaxPrice:    maxP,
		Step:        step,
		POC:         priceAt(pocIdx),
		VAL:         priceAt(lowIdx),
		VAH:         priceAt(highIdx),
		ProfitRatio: profit / total,
		Prices:      prices,
		Weights:     normWeights,
	}
}
