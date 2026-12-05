# crypto-volume-profile

Zero-dependency **Python** & **JavaScript (ESM)** library to compute **Volume Profile (VPVR)**, **Point of Control (POC)**, **70% Value Area (`VAH` / `VAL`)**, and **turnover-decayed Cost-Basis Chip Distribution (筹码分布)** directly from standard OHLCV candlestick arrays.

- **Live Interactive Tool (English)**: [Crypto Volume Profile & Cost Distribution (`holdwins.com/en/chip-distribution/`)](https://holdwins.com/en/chip-distribution/)
- **在线筹码分布图表（中文）**: [币圈筹码分布 (`holdwins.com/chip-distribution/`)](https://holdwins.com/chip-distribution/)
- **Candlestick Practice**: [Kline Trainer (EN)](https://holdwins.com/en/kline/) · [K 线盘感训练器](https://holdwins.com/kline/)
- **Reading Guide**: [K 线图与成交密集区怎么看](https://holdwins.com/guides/how-to-read-kline/)

---

## Python Installation & Quick Start

```bash
pip install crypto-volume-profile
```

```python
from crypto_volume_profile import compute_distribution

res = compute_distribution(bars, mode="profile", bins=120)
print(res.poc, res.val, res.vah)
```

---

## Model Overview

1. **Triangular Intrabar Spread**: Each bar's volume is distributed across `[low, high]` using a triangular density peaking at the typical price `(H + L + C) / 3`.
2. **Volume Profile Mode (`mode: 'profile'`)**: Accumulates raw volume across price bins without decay, then expands outward from the **POC** bin until 70% of total volume is enclosed (`VAL` to `VAH`).
3. **Chip Distribution Mode (`mode: 'chips'`)**: Applies per-bar turnover decay `min(0.95, V / (avgV × turnoverBars))` before adding new volume, modeling how older positions turn over as fresh volume trades at newer price levels, and computes `profitRatio` (fraction of estimated holdings below current close).

## Usage

```js
import { computeDistribution } from './src/index.mjs';

const bars = [
  { o: 95000, h: 96200, l: 94500, c: 95800, v: 12400 },
  { o: 95800, h: 97400, l: 95500, c: 97100, v: 18900 },
  { o: 97100, h: 97800, l: 96300, c: 96800, v: 15100 },
];

const chips = computeDistribution(bars, { mode: 'chips', bins: 60, turnoverBars: 30 });
console.log({
  pocPrice: chips.pocPrice,
  valPrice: chips.valPrice,
  vahPrice: chips.vahPrice,
  profitRatioPct: (chips.profitRatio * 100).toFixed(1) + '%',
});
```

## Related Open Tools by HoldWins

- [Crypto Chip Distribution & Cost-Basis Visualizer](https://holdwins.com/chip-distribution/)
- [Historical Kline Candlesticks Trainer](https://holdwins.com/en/kline/) · [中文版](https://holdwins.com/kline/)
- [Perpetual Futures OI & Funding Monitor](https://holdwins.com/en/market-intel/) · [合约异动监测](https://holdwins.com/market-intel/)
- [Perpetual Futures PnL & Liquidation Calculator](https://holdwins.com/en/futures-calculator/)

## License

MIT © [HoldWins](https://holdwins.com)

---

## Go Module Installation (`pkg.go.dev`)

```bash
go get github.com/dalangdalang934/crypto-volume-profile@latest
```

```go
import "volumeprofile" // github.com/dalangdalang934/crypto-volume-profile

prof := volumeprofile.Compute(bars, volumeprofile.Options{Mode: "chips", Bins: 120, ValueAreaRatio: 0.70})
```

- **Go Module (`pkg.go.dev`)**: [https://pkg.go.dev/github.com/dalangdalang934/crypto-volume-profile](https://pkg.go.dev/github.com/dalangdalang934/crypto-volume-profile)
- **Live Market Positioning**: [Futures Open Interest & Funding Monitor](https://holdwins.com/en/market-intel/) · [合约持仓异动监测](https://holdwins.com/market-intel/)
