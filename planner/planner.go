// Package planner turns a monthly lookup workload into credits and the
// cheapest published plan, for Apollo (per-seat credits) and Hunter (one
// credit pool per account).
//
// Every number below comes from the OneGTMLab comparison page
// https://www.onegtmlab.dev/tool-directory/compare/apollo-vs-hunter
// (the page reads "Verified 25 Oct 2026"; read for this tool on 28 Nov 2026).
// Vendors change prices and limits: check their own pricing pages first.
package planner

import (
	"errors"
	"fmt"
	"math"
)

// PageVerified is the date printed on the source page; ReadOn is when these
// numbers were copied from it.
const (
	PageVerified = "25 Oct 2026"
	ReadOn       = "28 Nov 2026"
	SourcePage   = "https://www.onegtmlab.dev/tool-directory/compare/apollo-vs-hunter"
)

// Rules the page states.
const (
	ApolloCreditsPerMatchedPerson = 1.0 // enrichment, 0 if nothing credit-consuming is found
	ApolloCreditsPerMobile        = 8.0 // per phone returned
	HunterCreditsPerEmailFound    = 1.0 // Domain Search or Email Finder; not-found is free
	HunterCreditsPerVerified      = 0.5 // Email Verifier; unknown results are free
	HunterBulkDomainEmailsPerCred = 10  // Bulk Domain Search: 1 credit per up to 10 emails
)

// Workload is one month of lookups. All counts are your own planning figures.
type Workload struct {
	MatchedPeople    int // Apollo: people enriched and matched (1 credit each)
	Phones           int // Apollo: mobile numbers returned (8 credits each)
	EmailsFound      int // Hunter: emails found by Domain Search or Email Finder
	Verified         int // Hunter: verifications that returned a result (0.5 each)
	Unknown          int // Hunter: verifications that returned unknown (free), not counted in Verified
	BulkDomainEmails int // Hunter: emails pulled by Bulk Domain Search (1 credit per 10)
}

// Billing is how a plan is paid for.
type Billing string

const (
	Monthly Billing = "monthly"
	Annual  Billing = "annual"
)

// ParseBilling validates a billing word.
func ParseBilling(s string) (Billing, error) {
	switch s {
	case "monthly":
		return Monthly, nil
	case "annual":
		return Annual, nil
	}
	return "", fmt.Errorf("billing must be monthly or annual, got %q", s)
}

// ApolloPlan is one Apollo plan. Prices and credits are per seat.
type ApolloPlan struct {
	Name           string
	PriceMonthly   float64 // per seat, billed monthly; <0 means not offered
	PriceAnnual    float64 // per seat per month, billed annually
	CreditsMonthly float64 // credits per seat per month on monthly billing; <0 not offered
	CreditsYearly  float64 // credits per seat per year on annual billing
	MinSeats       int
	MaxSeats       int // 0 = no limit. Free is capped at 1 by this tool (assumption: the page does not state a seat limit for Free).
	AnnualOnly     bool
}

// ApolloPlans as the page lists them. The Organization row says per seat,
// minimum 3 seats, annual billing only, 72,000 credits per seat a year.
var ApolloPlans = []ApolloPlan{
	{"Free", 0, 0, 75, 900, 1, 1, false},
	{"Basic", 65, 49, 2500, 30000, 1, 0, false},
	{"Professional", 99, 79, 4000, 48000, 1, 0, false},
	{"Organization", -1, 119, -1, 72000, 3, 0, true},
}

// HunterPlan is one Hunter plan. Credits are one pool per account.
type HunterPlan struct {
	Name           string
	PriceMonthly   float64
	PriceAnnual    float64 // per month, billed annually
	CreditsMonthly float64
}

// HunterPlans as the page lists them (Enterprise is a custom quote).
var HunterPlans = []HunterPlan{
	{"Free", 0, 0, 50},
	{"Starter", 49, 34, 2000},
	{"Growth", 149, 104, 10000},
	{"Scale", 299, 209, 25000},
}

