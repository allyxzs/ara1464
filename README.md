# ARA 1464 — Mega-Constellations Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1464 logo">

**Plan a satellite shell — and read its footprint on the sky.**

A local, private planner for mega-constellations: choose orbital planes ×
satellites per plane, altitude, inclination and minimum elevation, and get
the shell's orbital period, footprint, coverage, revisit and light-latency
estimates, plus a documented sky-impact score with notes on brightness and
trails. The hero is a **constellation shell web** — concentric shell rings
woven by plane spokes — that redraws as you drag the sliders. Interface in
English, Portuguese and Spanish (EN/PT/ES selector, preference saved,
English by default).

> **Honest limits:** simplified educational estimates (spherical Earth,
> circular orbits, uniform spread). They do **not** replace professional
> orbital, spectrum or regulatory analysis.

## What it computes

- Total satellites, orbital period (Kepler), velocity, orbits per day
- Footprint radius and % of Earth's surface per footprint cap
  (`lambda = acos(Re/(Re+h) * cos(el)) - el`)
- Mean satellites in view, coverage estimate (Poisson `1 - exp(-mean)`),
  revisit-gap heuristic `period / (1 + mean)`
- Light round-trip latency at minimum elevation and at zenith
- Sky-impact score 0–100, documented in the code:
  `70 * min(1, log10(total)/4.3) + 30 * clamp(550/altitude_km, 0, 1)`
  (quantity + low-shell brightness), graded low/moderate/high/severe,
  with translated notes (bright twilight trails, polar gap, deorbit…)

## Demo (deterministic, offline, fictional shell, 2026-12-18)

```text
$ ./bin/ara1464 demo
ARA 1464 — Mega-Constellations Lab (demo, 2026-12-18)
Aurora Shell (fictional demo): 24 planes x 22 = 528 satellites · 550 km · incl 53.0 deg · min elev 25 deg
orbital period 95.5 min · velocity 7.59 km/s · 15.1 orbits/day
footprint radius 941 km · 0.54% of Earth's surface per footprint
mean satellites in view 2.87 · coverage estimate 94.3% · revisit gap (heuristic) 24.7 min
light RTT at min elevation 7.5 ms (slant 1123 km, zenith 3.7 ms)
sky impact score 74.3/100 (high) · ground tracks reach latitude ±53 deg
- Simplified educational estimates — not a substitute for professional orbital or regulatory analysis.
- Low shell: satellites reflect more sunlight and draw bright trails at twilight.
- Mean satellites in view at or above 1 — near-continuous coverage in this idealised model.
- Inclination below 60 deg: polar regions stay outside the ground-track band.
- Plan end-of-life deorbit and collision avoidance from day one; check current debris-mitigation rules.
```

![Interface](assets/print.png)

![Shell web chart](assets/grafico.svg)

## Run it

Requires Go 1.22+ (standard library only, zero dependencies).

```sh
./bin/ara1464 demo                                  # deterministic demo
./bin/ara1464 plan exemplo/constelacao.json         # plan from JSON
./bin/ara1464 plan exemplo/constelacao.json --lang pt
./bin/ara1464 grafico assets/grafico.svg            # shell-web SVG chart
./bin/ara1464 serve                                 # http://127.0.0.1:14640
./bin/ara1464 --version
make check                                          # vet + tests + chart diff
```

Input JSON: `{"name": "...", "planes": 36, "sats_per_plane": 18,
"altitude_km": 1200, "inclination_deg": 87.4, "min_elevation_deg": 10}`
(planes/sats 1–200, altitude 160–36000 km, inclination 0–180°,
minimum elevation 0–80°).

## API (local only, 127.0.0.1:14640)

- `GET /api/health` → `{"ok":true,"agente":"ara1464","porta":14640}`
- `GET /api/demo` → demo shell result as JSON
- `POST /api/plan` → plan result as JSON (400 on invalid input)

## Tests

`make test` runs `go vet` and `go test`: orbital physics (Kepler period,
footprint geometry, latency, coverage/revisit monotonicity, sky-impact
score and grades, input validation), API health/demo/plan/errors,
deterministic chart, trilingual page (EN/PT/ES selector, equivalent i18n
key sets, every note/grade translated) and the three linked READMEs.
`make check` also diffs `assets/grafico.svg` against a fresh
`grafico` run and exercises `demo` + `plan` on the example.

## Privacy

Local-first: the server binds only `127.0.0.1:14640`, no external network,
no CDN, no telemetry, no dependencies. Nothing leaves your machine.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
