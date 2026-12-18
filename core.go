package main

import (
	"errors"
	"math"
)

// Simplified educational constellation geometry. Constants: mean Earth
// radius and Earth's gravitational parameter (standard textbook values).
const (
	earthRadiusKm = 6371.0
	muKm3S2       = 398600.4418
	lightKmS      = 299792.458
)

// PlanInput describes one orbital shell: P planes with S satellites each.
type PlanInput struct {
	Name            string  `json:"name"`
	Planes          int     `json:"planes"`
	SatsPerPlane    int     `json:"sats_per_plane"`
	AltitudeKm      float64 `json:"altitude_km"`
	InclinationDeg  float64 `json:"inclination_deg"`
	MinElevationDeg float64 `json:"min_elevation_deg"`
}

// PlanResult holds every derived estimate. All values are simplified,
// educational approximations (spherical Earth, circular orbits, uniform
// distribution) — not professional orbital or regulatory analysis.
type PlanResult struct {
	Input               PlanInput `json:"input"`
	TotalSatellites     int       `json:"total_satellites"`
	OrbitalRadiusKm     float64   `json:"orbital_radius_km"`
	PeriodMin           float64   `json:"period_min"`
	VelocityKmS         float64   `json:"velocity_km_s"`
	OrbitsPerDay        float64   `json:"orbits_per_day"`
	FootprintRadiusKm   float64   `json:"footprint_radius_km"`
	FootprintAreaPct    float64   `json:"footprint_area_pct"` // % of Earth's surface inside one footprint cap
	MeanInView          float64   `json:"mean_in_view"`       // idealised mean satellites above min elevation
	CoverageEstimatePct float64   `json:"coverage_estimate_pct"`
	RevisitGapMin       float64   `json:"revisit_gap_min"`
	SlantRangeKm        float64   `json:"slant_range_km"` // at minimum elevation
	LatencyRTTMs        float64   `json:"latency_rtt_ms"` // light round trip ground<->sat at min elevation
	ZenithRTTMs         float64   `json:"zenith_rtt_ms"`
	SkyImpactScore      float64   `json:"sky_impact_score"` // 0..100, documented formula below
	SkyImpactGrade      string    `json:"sky_impact_grade"` // low|moderate|high|severe
	LatitudeBandDeg     float64   `json:"latitude_band_deg"`
	Notes               []string  `json:"notes"` // stable note codes, translated by UI/CLI
	ReferenceDate       string    `json:"reference_date"`
}

func DemoInput() PlanInput {
	return PlanInput{Name: "Aurora Shell (fictional demo)", Planes: 24, SatsPerPlane: 22,
		AltitudeKm: 550, InclinationDeg: 53, MinElevationDeg: 25}
}

func validate(in PlanInput) error {
	switch {
	case in.Planes < 1 || in.Planes > 200:
		return errors.New("planes must be between 1 and 200")
	case in.SatsPerPlane < 1 || in.SatsPerPlane > 200:
		return errors.New("sats_per_plane must be between 1 and 200")
	case in.AltitudeKm < 160 || in.AltitudeKm > 36000:
		return errors.New("altitude_km must be between 160 and 36000")
	case in.InclinationDeg < 0 || in.InclinationDeg > 180:
		return errors.New("inclination_deg must be between 0 and 180")
	case in.MinElevationDeg < 0 || in.MinElevationDeg > 80:
		return errors.New("min_elevation_deg must be between 0 and 80")
	}
	return nil
}

func clamp(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }

// SkyImpactScore is a documented, deliberately simple proxy (0..100):
//
//	score = 70 * min(1, log10(total)/4.3)        // quantity: ~20k sats saturates
//	      + 30 * clamp(550/altitude_km, 0, 1)    // brightness: lower shells
//	                                             // reflect more light per sat
//
// It ignores satellite size, albedo, attitude and twilight geometry.
func SkyImpactScore(total int, altitudeKm float64) float64 {
	quantity := 70 * math.Min(1, math.Log10(float64(total))/4.3)
	brightness := 30 * clamp(550/altitudeKm, 0, 1)
	return quantity + brightness
}

func grade(score float64) string {
	switch {
	case score < 25:
		return "low"
	case score < 50:
		return "moderate"
	case score < 75:
		return "high"
	default:
		return "severe"
	}
}

// Plan computes the shell estimates. Geometry: for minimum elevation el,
// the Earth-central half-angle of the visible cap is
// lambda = acos(Re/(Re+h) * cos(el)) - el; the cap covers the fraction
// (1-cos(lambda))/2 of the surface. MeanInView assumes satellites spread
// uniformly over the sphere; coverage uses the Poisson approximation
// 1-exp(-MeanInView). RevisitGapMin is a coarse heuristic,
// period/(1+MeanInView), only meaningful for sparse shells.
func Plan(in PlanInput) (PlanResult, error) {
	if err := validate(in); err != nil {
		return PlanResult{}, err
	}
	if in.Name == "" {
		in.Name = "Untitled shell"
	}
	total := in.Planes * in.SatsPerPlane
	a := earthRadiusKm + in.AltitudeKm
	periodMin := 2 * math.Pi * math.Sqrt(a*a*a/muKm3S2) / 60
	el := in.MinElevationDeg * math.Pi / 180
	lambda := math.Acos(earthRadiusKm/a*math.Cos(el)) - el
	capFraction := (1 - math.Cos(lambda)) / 2
	meanInView := float64(total) * capFraction
	slant := math.Sqrt(a*a-math.Pow(earthRadiusKm*math.Cos(el), 2)) - earthRadiusKm*math.Sin(el)
	score := SkyImpactScore(total, in.AltitudeKm)
	// Ground tracks reach up to the inclination (or 180-inclination retrograde).
	band := in.InclinationDeg
	if band > 90 {
		band = 180 - band
	}

	notes := []string{"note_educational"}
	if in.AltitudeKm < 600 {
		notes = append(notes, "note_bright_trails")
	}
	if total >= 1000 {
		notes = append(notes, "note_many_trails")
	}
	if in.AltitudeKm >= 1000 {
		notes = append(notes, "note_long_visibility")
	}
	if meanInView < 1 {
		notes = append(notes, "note_sparse_coverage")
	} else {
		notes = append(notes, "note_continuous_coverage")
	}
	if band < 60 {
		notes = append(notes, "note_polar_gap")
	}
	notes = append(notes, "note_debris_mitigation")

	return PlanResult{
		Input:               in,
		TotalSatellites:     total,
		OrbitalRadiusKm:     a,
		PeriodMin:           periodMin,
		VelocityKmS:         math.Sqrt(muKm3S2 / a),
		OrbitsPerDay:        1440 / periodMin,
		FootprintRadiusKm:   earthRadiusKm * lambda,
		FootprintAreaPct:    capFraction * 100,
		MeanInView:          meanInView,
		CoverageEstimatePct: (1 - math.Exp(-meanInView)) * 100,
		RevisitGapMin:       periodMin / (1 + meanInView),
		SlantRangeKm:        slant,
		LatencyRTTMs:        2 * slant / lightKmS * 1000,
		ZenithRTTMs:         2 * in.AltitudeKm / lightKmS * 1000,
		SkyImpactScore:      score,
		SkyImpactGrade:      grade(score),
		LatitudeBandDeg:     band,
		Notes:               notes,
		ReferenceDate:       "2026-12-18",
	}, nil
}