// ApolloCredits is the credits the workload costs on Apollo.
func ApolloCredits(w Workload) float64 {
	return float64(w.MatchedPeople)*ApolloCreditsPerMatchedPerson + float64(w.Phones)*ApolloCreditsPerMobile
}

// HunterCredits is the credits the workload costs on Hunter. Unknown
// verification results are free, so Unknown never adds to the total.
func HunterCredits(w Workload) float64 {
	bulk := math.Ceil(float64(w.BulkDomainEmails) / HunterBulkDomainEmailsPerCred)
	return float64(w.EmailsFound)*HunterCreditsPerEmailFound + float64(w.Verified)*HunterCreditsPerVerified + bulk
}

// ApolloQuote is the cheapest Apollo plan and seat count that covers a workload.
type ApolloQuote struct {
	Plan         string
	Seats        int
	PricePerMo   float64
	Credits      float64
	CreditsAvail float64 // per month across all seats (annual credits spread evenly over 12 months)
	Note         string
}

// HunterQuote is the cheapest Hunter plan that covers a workload.
type HunterQuote struct {
	Plan         string
	PricePerMo   float64
	Credits      float64
	CreditsAvail float64
	Note         string
}

// QuoteApollo picks the cheapest listed plan whose seats cover the credits.
// With annual billing the page gives credits per seat per YEAR; this spreads
// them evenly over 12 months, which is an assumption of this tool, not a rule
// from the page. Credits do not roll over, per the page.
func QuoteApollo(w Workload, b Billing, maxSeats int) (ApolloQuote, error) {
	need := ApolloCredits(w)
	if need < 0 {
		return ApolloQuote{}, errors.New("negative workload")
	}
	best := ApolloQuote{}
	found := false
	for _, p := range ApolloPlans {
		if b == Monthly && p.AnnualOnly {
			continue
		}
		perSeat := p.CreditsMonthly
		price := p.PriceMonthly
		if b == Annual {
			perSeat = p.CreditsYearly / 12
			price = p.PriceAnnual
		}
		seats := p.MinSeats
		if need > 0 {
			s := int(math.Ceil(need / perSeat))
			if s > seats {
				seats = s
			}
		}
		if maxSeats > 0 && seats > maxSeats {
			continue
		}
		if p.MaxSeats > 0 && seats > p.MaxSeats {
			continue
		}
		cost := price * float64(seats)
		if !found || cost < best.PricePerMo {
			note := ""
			if p.Name == "Free" {
				note = "Free needs a work email; on 25 Oct 2026 the page's test saw people search by API return 403 on Free."
			}
			if p.Name == "Organization" {
				note = "Per seat, minimum 3 seats, annual billing only."
			}
			best = ApolloQuote{p.Name, seats, cost, need, perSeat * float64(seats), note}
			found = true
		}
	}
	if !found {
		return ApolloQuote{}, errors.New("no listed Apollo plan covers this within the seat limit")
	}
	return best, nil
}

// QuoteHunter picks the smallest listed pool that covers the credits. Above
// the largest pool it reports that the price is not stated.
func QuoteHunter(w Workload, b Billing) (HunterQuote, error) {
	need := HunterCredits(w)
	if need < 0 {
		return HunterQuote{}, errors.New("negative workload")
	}
	for _, p := range HunterPlans {
		if need <= p.CreditsMonthly {
			price := p.PriceMonthly
			if b == Annual {
				price = p.PriceAnnual
			}
			return HunterQuote{p.Name, price, need, p.CreditsMonthly, ""}, nil
		}
	}
	return HunterQuote{
		Plan:         "Above Scale",
		PricePerMo:   -1,
		Credits:      need,
		CreditsAvail: 25000,
		Note:         "More than the Scale pool of 25,000 a month. The page lists Enterprise as a custom quote and a prepaid API-only Data Platform (search $0.05 down to $0.0056 a credit, verification $0.011 down to $0.0022, by volume); the price at your volume is not stated.",
	}, nil
}
