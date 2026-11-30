package demo

import (
	"context"
	"testing"
	"time"

	"github.com/acevedomiguel/burnblocks/kimi"
)

// The fixtures back `burnblocks demo`, the runnable examples, the README
// screenshot and the site preview, so their values must not drift silently.
func TestKimiReadingIsTheDocumentedFixture(t *testing.T) {
	now := Now()
	reading := KimiReading(now)

	if !reading.ObservedAt.Equal(now) {
		t.Errorf("ObservedAt = %s, want %s", reading.ObservedAt, now)
	}
	quota, ok := reading.Quotas[kimi.QuotaLimit5h]
	if !ok {
		t.Fatalf("the 5-hour quota is missing: %v", reading.Quotas)
	}
	if quota.UsedRatio == nil || *quota.UsedRatio != 0.25 {
		t.Errorf("used ratio = %v, want 0.25", quota.UsedRatio)
	}
	if quota.ResetAt == nil || !quota.ResetAt.Equal(now.Add(4*time.Hour)) {
		t.Errorf("reset = %v, want now + 4h", quota.ResetAt)
	}
	if len(reading.Quotas) != 1 {
		t.Errorf("demo reports %d quotas, want only the 5-hour one", len(reading.Quotas))
	}
}

func TestOpenRouterFixturesAreTheDocumentedValues(t *testing.T) {
	credits := OpenRouterCredits()
	if credits.Remaining != 87.5 || credits.TotalPurchased != 100 || credits.TotalUsed != 12.5 {
		t.Errorf("credits = %+v, want 87.50 of 100.00", credits)
	}

	rows := OpenRouterRows(Now())
	if len(rows) != 6 {
		t.Fatalf("rows = %d, want 6", len(rows))
	}
	total := 0.0
	for _, row := range rows {
		total += row.CreditSpend
	}
	if total != 3.0 {
		t.Errorf("total spend = %v, want 3.00", total)
	}
}

func TestFixturesAreDeterministic(t *testing.T) {
	now := Now()
	a, b := KimiReading(now), KimiReading(now)
	if *a.Quotas[kimi.QuotaLimit5h].UsedRatio != *b.Quotas[kimi.QuotaLimit5h].UsedRatio {
		t.Error("KimiReading is not deterministic")
	}
	if len(OpenRouterRows(now)) != len(OpenRouterRows(now)) {
		t.Error("OpenRouterRows is not deterministic")
	}
}

// The sources must answer without a credential, a configuration file, or a
// network call.
func TestSourcesServeTheFixturesWithoutIO(t *testing.T) {
	reading, err := KimiSource{}.ReadUsage(context.Background())
	if err != nil {
		t.Fatalf("kimi: %v", err)
	}
	if _, ok := reading.Quotas[kimi.QuotaLimit5h]; !ok {
		t.Error("the kimi source did not serve the fixture")
	}

	api := OpenRouterAPI{}
	credits, err := api.Credits(context.Background())
	if err != nil {
		t.Fatalf("credits: %v", err)
	}
	if credits.Remaining != 87.5 {
		t.Errorf("credits = %v, want the synthetic 87.50", credits.Remaining)
	}

	if _, err := api.Key(context.Background()); err == nil {
		t.Error("the demo must report no regular API key rather than invent one")
	}
}
