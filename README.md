# go-fx-pipeline

Two small Go programs about moving and converting financial data, written with the standard library only (no external dependencies).

| Command | What it does |
|---------|--------------|
| `cmd/fxconvert` | Reads a sales CSV in local currencies and a table of FX rates, converts every row to USD, and prints the result as JSON. |
| `cmd/sentinel` | Pushes 1,000,000 synthetic transactions through a pool of 8 worker goroutines and writes the very large ones to an audit log. |

## fxconvert

Pipeline: parse CSV → parse dates → look up the FX rate → compute `net_sales_usd`.

How the rate is chosen:

1. The row's **scenario** selects a rate type (`Actuals` and forecasts use `Monthly2026`, `Budget` uses `Budget2026`).
2. The **calendar date** becomes a fiscal period. The fiscal year starts in July, so July 2025 is period 1 of FY2026 and is encoded as `2026001`.
3. The lookup key is `FROM_USD_PERIOD_RATETYPE`, for example `EUR_USD_2026001_Monthly2026`. Rows with no matching rate are logged and left unconverted.

Run it on the bundled synthetic sample (the numbers are made up):

```bash
go run ./cmd/fxconvert testdata/sample_sales.csv testdata/sample_fx.csv
```

To run it on your own data, pass two paths, or put the files in `data/` and run with no arguments:

```bash
go run ./cmd/fxconvert data/CSI_Sales.csv "data/Global FX Rates.csv"
```

Expected columns:

- Sales: `Scenario, Market, FromCurrency, Net Sales Local, Calendar Date (e.g. 1-Jul-25), Product`
- FX rates: `Overall FX Rate, From Currency, To Currency, Fiscal Year/Period, Rate Type`

Note: the output prints only the first two converted rows. It is a sketch, not a full report writer yet.

## sentinel

A producer goroutine feeds a buffered channel, 8 workers consume it, and **one dedicated writer goroutine** owns the output file. Workers never write to the file themselves, because `bufio.Writer` is not safe for concurrent use.

```bash
go run ./cmd/sentinel          # about half a second on a laptop
go run -race ./cmd/sentinel    # clean under the race detector
```

It writes `audit_log.csv` containing one line for every transaction above 990,000 (exactly 10,000 lines).

## Tests

```bash
go test ./...
```

Covers date parsing and the fiscal-period calculation.

## Notes

- Real datasets are excluded by `.gitignore` (`data/`). Only the synthetic files in `testdata/` are committed.
- Conversion uses `float64`. For real financial work, switch to integer minor units or a decimal type.
