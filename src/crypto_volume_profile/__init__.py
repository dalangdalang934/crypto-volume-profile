"""Zero-dependency Volume Profile (VPVR) and Turnover-Decayed Cost-Basis Chip Distribution."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Sequence


@dataclass(frozen=True)
class PriceGrid:
    min_price: float
    max_price: float
    step: float
    bins: int

    def price_at(self, index: int) -> float:
        return self.min_price + (index + 0.5) * self.step


@dataclass(frozen=True)
class VolumeProfileResult:
    mode: str
    poc: float
    val: float
    vah: float
    average_cost: float
    profit_ratio: float
    bins: list[dict[str, float]]


def build_price_grid(bars: Sequence[Mapping[str, float]], bins: int = 120) -> PriceGrid | None:
    if not bars or bins < 2:
        return None
    low = min(float(b["l"]) for b in bars)
    high = max(float(b["h"]) for b in bars)
    if high <= low:
        high = low * 1.001 if low > 0 else 1.0
    step = (high - low) / bins
    return PriceGrid(min_price=low, max_price=high, step=step, bins=bins)


def _triangle_weights(bar: Mapping[str, float], grid: PriceGrid) -> list[float]:
    out = [0.0] * grid.bins
    low, high, close = float(bar["l"]), float(bar["h"]), float(bar["c"])
    peak = (high + low + close) / 3.0
    first = max(0, min(grid.bins - 1, int((low - grid.min_price) // grid.step)))
    last = max(0, min(grid.bins - 1, int((high - grid.min_price) // grid.step)))
    if first == last:
        out[first] = 1.0
        return out
    total = 0.0
    for i in range(first, last + 1):
        px = grid.price_at(i)
        if px <= peak:
            w = 1.0 if peak <= low else (px - low) / (peak - low)
        else:
            w = 1.0 if high <= peak else (high - px) / (high - peak)
        out[i] = max(w, 0.02)
        total += out[i]
    for i in range(first, last + 1):
        out[i] /= total
    return out


def compute_distribution(
    bars: Sequence[Mapping[str, Any]],
    *,
    mode: str = "chips",
    bins: int = 120,
    turnover_bars: int = 30,
    value_area_ratio: float = 0.70,
) -> VolumeProfileResult | None:
    grid = build_price_grid(bars, bins=bins)
    if grid is None or not bars:
        return None
    avg_vol = sum(float(b["v"]) for b in bars) / len(bars) or 1.0
    dist = [0.0] * bins

    for bar in bars:
        vol = float(bar["v"])
        weights = _triangle_weights(bar, grid)
        if mode == "chips":
            decay = min(0.95, vol / (avg_vol * max(1, turnover_bars)))
            keep = 1.0 - decay
            for i in range(bins):
                dist[i] = dist[i] * keep + vol * weights[i]
        else:
            for i in range(bins):
                dist[i] += vol * weights[i]

    total = sum(dist)
    if total <= 0:
        return None
    poc_idx = max(range(bins), key=lambda i: dist[i])
    low_idx = high_idx = poc_idx
    covered = dist[poc_idx]
    target = total * value_area_ratio
    while covered < target and (low_idx > 0 or high_idx < bins - 1):
        down = dist[low_idx - 1] if low_idx > 0 else -1.0
        up = dist[high_idx + 1] if high_idx < bins - 1 else -1.0
        if up >= down:
            high_idx += 1
            covered += dist[high_idx]
        else:
            low_idx -= 1
            covered += dist[low_idx]

    last_close = float(bars[-1]["c"])
    profit_vol = 0.0
    weighted_px = 0.0
    for i in range(bins):
        px = grid.price_at(i)
        weighted_px += px * dist[i]
        if px <= last_close:
            profit_vol += dist[i]

    return VolumeProfileResult(
        mode=mode,
        poc=grid.price_at(poc_idx),
        val=grid.price_at(low_idx),
        vah=grid.price_at(high_idx),
        average_cost=weighted_px / total,
        profit_ratio=profit_vol / total,
        bins=[{"price": grid.price_at(i), "volume": dist[i], "share": dist[i] / total} for i in range(bins)],
    )


__all__ = ["PriceGrid", "VolumeProfileResult", "build_price_grid", "compute_distribution"]
