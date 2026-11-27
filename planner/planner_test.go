package planner

import "testing"

func TestApolloCreditsMatchPageRules(t *testing.T) {
	// 1 credit per matched person, 8 per mobile.
	if got := ApolloCredits(Workload{MatchedPeople: 100, Phones: 10}); got != 180 {
		t.Fatalf("want 180, got %v", got)
	}
}

func TestHunterCreditsHalfCreditVerifyAndFreeUnknown(t *testing.T) {
	w := Workload{EmailsFound: 100, Verified: 100, Unknown: 40}
	if got := HunterCredits(w); got != 150 {
		t.Fatalf("100 found + 100 verified at 0.5 = 150 (unknown free), got %v", got)
	}
}

func TestHunterBulkDomainOneCreditPerTen(t *testing.T) {
	if got := HunterCredits(Workload{BulkDomainEmails: 25}); got != 3 {
		t.Fatalf("25 emails is 3 credits (per up to 10), got %v", got)
	}
	if got := HunterCredits(Workload{BulkDomainEmails: 10}); got != 1 {
		t.Fatalf("10 emails is 1 credit, got %v", got)
	}
}

func TestApolloOrganizationNeedsThreeSeatsAndAnnual(t *testing.T) {
	// 100,000 credits a month is far above Basic/Professional seats up to a limit.
	w := Workload{MatchedPeople: 17000}
	q, err := QuoteApollo(w, Annual, 3)
	if err != nil {
		t.Fatal(err)
	}
	if q.Plan != "Organization" || q.Seats != 3 {
		t.Fatalf("want Organization x3 under a 3-seat cap, got %+v", q)
	}
	// Monthly billing never offers Organization.
	if _, err := QuoteApollo(w, Monthly, 3); err == nil {
		t.Fatal("Organization is annual only; monthly with a 3-seat cap should fail")
	}
}

func TestApolloSmallWorkloadFitsFreeOnMonthly(t *testing.T) {
	q, err := QuoteApollo(Workload{MatchedPeople: 60}, Monthly, 0)
	if err != nil || q.Plan != "Free" || q.PricePerMo != 0 {
		t.Fatalf("want Free at $0, got %+v err=%v", q, err)
	}
}

func TestApolloBasicSeatMath(t *testing.T) {
	// 5,000 credits a month on monthly billing: Basic 2,500 per seat -> 2 seats at $65.
	q, _ := QuoteApollo(Workload{MatchedPeople: 5000}, Monthly, 0)
	if q.Plan != "Basic" || q.Seats != 2 || q.PricePerMo != 130 {
		t.Fatalf("got %+v", q)
	}
}

func TestHunterPicksSmallestPool(t *testing.T) {
	cases := []struct {
		found int
		plan  string
		price float64
	}{{40, "Free", 0}, {1500, "Starter", 34}, {9000, "Growth", 104}, {20000, "Scale", 209}}
	for _, c := range cases {
		q, _ := QuoteHunter(Workload{EmailsFound: c.found}, Annual)
		if q.Plan != c.plan || q.PricePerMo != c.price {
			t.Fatalf("%d found: want %s $%v, got %+v", c.found, c.plan, c.price, q)
		}
	}
	m, _ := QuoteHunter(Workload{EmailsFound: 1500}, Monthly)
	if m.PricePerMo != 49 {
		t.Fatalf("Starter monthly is $49, got %v", m.PricePerMo)
	}
}

func TestHunterAboveScalePriceNotStated(t *testing.T) {
	q, _ := QuoteHunter(Workload{EmailsFound: 30000}, Annual)
	if q.PricePerMo >= 0 || q.Plan != "Above Scale" {
		t.Fatalf("want 'not stated' marker, got %+v", q)
	}
}

func TestParseBilling(t *testing.T) {
	if _, err := ParseBilling("weekly"); err == nil {
		t.Fatal("weekly must be rejected")
	}
}
