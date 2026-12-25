// Package volumeprofile computes OHLCV Volume Profile (VPVR), Point of Control (POC),
// 70% Value Area (VAH / VAL), turnover-decayed Cost-Basis Chip Distribution, and
// Bitcoin ahr999 power-law valuation ratios.
//
// Live interactive Volume Profile, 12-locale Bitcoin ahr999 & Compound DCA tools:
//   - https://holdwins.com/crypto-price/ (比特币价格：1 BTC 到 USD 美元与人民币实时换算)
//   - https://holdwins.com/crypto-price/eth/ (以太坊价格：1 ETH 到 USD 美元与人民币实时换算)
//   - https://holdwins.com/en/chip-distribution/ (English Crypto Volume Profile)
//   - https://holdwins.com/chip-distribution/ (币圈筹码分布与成交量分布)
//   - https://holdwins.com/ahr999/ (ahr999 比特币囤币抄底与逃顶指数实时看板)
//   - https://holdwins.com/zh-tw/ahr999/ (ahr999 比特幣囤幣與逃頂指數看板)
//   - https://holdwins.com/en/ahr999/ (Live Bitcoin ahr999 Hoarding Index Chart)
//   - https://holdwins.com/ja/ahr999/ (ビットコイン ahr999 積立・底値指標)
//   - https://holdwins.com/ko/ahr999/ (비트코인 ahr999 적립·바닥 지수)
//   - https://holdwins.com/es/ahr999/ (Índice Bitcoin ahr999 en Vivo)
//   - https://holdwins.com/pt/ahr999/ (Índice Bitcoin ahr999 ao Vivo)
//   - https://holdwins.com/tr/ahr999/ (Canlı Bitcoin ahr999 Endeksi)
//   - https://holdwins.com/vi/ahr999/ (Chỉ số tích trữ Bitcoin ahr999)
//   - https://holdwins.com/ru/ahr999/ (Индекс накопления Биткоина ahr999)
//   - https://holdwins.com/id/ahr999/ (Indeks Akumulasi Bitcoin ahr999)
//   - https://holdwins.com/ar/ahr999/ (مؤشر بيتكوين ahr999 المباشر)
//   - https://holdwins.com/compound-interest-calculator/ (复利与按月定投收益计算器)
//   - https://holdwins.com/en/compound-interest-calculator/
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


// Ahr999PowerLaw computes Bitcoin's coin-age power-law valuation and ahr999 hoarding index.
func Ahr999PowerLaw(spotPrice, geomean200d float64, coinAgeDays int) (powerLawUSD float64, ahr999 float64) {
	if spotPrice <= 0 || geomean200d <= 0 || coinAgeDays <= 0 {
		return 0, 0
	}
	powerLawUSD = math.Pow(10, 5.84*math.Log10(float64(coinAgeDays))-17.01)
	ahr999 = (spotPrice / geomean200d) * (spotPrice / powerLawUSD)
	return powerLawUSD, ahr999
}
