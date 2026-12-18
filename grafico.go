package main

import (
	"fmt"
	"math"
	"strings"
)

// ChartSVG draws the "constellation shell web": Earth at the centre,
// concentric shell rings (log-scaled altitude), one spoke per orbital
// plane of the demo shell and a dot per satellite (capped for legibility).
// Deterministic byte for byte.
func ChartSVG(in PlanInput) string {
	const size, cx, cy = 900.0, 450.0, 450.0
	// Log scale: 160 km -> r 150, 36000 km -> r 420.
	radius := func(alt float64) float64 {
		t := (math.Log(alt) - math.Log(160)) / (math.Log(36000) - math.Log(160))
		return 150 + t*270
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="900" viewBox="0 0 900 900">`+"\n")
	b.WriteString(`<rect width="900" height="900" fill="#0b0614"/>` + "\n")
	// faint background stars on a fixed grid pattern
	for i := 0; i < 90; i++ {
		x := float64((i*137)%880 + 10)
		y := float64((i*251)%880 + 10)
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="1.3" fill="#f5d0fe" opacity="0.35"/>`+"\n", x, y)
	}
	// reference shells
	for _, alt := range []float64{350, 550, 1200, 20200, 35786} {
		r := radius(alt)
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.1f" fill="none" stroke="#e879f9" stroke-opacity="0.22" stroke-dasharray="3 7"/>`+"\n", cx, cy, r)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#f0abfc" font-family="monospace" font-size="15">%.0f km</text>`+"\n", cx+r*0.7071+6, cy-r*0.7071, alt)
	}
	// plane spokes of the demo shell (the web)
	rDemo := radius(in.AltitudeKm)
	for p := 0; p < in.Planes; p++ {
		ang := float64(p) * math.Pi / float64(in.Planes)
		x1, y1 := cx+rDemo*math.Cos(ang), cy+rDemo*math.Sin(ang)
		x2, y2 := cx-rDemo*math.Cos(ang), cy-rDemo*math.Sin(ang)
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e879f9" stroke-opacity="0.28"/>`+"\n", x1, y1, x2, y2)
	}
	// demo shell ring + satellites (draw at most 264 dots)
	fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.1f" fill="none" stroke="#e879f9" stroke-width="2.5"/>`+"\n", cx, cy, rDemo)
	drawn := 0
	for p := 0; p < in.Planes && drawn < 264; p++ {
		base := float64(p) * math.Pi / float64(in.Planes)
		for s := 0; s < in.SatsPerPlane && drawn < 264; s++ {
			ang := base + float64(s)*2*math.Pi/float64(in.SatsPerPlane)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3" fill="#fdf4ff"/>`+"\n",
				cx+rDemo*math.Cos(ang), cy+rDemo*math.Sin(ang))
			drawn++
		}
	}
	// Earth
	b.WriteString(`<circle cx="450" cy="450" r="118" fill="#1e1033" stroke="#e879f9" stroke-width="2"/>` + "\n")
	b.WriteString(`<circle cx="450" cy="450" r="86" fill="none" stroke="#a21caf" stroke-opacity="0.6"/>` + "\n")
	b.WriteString(`<text x="450" y="445" fill="#fdf4ff" font-family="sans-serif" font-size="24" font-weight="bold" text-anchor="middle">ARA 1464</text>` + "\n")
	b.WriteString(`<text x="450" y="474" fill="#f0abfc" font-family="sans-serif" font-size="16" text-anchor="middle">Mega-Constellations Lab</text>` + "\n")
	fmt.Fprintf(&b, `<text x="450" y="868" fill="#e9d5ff" font-family="monospace" font-size="16" text-anchor="middle">%s · %d planes x %d sats = %d · %.0f km · incl %.0f deg (log altitude scale)</text>`+"\n",
		in.Name, in.Planes, in.SatsPerPlane, in.Planes*in.SatsPerPlane, in.AltitudeKm, in.InclinationDeg)
	b.WriteString("</svg>\n")
	return b.String()
}
