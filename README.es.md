# ARA 1464 — Laboratorio de Megaconstelaciones

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo de ARA 1464">

**Planifica una capa de satélites y lee su huella en el cielo.**

Un planificador local y privado de megaconstelaciones: elige planos
orbitales × satélites por plano, altitud, inclinación y elevación mínima,
y obtén el período orbital, la huella, la cobertura, la revisita y la
latencia de la luz de la capa, además de una puntuación documentada de
impacto en el cielo con notas sobre brillo y estelas. El héroe es una
**red de capas concéntricas** — anillos tejidos por los radios de los
planos — que se redibuja al arrastrar los controles. Interfaz en inglés,
portugués y español (selector EN/PT/ES, preferencia guardada, inglés por
defecto).

> **Límites honestos:** estimaciones educativas simplificadas (Tierra
> esférica, órbitas circulares, distribución uniforme). **No** sustituyen
> un análisis orbital, de espectro o regulatorio profesional.

## Qué calcula

- Total de satélites, período orbital (Kepler), velocidad, órbitas por día
- Radio de la huella y % de la superficie terrestre por casquete de huella
  (`lambda = acos(Re/(Re+h) * cos(el)) - el`)
- Media de satélites a la vista, estimación de cobertura (Poisson
  `1 - exp(-media)`), heurística de revisita `periodo / (1 + media)`
- Latencia de ida y vuelta de la luz a la elevación mínima y en el cenit
- Puntuación de impacto en el cielo de 0–100, documentada en el código:
  `70 * min(1, log10(total)/4.3) + 30 * clamp(550/altitude_km, 0, 1)`
  (cantidad + brillo de capa baja), con niveles bajo/moderado/alto/severo
  y notas traducidas (estelas brillantes en el crepúsculo, hueco polar,
  desorbitación…)

## Demo (determinista, sin conexión, capa ficticia, 2026-12-18)

```text
$ ./bin/ara1464 demo --lang es
ARA 1464 — Laboratorio de Megaconstelaciones (demo, 2026-12-18)
Aurora Shell (fictional demo): 24 planes x 22 = 528 satélites · 550 km · incl 53.0 deg · min elev 25 deg
período orbital 95.5 min · velocidad 7.59 km/s · 15.1 orbits/day
radio de la huella 941 km · 0.54% de la superficie terrestre por huella
media de satélites a la vista 2.87 · estimación de cobertura 94.3% · intervalo de revisita (heurística) 24.7 min
RTT de la luz a la elevación mínima 7.5 ms (slant 1123 km, zenith 3.7 ms)
puntuación de impacto en el cielo 74.3/100 (alto) · las trazas terrestres llegan a la latitud ±53 deg
- Estimaciones educativas simplificadas: no sustituyen un análisis orbital o regulatorio profesional.
- Capa baja: los satélites reflejan más luz solar y dibujan estelas brillantes en el crepúsculo.
- Media de satélites a la vista igual o superior a 1: cobertura casi continua en este modelo idealizado.
- Inclinación inferior a 60 grados: las regiones polares quedan fuera de la banda de trazas terrestres.
- Planifica la desorbitación al final de la vida útil y la prevención de colisiones desde el inicio; consulta las normas actuales de mitigación de desechos.
```

![Interfaz](assets/print.png)

![Gráfico de la red de capas](assets/grafico.svg)

## Cómo ejecutarlo

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```sh
./bin/ara1464 demo                                  # demo determinista
./bin/ara1464 plan exemplo/constelacao.json         # planificar desde JSON
./bin/ara1464 plan exemplo/constelacao.json --lang es
./bin/ara1464 grafico assets/grafico.svg            # gráfico SVG de la red
./bin/ara1464 serve                                 # http://127.0.0.1:14640
./bin/ara1464 --version
make check                                          # vet + pruebas + diff del gráfico
```

JSON de entrada: `{"name": "...", "planes": 36, "sats_per_plane": 18,
"altitude_km": 1200, "inclination_deg": 87.4, "min_elevation_deg": 10}`
(planos/satélites 1–200, altitud 160–36000 km, inclinación 0–180°,
elevación mínima 0–80°).

## API (solo local, 127.0.0.1:14640)

- `GET /api/health` → `{"ok":true,"agente":"ara1464","porta":14640}`
- `GET /api/demo` → resultado de la capa demo en JSON
- `POST /api/plan` → resultado del plan en JSON (400 con entrada inválida)

## Pruebas

`make test` ejecuta `go vet` y `go test`: física orbital (período de
Kepler, geometría de la huella, latencia, monotonicidad de
cobertura/revisita, puntuación y niveles de impacto en el cielo,
validación de entrada), API health/demo/plan/errores, gráfico
determinista, página trilingüe (selector EN/PT/ES, conjuntos de claves
i18n equivalentes, cada nota/nivel traducido) y los tres README
enlazados. `make check` también compara `assets/grafico.svg` con una
nueva ejecución de `grafico` y ejercita `demo` + `plan` en el ejemplo.

## Privacidad

Local-first: el servidor escucha solo en `127.0.0.1:14640`, sin red
externa, sin CDN, sin telemetría, sin dependencias. Nada sale de tu
máquina.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Consulta [LICENSE](LICENSE).
