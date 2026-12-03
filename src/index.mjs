/**
 * Zero-dependency Volume Profile (VPVR) & Decayed Cost-Basis Chip Distribution
 * over OHLCV candlestick arrays, including POC and 70% Value Area (VAH / VAL).
 *
 * Live interactive chart: https://holdwins.com/chip-distribution/
 */

export function buildPriceGrid(bars, bins = 120) {
  let min = Infinity;
  let max = -Infinity;
  for (const bar of bars) {
    if (bar.l < min) min = bar.l;
    if (bar.h > max) max = bar.h;
  }
  if (!Number.isFinite(min) || !Number.isFinite(max)) return null;
  if (max <= min) max = min * 1.001;
  const step = (max - min) / bins;
  return { min, max, step, bins, priceAt: (i) => min + (i + 0.5) * step };
}

function triangleWeights(bar, grid, out) {
  out.fill(0);
  const peak = (bar.h + bar.l + bar.c) / 3;
  const first = Math.max(0, Math.min(grid.bins - 1, Math.floor((bar.l - grid.min) / grid.step)));
  const last = Math.max(0, Math.min(grid.bins - 1, Math.floor((bar.h - grid.min) / grid.step)));
  if (first === last) {
    out[first] = 1;
    return;
  }
  let sum = 0;
  for (let i = first; i <= last; i++) {
    const px = grid.priceAt(i);
    const w = px <= peak
      ? (peak === bar.l ? 1 : (px - bar.l) / (peak - bar.l))
      : (peak === bar.h ? 1 : (bar.h - px) / (bar.h - peak));
    out[i] = Math.max(w, 0.02);
    sum += out[i];
  }
  for (let i = first; i <= last; i++) out[i] /= sum;
}

/**
 * Compute Volume Profile or Turnover-Decayed Chip Distribution.
 *
 * @param {Array<{o:number, h:number, l:number, c:number, v:number}>} bars
 * @param {Object} [options]
 * @param {'chips'|'profile'} [options.mode='chips']
 * @param {number} [options.bins=120]
 * @param {number} [options.turnoverBars=30]
 * @param {number} [options.valueAreaRatio=0.7]
 */
export function computeDistribution(bars, {
  mode = 'chips',
  bins = 120,
  turnoverBars = 30,
  valueAreaRatio = 0.7,
} = {}) {
  const grid = buildPriceGrid(bars, bins);
  if (!grid || !bars.length) return null;

  const avgVol = bars.reduce((s, b) => s + b.v, 0) / bars.length || 1;
  const dist = new Float64Array(bins);
  const weights = new Float64Array(bins);

  for (const bar of bars) {
    triangleWeights(bar, grid, weights);
    if (mode === 'chips') {
      const decay = Math.min(0.95, bar.v / (avgVol * Math.max(1, turnoverBars)));
      for (let i = 0; i < bins; i++) {
        dist[i] = dist[i] * (1 - decay) + bar.v * weights[i];
      }
    } else {
      for (let i = 0; i < bins; i++) {
        dist[i] += bar.v * weights[i];
      }
    }
  }

  let total = 0;
  let pocIdx = 0;
  for (let i = 0; i < bins; i++) {
    total += dist[i];
    if (dist[i] > dist[pocIdx]) pocIdx = i;
  }

  // Expand outward from POC until valueAreaRatio (default 70%) of volume is covered
  let lowIdx = pocIdx;
  let highIdx = pocIdx;
  let covered = dist[pocIdx];
  const target = total * valueAreaRatio;
  while (covered < target && (lowIdx > 0 || highIdx < bins - 1)) {
    const nextDown = lowIdx > 0 ? dist[lowIdx - 1] : -1;
    const nextUp = highIdx < bins - 1 ? dist[highIdx + 1] : -1;
    if (nextUp >= nextDown) {
      highIdx++;
      covered += dist[highIdx];
    } else {
      lowIdx--;
      covered += dist[lowIdx];
    }
  }

  const lastClose = bars[bars.length - 1].c;
  let profitVolume = 0;
  for (let i = 0; i < bins; i++) {
    if (grid.priceAt(i) <= lastClose) profitVolume += dist[i];
  }

  return {
    mode,
    bins: Array.from({ length: bins }, (_, i) => ({
      price: grid.priceAt(i),
      volume: dist[i],
      share: total > 0 ? dist[i] / total : 0,
    })),
    pocPrice: grid.priceAt(pocIdx),
    valPrice: grid.min + lowIdx * grid.step,
    vahPrice: grid.min + (highIdx + 1) * grid.step,
    profitRatio: total > 0 ? profitVolume / total : 0,
  };
}
