package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoShell(t *testing.T) {
	r, err := Plan(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalSatellites != 528 {
		t.Fatalf("total=%d want 528", r.TotalSatellites)
	}
	// 550 km circular orbit: period ~95.5 min, velocity ~7.59 km/s.
	if math.Abs(r.PeriodMin-95.5) > 1.0 {
		t.Fatalf("period=%.2f", r.PeriodMin)
	}
	if math.Abs(r.VelocityKmS-7.59) > 0.05 {
		t.Fatalf("velocity=%.3f", r.VelocityKmS)
	}
	if r.ReferenceDate != "2026-12-18" || len(r.Notes) == 0 || r.Notes[0] != "note_educational" {
		t.Fatalf("demo metadata: %+v", r)
	}
}

func TestKeplerMonotonic(t *testing.T) {
	low, _ := Plan(PlanInput{Planes: 1, SatsPerPlane: 1, AltitudeKm: 400, InclinationDeg: 51, MinElevationDeg: 10})
	high, _ := Plan(PlanInput{Planes: 1, SatsPerPlane: 1, AltitudeKm: 20200, InclinationDeg: 55, MinElevationDeg: 10})
	if !(high.PeriodMin > low.PeriodMin && high.VelocityKmS < low.VelocityKmS) {
		t.Fatal("higher orbit must be slower with longer period")
	}
	// GPS-like altitude: period close to half a sidereal day (~718 min).
	if math.Abs(high.PeriodMin-718) > 15 {
		t.Fatalf("20200 km period=%.1f", high.PeriodMin)
	}
}

func TestFootprintGeometry(t *testing.T) {
	// Horizon view (el=0) from 550 km sees more than elevated view.
	horizon, _ := Plan(PlanInput{Planes: 1, SatsPerPlane: 1, AltitudeKm: 550, MinElevationDeg: 0})
	elevated, _ := Plan(PlanInput{Planes: 1, SatsPerPlane: 1, AltitudeKm: 550, MinElevationDeg: 25})
	if !(horizon.FootprintRadiusKm > elevated.FootprintRadiusKm && elevated.FootprintRadiusKm > 0) {
		t.Fatalf("footprints %.0f vs %.0f", horizon.FootprintRadiusKm, elevated.FootprintRadiusKm)
	}
	if elevated.FootprintAreaPct <= 0 || elevated.FootprintAreaPct >= 50 {
		t.Fatalf("area pct %.3f", elevated.FootprintAreaPct)
	}
	// Slant range at min elevation exceeds altitude; latency follows.
	if elevated.SlantRangeKm <= 550 || elevated.LatencyRTTMs <= elevated.ZenithRTTMs {
		t.Fatalf("slant %.0f rtt %.2f zenith %.2f", elevated.SlantRangeKm, elevated.LatencyRTTMs, elevated.ZenithRTTMs)
	}
	// Zenith RTT for 550 km is about 3.67 ms.
	if math.Abs(elevated.ZenithRTTMs-3.67) > 0.05 {
		t.Fatalf("zenith rtt %.3f", elevated.ZenithRTTMs)
	}
}

func TestCoverageAndRevisit(t *testing.T) {
	sparse, _ := Plan(PlanInput{Planes: 2, SatsPerPlane: 3, AltitudeKm: 550, InclinationDeg: 53, MinElevationDeg: 25})
	dense, _ := Plan(PlanInput{Planes: 72, SatsPerPlane: 22, AltitudeKm: 550, InclinationDeg: 53, MinElevationDeg: 25})
	if !(dense.MeanInView > sparse.MeanInView && dense.CoverageEstimatePct > sparse.CoverageEstimatePct) {
		t.Fatal("denser shell must cover more")
	}
	if dense.CoverageEstimatePct > 100 || sparse.RevisitGapMin <= dense.RevisitGapMin {
		t.Fatalf("coverage %.2f revisit %.2f vs %.2f", dense.CoverageEstimatePct, sparse.RevisitGapMin, dense.RevisitGapMin)
	}
	found := false
	for _, n := range sparse.Notes {
		if n == "note_sparse_coverage" {
			found = true
		}
	}
	if !found {
		t.Fatal("sparse shell must carry sparse-coverage note")
	}
}

func TestSkyImpactScore(t *testing.T) {
	if !(SkyImpactScore(10000, 550) > SkyImpactScore(100, 550)) {
		t.Fatal("more satellites must score higher")
	}
	if !(SkyImpactScore(1000, 400) > SkyImpactScore(1000, 1500)) {
		t.Fatal("lower shell must score higher (brightness)")
	}
	if s := SkyImpactScore(40000, 300); s > 100 || s < 90 {
		t.Fatalf("saturated score %.1f", s)
	}
	if grade(10) != "low" || grade(30) != "moderate" || grade(60) != "high" || grade(90) != "severe" {
		t.Fatal("grade bands")
	}
	big, _ := Plan(PlanInput{Planes: 72, SatsPerPlane: 22, AltitudeKm: 550, InclinationDeg: 53, MinElevationDeg: 25})
	has := false
	for _, n := range big.Notes {
		if n == "note_many_trails" {
			has = true
		}
	}
	if !has {
		t.Fatal("1584-sat shell must carry many-trails note")
	}
}

func TestValidation(t *testing.T) {
	bad := []PlanInput{
		{Planes: 0, SatsPerPlane: 1, AltitudeKm: 550},
		{Planes: 201, SatsPerPlane: 1, AltitudeKm: 550},
		{Planes: 1, SatsPerPlane: 0, AltitudeKm: 550},
		{Planes: 1, SatsPerPlane: 1, AltitudeKm: 100},
		{Planes: 1, SatsPerPlane: 1, AltitudeKm: 40000},
		{Planes: 1, SatsPerPlane: 1, AltitudeKm: 550, InclinationDeg: 181},
		{Planes: 1, SatsPerPlane: 1, AltitudeKm: 550, MinElevationDeg: 90},
	}
	for i, in := range bad {
		if _, err := Plan(in); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
	// Retrograde inclination folds into the latitude band.
	r, err := Plan(PlanInput{Planes: 6, SatsPerPlane: 11, AltitudeKm: 780, InclinationDeg: 86.4, MinElevationDeg: 10})
	if err != nil || math.Abs(r.LatitudeBandDeg-86.4) > 0.01 {
		t.Fatalf("band %.1f err %v", r.LatitudeBandDeg, err)
	}
	r2, _ := Plan(PlanInput{Planes: 6, SatsPerPlane: 11, AltitudeKm: 780, InclinationDeg: 97.4, MinElevationDeg: 10})
	if math.Abs(r2.LatitudeBandDeg-82.6) > 0.01 {
		t.Fatalf("retrograde band %.1f", r2.LatitudeBandDeg)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoInput()), ChartSVG(DemoInput())
	if a != b {
		t.Fatal("chart must be deterministic")
	}
	for _, want := range []string{"#e879f9", "ARA 1464", "528", "550 km", "<svg"} {
		if !strings.Contains(a, want) {
			t.Fatalf("chart missing %q", want)
		}
	}
}
