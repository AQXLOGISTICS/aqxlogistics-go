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
| **India** (`IN`) | **`$9.50 / kg`** (`$8.50 / kg` at `30+ kg`) | `$15.50 / kg` |
| **Canada** (`CA`) | **`$10.50 / kg`** | `$15.50 / kg` |
| **Australia & New Zealand** (`AU, NZ`) | **`$11.00 / kg`** | `$15.50 / kg` |
| **Singapore & Malaysia** (`SG, MY`) | **`$11.90 / kg`** | `$15.50 / kg` |
| **Pakistan & Bangladesh** (`PK, BD`) | **`$16.90 / kg`** (`$15.90 / kg` at `30+ kg`) | `$16.90 / kg` |
