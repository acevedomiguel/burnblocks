// Package demo holds the synthetic fixtures behind `burnblocks demo`. Every
// value is invented: no configuration, credential, cache, clock, or network
// access is involved, and the same fixtures back the runnable examples so the
// documented output cannot drift from what the demo prints.
package demo

import (
	"context"
	"time"

	"github.com/acevedomiguel/burnblocks/kimi"
	"github.com/acevedomiguel/burnblocks/openrouter"
)

// Now is the instant the fixtures are dated from. Fixing it keeps the demo
// output identical between runs, which is what the README screenshot and the
// site preview depend on.
func Now() time.Time {
	return time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
}

// KimiReading is the synthetic Kimi reading: a quarter of the 5-hour quota,
// resetting in four hours. The other quotas stay unreported, which is what a
// ratio-only account returns.
func KimiReading(now time.Time) kimi.UsageReading {
	used := 0.25
	reset := now.Add(4 * time.Hour)
	return kimi.UsageReading{
		ObservedAt: now,
		Quotas: map[kimi.QuotaKey]kimi.QuotaReading{
			kimi.QuotaLimit5h: {Source: kimi.SourceRatio, UsedRatio: &used, ResetAt: &reset},
		},
	}
}

// KimiSource serves the synthetic Kimi reading and never asks to be polled
// again.
type KimiSource struct{}

// ReadUsage implements kimi.UsageSource.
func (KimiSource) ReadUsage(context.Context) (kimi.UsageReading, error) {
	return KimiReading(Now()), nil
}

// NextRefreshAllowedAt implements kimi.UsageSource. The zero time means the
// provider imposes no pause.
func (KimiSource) NextRefreshAllowedAt() time.Time { return time.Time{} }

// OpenRouterCredits is the synthetic credit summary: $87.50 left of $100.00.
func OpenRouterCredits() openrouter.CreditSummary {
	return openrouter.CreditSummary{TotalPurchased: 100, TotalUsed: 12.5, Remaining: 87.5}
}

// OpenRouterRows is six synthetic days of spend, which is enough for the
// thirty-day totals and the runway to be non-empty.
func OpenRouterRows(now time.Time) []openrouter.AnalyticsRow {
	rows := make([]openrouter.AnalyticsRow, 0, 6)
	for i := 1; i <= 6; i++ {
		rows = append(rows, openrouter.AnalyticsRow{
			Day:          now.AddDate(0, 0, -i),
			CreditSpend:  0.5,
			Tokens:       250_000,
			RequestCount: 12,
		})
	}
	return rows
}

// OpenRouterAPI serves the synthetic OpenRouter readings. Key reports
// ErrMissingAPIKey, so the report shows the "no regular API key configured"
// line rather than inventing a key.
type OpenRouterAPI struct{}

// Credits implements openrouter.API.
func (OpenRouterAPI) Credits(context.Context) (openrouter.CreditSummary, error) {
	return OpenRouterCredits(), nil
}

// Key implements openrouter.API.
func (OpenRouterAPI) Key(context.Context) (openrouter.KeyInfo, error) {
	return openrouter.KeyInfo{}, openrouter.ErrMissingAPIKey
}

// QueryAnalytics implements openrouter.API.
func (OpenRouterAPI) QueryAnalytics(context.Context, openrouter.AnalyticsQuery) ([]openrouter.AnalyticsRow, error) {
	return OpenRouterRows(Now()), nil
}

// NextRefreshAllowedAt implements openrouter.API. The zero time means the
// provider imposes no pause.
func (OpenRouterAPI) NextRefreshAllowedAt() time.Time { return time.Time{} }
