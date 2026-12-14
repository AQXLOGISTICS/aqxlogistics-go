# `aqxlogistics-go` — Official Go SDK for AQX Logistics

[![Go Reference](https://pkg.go.dev/badge/github.com/AQXLOGISTICS/aqxlogistics-go.svg)](https://pkg.go.dev/github.com/AQXLOGISTICS/aqxlogistics-go)

Official zero-dependency Go SDK for **[AQX Logistics](https://aqxlogistics.com)** (*Herbiflix LLC*, `309 E Arbor Vitae St, Unit A, Inglewood, CA 90301` LAX export hub · D-U-N-S `#138809753` · 17TRACK Official Carrier `#10154`).

- **Homepage:** https://aqxlogistics.com
- **Developer Portal & Docs:** https://aqxlogistics.com/developers
- **OpenAPI 3.0.3 Spec:** https://aqxlogistics.com/openapi.json
- **Streamable-HTTP MCP Server:** `https://aqxlogistics.com/api/mcp` (`/.well-known/mcp.json`)
- **Python SDK & CLI (PyPI):** https://pypi.org/project/aqxlogistics/
- **MCP Server (PyPI & Official MCP Registry):** https://pypi.org/project/aqx-shipping-rates-mcp/

## Install

```bash
go get github.com/AQXLOGISTICS/aqxlogistics-go@v1.0.0
```

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"

	aqx "github.com/AQXLOGISTICS/aqxlogistics-go"
)

func main() {
	client := aqx.NewClient()
	ctx := context.Background()

	// Single quote (e.g. 23 kg US-to-Canada consolidation at $10.50/kg)
	quote, err := client.Quote(ctx, aqx.QuoteRequest{
		Country: "CA",
		Weight:  23.0,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(quote)

	// Multi-corridor batch quote (POST /api/v1/public/quote/batch)
	batch, err := client.QuoteBatch(ctx, []aqx.QuoteRequest{
		{Country: "DE", Weight: 10.0},
		{Country: "AU", Weight: 15.0},
		{Country: "SA", Weight: 25.0},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(batch)
}
```

## Verified 2027 Commercial Express Tiers (`8.0+ kg`, `$0` Multi-Box Consolidation)

| Region / Corridor | `8.0+ kg` Express Rate | Standard `< 8.0 kg` (`$31.00` min) |
| :--- | :--- | :--- |
| **GCC, United Kingdom & Hong Kong** (`SA, AE, KW, QA, BH, OM, GB, HK`) | **`$8.50 / kg`** | `$15.50 / kg` |
| **European Union** (`DE, FR, ES, NL, SE, PT`) | **`$9.00 / kg`** | `$15.50 / kg` |
| **India** (`IN`) | **`$9.50 / kg`** (`$8.50 / kg` at `15+ kg`) | `$15.50 / kg` |
| **Canada** (`CA`) | **`$10.50 / kg`** | `$15.50 / kg` |
| **Australia & New Zealand** (`AU, NZ`) | **`$11.00 / kg`** | `$15.50 / kg` |
| **Singapore & Malaysia** (`SG, MY`) | **`$11.90 / kg`** | `$15.50 / kg` |
| **Pakistan & Bangladesh** (`PK, BD`) | **`$16.90 / kg`** (`$15.90 / kg` at `15+ kg`) | `$16.90 / kg` |

## 23-Country Live Rate Portals & Multi-Box Consolidation Benchmarks

All rates below reflect zero-auth public tariffs (`GET https://aqxlogistics.com/api/v1/public/quote`) from our Los Angeles (LAX) export facility (`Herbiflix LLC`, `309 E Arbor Vitae St, Unit A, Inglewood, CA 90301`, `D-U-N-S #138809753`, `17TRACK Official Carrier #10154`, `$0` monthly fee, `$0` inbound box fee, `$0` multi-box consolidation, 30 days free storage):

- **Interactive Calculator & Forwarder Matrix:** [23-Country Shipping Calculator](https://aqxlogistics.com/shipping-calculator) · [9-Forwarder Fee Comparison](https://aqxlogistics.com/compare-us-package-forwarders) · [Corporate Verification & Reviews](https://aqxlogistics.com/reviews)
- **Australia (`$11.00/kg` at `8.0+ kg` — `15 kg = $165`, `20 kg = $220`, `25 kg = $275`):** [USA to Australia Shipping Portal](https://aqxlogistics.com/destinations/australia) · [Heavy 15–25 kg Auto-Parts Consolidation vs Stackry/MyUS/Shipito](https://aqxlogistics.com/blog/rockauto-summit-racing-australia-5-box-consolidation-fee-comparison-stackry-shipito-myus-2027)
- **Germany & Europe (`$9.00/kg` at `8.0+ kg`, EU PPWR Compliant):** [USA to Germany Portal](https://aqxlogistics.com/destinations/germany) · [RockAuto EU PPWR Multi-Box Consolidation Guide](https://aqxlogistics.com/blog/rockauto-eu-shipping-stop-ppwr-how-to-still-order-to-europe)
- **United Kingdom & Northern Ireland (`$8.50/kg` at `8.0+ kg`, `$0` 4–5 Box Merge):** [USA to UK Portal](https://aqxlogistics.com/destinations/united-kingdom) · [Best US Package Forwarder to UK ($0 Consolidation vs LNPcargo/Viabox/Ship7/Stackry/MyUS)](https://aqxlogistics.com/blog/best-us-package-forwarder-to-uk-reddit-comparison-2026)
- **Canada (`$10.50/kg` at `8.0+ kg`; custom B2B `50+ kg` from `$8.50/kg`):** [USA to Canada Portal](https://aqxlogistics.com/destinations/canada) · [Heavy 5-Box Consolidation to Canada (`20–25 kg` & `100–125 kg` Air Cargo vs Stackry & LTL)](https://aqxlogistics.com/blog/rockauto-shipping-to-canada-5-box-consolidation-fee-comparison-shippsy-crossborderpickups-stackry-2027)
