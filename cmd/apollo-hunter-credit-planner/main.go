package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/jaizendra-netizen/apollo-hunter-credit-planner/planner"
)

type report struct {
	Source       string              `json:"source"`
	PageVerified string              `json:"page_verified"`
	ReadOn       string              `json:"read_on"`
	Billing      string              `json:"billing"`
	Apollo       planner.ApolloQuote `json:"apollo"`
	Hunter       planner.HunterQuote `json:"hunter"`
	Notes        []string            `json:"notes"`
}

func main() {
	var w planner.Workload
	billing := flag.String("billing", "annual", "monthly or annual")
	maxSeats := flag.Int("max-seats", 0, "reject Apollo answers above this many seats (0 = no limit)")
	asJSON := flag.Bool("json", false, "print JSON")
	flag.IntVar(&w.MatchedPeople, "matched", 0, "Apollo: people enriched and matched per month (1 credit each)")
	flag.IntVar(&w.Phones, "phones", 0, "Apollo: mobile numbers returned per month (8 credits each)")
	flag.IntVar(&w.EmailsFound, "found", 0, "Hunter: emails found per month (1 credit each)")
	flag.IntVar(&w.Verified, "verified", 0, "Hunter: verifications with a result per month (0.5 credit each)")
	flag.IntVar(&w.Unknown, "unknown", 0, "Hunter: verifications that came back unknown (free)")
	flag.IntVar(&w.BulkDomainEmails, "bulk-domain", 0, "Hunter: emails pulled by Bulk Domain Search (1 credit per 10)")
	flag.Parse()

	b, err := planner.ParseBilling(*billing)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, n := range []int{w.MatchedPeople, w.Phones, w.EmailsFound, w.Verified, w.Unknown, w.BulkDomainEmails} {
		if n < 0 {
			fmt.Fprintln(os.Stderr, "counts must not be negative")
			os.Exit(2)
		}
	}
	a, aerr := planner.QuoteApollo(w, b, *maxSeats)
	h, herr := planner.QuoteHunter(w, b)
	if herr != nil {
		fmt.Fprintln(os.Stderr, herr)
		os.Exit(1)
	}
	notes := []string{
		"Apollo lists no separate email verification product; it returns a status (verified, extrapolated or unavailable) on enrichment.",
	}
	if w.Phones > 0 {
		notes = append(notes, "Hunter has no dedicated phone finder, so the phones in this workload are not priced on Hunter.")
	}
	if b == planner.Annual {
		notes = append(notes, "Annual billing: Apollo credits are given per seat per year on the page; this tool spreads them evenly over 12 months (an assumption).")
	}
	notes = append(notes, "Credits do not roll over on either tool, per the page.")

	if *asJSON {
		r := report{planner.SourcePage, planner.PageVerified, planner.ReadOn, string(b), a, h, notes}
		out, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(out))
		return
	}
	fmt.Printf("Billing: %s | source: %s\n(page verified %s, read %s)\n\n", b, planner.SourcePage, planner.PageVerified, planner.ReadOn)
	if aerr != nil {
		fmt.Printf("Apollo : %v\n", aerr)
	} else {
		fmt.Printf("Apollo : %.0f credits a month -> %s x %d seat(s), $%.2f a month (%.0f credits available)\n", a.Credits, a.Plan, a.Seats, a.PricePerMo, a.CreditsAvail)
		if a.Note != "" {
			fmt.Println("         " + a.Note)
		}
	}
	if h.PricePerMo < 0 {
		fmt.Printf("Hunter : %.1f credits a month -> %s, price not stated\n         %s\n", h.Credits, h.Plan, h.Note)
	} else {
		fmt.Printf("Hunter : %.1f credits a month -> %s, $%.2f a month (pool of %.0f, shared by all users)\n", h.Credits, h.Plan, h.PricePerMo, h.CreditsAvail)
	}
	fmt.Println()
	for _, n := range notes {
		fmt.Println("- " + n)
	}
}
