package review_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/app/review"
	domainreview "github.com/biggs-100/odachi/internal/domain/review"
)

// TestShowForecastNamesTheLayerEachLensModelCameFrom: the price line says
// not only what each lens would pay but whose choice it is -the machine's
// global, the project's fallback, or the session's model when nobody
// declared one- so a human reads whose decision a price rests on (0495).
func TestShowForecastNamesTheLayerEachLensModelCameFrom(t *testing.T) {
	forecast := review.ForecastModelLinesWithSources(
		[]string{
			"model risk: the reviewer command decides",
			"model reliability: the reviewer command decides",
			"model resilience: the reviewer command decides",
		},
		1, "",
		map[string]string{"risk": "machine/judge", "reliability": "project/cheap"},
		map[string]domainreview.Source{
			"risk":        domainreview.SourceGlobal,
			"reliability": domainreview.SourceProject,
		},
		func() string { return "host/default" },
	)

	joined := strings.Join(forecast, "\n")
	for _, want := range []string{
		"model risk: machine/judge (1 draw) · from the global file",
		"model reliability: project/cheap (1 draw) · from odd/review.toml",
		"model resilience: host/default (1 draw) · from the session model",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("the forecast does not say %q:\n%s", want, joined)
		}
	}
}

// TestShowForecastNamesTheFlagWhenTheFlagSuppliedTheModel: a --model typed
// for this run outranks every layer, and the line says the flag decided -
// a reader must not attribute the price to a file nobody edited.
func TestShowForecastNamesTheFlagWhenTheFlagSuppliedTheModel(t *testing.T) {
	forecast := review.ForecastModelLinesWithSources(
		[]string{"model risk: the reviewer command decides"},
		2, "flag/model",
		map[string]string{"risk": "machine/judge"},
		map[string]domainreview.Source{"risk": domainreview.SourceGlobal},
		func() string { return "host/default" },
	)

	if got, want := forecast[0], "model risk: flag/model (2 draws) · from --model"; got != want {
		t.Errorf("forecast line = %q, want %q", got, want)
	}
}

// TestDescribeResolvedModeNamesEveryLayer: one phrasing per deciding layer
// for status, --show and the gate alike, so the three surfaces cannot tell
// the mode's story three ways.
func TestDescribeResolvedModeNamesEveryLayer(t *testing.T) {
	cases := []struct {
		name     string
		resolved domainreview.ResolvedConfig
		want     string
	}{
		{
			name:     "clone off beats project on",
			resolved: domainreview.ResolveLayers(true, domainreview.PartialConfig{Mode: "on", ModeSet: true}, domainreview.PartialConfig{Mode: "on", ModeSet: true}),
			want:     "review: off (this clone declares off)",
		},
		{
			name:     "global off",
			resolved: domainreview.ResolveLayers(false, domainreview.PartialConfig{Mode: "off", ModeSet: true}, domainreview.PartialConfig{Mode: "on", ModeSet: true}),
			want:     "review: off (the global review file declares off)",
		},
		{
			name:     "project only",
			resolved: domainreview.ResolveLayers(false, domainreview.PartialConfig{}, domainreview.PartialConfig{Mode: "on", ModeSet: true}),
			want:     "review: on (odd/review.toml declares on)",
		},
		{
			name:     "nothing anywhere is the default on",
			resolved: domainreview.ResolveLayers(false, domainreview.PartialConfig{}, domainreview.PartialConfig{}),
			want:     "review: on (no layer decided: the default is on)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := review.DescribeResolvedMode(c.resolved); got != c.want {
				t.Errorf("DescribeResolvedMode = %q, want %q", got, c.want)
			}
		})
	}
}
