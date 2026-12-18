package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var cliText = map[string]map[string]string{
	"en": {
		"title": "ARA 1464 — Mega-Constellations Lab (demo, 2026-12-18)",
		"total": "satellites", "period": "orbital period", "velocity": "velocity",
		"footprint": "footprint radius", "area": "of Earth's surface per footprint",
		"inview": "mean satellites in view", "coverage": "coverage estimate",
		"revisit": "revisit gap (heuristic)", "latency": "light RTT at min elevation",
		"impact": "sky impact score", "band": "ground tracks reach latitude",
		"low": "low", "moderate": "moderate", "high": "high", "severe": "severe",
		"note_educational":         "Simplified educational estimates — not a substitute for professional orbital or regulatory analysis.",
		"note_bright_trails":       "Low shell: satellites reflect more sunlight and draw bright trails at twilight.",
		"note_many_trails":         "1000+ satellites: expect frequent crossings in wide-field astronomical images.",
		"note_long_visibility":     "High shell: each satellite stays sunlit and visible for longer stretches of the night.",
		"note_sparse_coverage":     "Sparse shell: mean satellites in view below 1 — coverage has gaps.",
		"note_continuous_coverage": "Mean satellites in view at or above 1 — near-continuous coverage in this idealised model.",
		"note_polar_gap":           "Inclination below 60 deg: polar regions stay outside the ground-track band.",
		"note_debris_mitigation":   "Plan end-of-life deorbit and collision avoidance from day one; check current debris-mitigation rules.",
	},
	"pt": {
		"title": "ARA 1464 — Laboratório de Megaconstelações (demo, 2026-12-18)",
		"total": "satélites", "period": "período orbital", "velocity": "velocidade",
		"footprint": "raio da pegada", "area": "da superfície da Terra por pegada",
		"inview": "média de satélites em vista", "coverage": "estimativa de cobertura",
		"revisit": "intervalo de revisita (heurística)", "latency": "RTT da luz na elevação mínima",
		"impact": "score de impacto no céu", "band": "trilhas no solo alcançam a latitude",
		"low": "baixo", "moderate": "moderado", "high": "alto", "severe": "severo",
		"note_educational":         "Estimativas educacionais simplificadas — não substituem análise orbital ou regulatória profissional.",
		"note_bright_trails":       "Casca baixa: satélites refletem mais luz solar e desenham trilhas brilhantes no crepúsculo.",
		"note_many_trails":         "Mais de 1000 satélites: espere cruzamentos frequentes em imagens astronômicas de campo amplo.",
		"note_long_visibility":     "Casca alta: cada satélite fica iluminado e visível por trechos mais longos da noite.",
		"note_sparse_coverage":     "Casca esparsa: média de satélites em vista abaixo de 1 — a cobertura tem buracos.",
		"note_continuous_coverage": "Média de satélites em vista igual ou acima de 1 — cobertura quase contínua neste modelo idealizado.",
		"note_polar_gap":           "Inclinação abaixo de 60 graus: as regiões polares ficam fora da faixa das trilhas no solo.",
		"note_debris_mitigation":   "Planeje desorbitagem de fim de vida e prevenção de colisões desde o início; confira as regras atuais de mitigação de detritos.",
	},
	"es": {
		"title": "ARA 1464 — Laboratorio de Megaconstelaciones (demo, 2026-12-18)",
		"total": "satélites", "period": "período orbital", "velocity": "velocidad",
		"footprint": "radio de la huella", "area": "de la superficie terrestre por huella",
		"inview": "media de satélites a la vista", "coverage": "estimación de cobertura",
		"revisit": "intervalo de revisita (heurística)", "latency": "RTT de la luz a la elevación mínima",
		"impact": "puntuación de impacto en el cielo", "band": "las trazas terrestres llegan a la latitud",
		"low": "bajo", "moderate": "moderado", "high": "alto", "severe": "severo",
		"note_educational":         "Estimaciones educativas simplificadas: no sustituyen un análisis orbital o regulatorio profesional.",
		"note_bright_trails":       "Capa baja: los satélites reflejan más luz solar y dibujan estelas brillantes en el crepúsculo.",
		"note_many_trails":         "Más de 1000 satélites: espera cruces frecuentes en imágenes astronómicas de campo amplio.",
		"note_long_visibility":     "Capa alta: cada satélite permanece iluminado y visible durante tramos más largos de la noche.",
		"note_sparse_coverage":     "Capa dispersa: media de satélites a la vista por debajo de 1; la cobertura tiene huecos.",
		"note_continuous_coverage": "Media de satélites a la vista igual o superior a 1: cobertura casi continua en este modelo idealizado.",
		"note_polar_gap":           "Inclinación inferior a 60 grados: las regiones polares quedan fuera de la banda de trazas terrestres.",
		"note_debris_mitigation":   "Planifica la desorbitación al final de la vida útil y la prevención de colisiones desde el inicio; consulta las normas actuales de mitigación de desechos.",
	},
}

func printResult(r PlanResult, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	fmt.Printf("%s: %d planes x %d = %d %s · %.0f km · incl %.1f deg · min elev %.0f deg\n",
		r.Input.Name, r.Input.Planes, r.Input.SatsPerPlane, r.TotalSatellites, t["total"],
		r.Input.AltitudeKm, r.Input.InclinationDeg, r.Input.MinElevationDeg)
	fmt.Printf("%s %.1f min · %s %.2f km/s · %.1f orbits/day\n", t["period"], r.PeriodMin, t["velocity"], r.VelocityKmS, r.OrbitsPerDay)
	fmt.Printf("%s %.0f km · %.2f%% %s\n", t["footprint"], r.FootprintRadiusKm, r.FootprintAreaPct, t["area"])
	fmt.Printf("%s %.2f · %s %.1f%% · %s %.1f min\n", t["inview"], r.MeanInView, t["coverage"], r.CoverageEstimatePct, t["revisit"], r.RevisitGapMin)
	fmt.Printf("%s %.1f ms (slant %.0f km, zenith %.1f ms)\n", t["latency"], r.LatencyRTTMs, r.SlantRangeKm, r.ZenithRTTMs)
	fmt.Printf("%s %.1f/100 (%s) · %s ±%.0f deg\n", t["impact"], r.SkyImpactScore, t[r.SkyImpactGrade], t["band"], r.LatitudeBandDeg)
	for _, n := range r.Notes {
		fmt.Println("-", t[n])
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1464 1.0.0")
	case "demo":
		r, err := Plan(DemoInput())
		if err != nil {
			fail(err)
		}
		printResult(r, lang)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1464 plan exemplo/constelacao.json [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in PlanInput
		if err := json.Unmarshal(raw, &in); err != nil {
			fail(err)
		}
		r, err := Plan(in)
		if err != nil {
			fail(err)
		}
		printResult(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoInput())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
