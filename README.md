# apollo-hunter-credit-planner

A small Go command-line tool for the question behind the comparison
[Apollo vs Hunter: Pricing, Credits, API and MCP Compared](https://www.onegtmlab.dev/tool-directory/compare/apollo-vs-hunter):
given a month of lookups, how many credits is that on each tool, and which published plan covers it at the lowest price?

It uses only what that page states. The page reads "Verified 25 Oct 2026"; this tool's numbers were written from a read of the page on
**28 Nov 2026**. Vendors change prices and limits, so check Apollo's and Hunter's own pricing pages before you buy anything.

## What it does

From the page:

- Apollo: 1 credit per matched person on enrichment (0 if nothing credit-consuming is found), 8 credits per mobile phone returned. Credits are
  per seat: Free 75 a month (900 a year on annual), Basic 2,500 a month (30,000 a year), Professional 4,000 a month (48,000 a year),
  Organization 72,000 a year with a 3-seat minimum and annual billing only. Seat prices per month: Basic $65 monthly or $49 annual,
  Professional $99 or $79, Organization $119 annual. Credits do not roll over.
- Hunter: 1 credit per email found, 0.5 credit per verified email (unknown results are free), Bulk Domain Search 1 credit per up to 10 emails.
  One credit pool per account, not per seat: Free 50, Starter 2,000 ($49 monthly or $34 annual), Growth 10,000 ($149 or $104),
  Scale 25,000 ($299 or $209) a month. No dedicated phone finder.

Two things the tool does that the page does not state, so you can discount them: it spreads Apollo's yearly credits evenly over 12 months, and it
treats Apollo Free as a single seat. Above Hunter's Scale pool it prints "price not stated" (Enterprise is a custom quote, and the prepaid
Data Platform is priced by a volume slider the page does not reproduce). Apollo lists no separate verification price, so verification is only
priced on Hunter.

## Use

```bash
go run ./cmd/apollo-hunter-credit-planner --matched 3000 --phones 100 --found 3000 --verified 3000 --unknown 400 --billing annual
go run ./cmd/apollo-hunter-credit-planner --matched 800 --found 800 --verified 800 --billing monthly --json
```

Flags: `--matched`, `--phones` (Apollo), `--found`, `--verified`, `--unknown`, `--bulk-domain` (Hunter), `--billing monthly|annual`,
`--max-seats`, `--json`.

## Test

```bash
go test ./...
sh examples/run.sh
```

The tests check each rule above (180 credits for 100 matched people plus 10 phones, 150 for 100 found plus 100 verified with unknowns free,
25 bulk-domain emails costing 3 credits, Organization needing 3 seats and annual billing, the smallest Hunter pool that fits, the
"price not stated" case). All counts in `examples/` are made up. MIT licensed.
