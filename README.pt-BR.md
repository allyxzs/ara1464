# ARA 1464 — Laboratório de Megaconstelações

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 1464">

**Planeje uma casca de satélites — e leia sua pegada no céu.**

Um planejador local e privado de megaconstelações: escolha planos orbitais ×
satélites por plano, altitude, inclinação e elevação mínima, e receba
período orbital, pegada, cobertura, revisita e latência da luz da casca,
além de um score documentado de impacto no céu com notas sobre brilho e
trilhas. O herói é uma **teia de cascas concêntricas** — anéis tecidos
pelos raios dos planos — que se redesenha ao arrastar os controles.
Interface em inglês, português e espanhol (seletor EN/PT/ES, preferência
salva, inglês como padrão).

> **Limites honestos:** estimativas educacionais simplificadas (Terra
> esférica, órbitas circulares, distribuição uniforme). **Não** substituem
> análise orbital, de espectro ou regulatória profissional.

## O que ele calcula

- Total de satélites, período orbital (Kepler), velocidade, órbitas por dia
- Raio da pegada e % da superfície da Terra por calota de pegada
  (`lambda = acos(Re/(Re+h) * cos(el)) - el`)
- Média de satélites em vista, estimativa de cobertura (Poisson
  `1 - exp(-media)`), heurística de revisita `periodo / (1 + media)`
- Latência de ida e volta da luz na elevação mínima e no zênite
- Score de impacto no céu de 0–100, documentado no código:
  `70 * min(1, log10(total)/4.3) + 30 * clamp(550/altitude_km, 0, 1)`
  (quantidade + brilho de casca baixa), com faixas baixo/moderado/alto/
  severo e notas traduzidas (trilhas brilhantes no crepúsculo, buraco
  polar, desorbitagem…)

## Demo (determinística, offline, casca fictícia, 2026-12-18)

```text
$ ./bin/ara1464 demo --lang pt
ARA 1464 — Laboratório de Megaconstelações (demo, 2026-12-18)
Aurora Shell (fictional demo): 24 planes x 22 = 528 satélites · 550 km · incl 53.0 deg · min elev 25 deg
período orbital 95.5 min · velocidade 7.59 km/s · 15.1 orbits/day
raio da pegada 941 km · 0.54% da superfície da Terra por pegada
média de satélites em vista 2.87 · estimativa de cobertura 94.3% · intervalo de revisita (heurística) 24.7 min
RTT da luz na elevação mínima 7.5 ms (slant 1123 km, zenith 3.7 ms)
score de impacto no céu 74.3/100 (alto) · trilhas no solo alcançam a latitude ±53 deg
- Estimativas educacionais simplificadas — não substituem análise orbital ou regulatória profissional.
- Casca baixa: satélites refletem mais luz solar e desenham trilhas brilhantes no crepúsculo.
- Média de satélites em vista igual ou acima de 1 — cobertura quase contínua neste modelo idealizado.
- Inclinação abaixo de 60 graus: as regiões polares ficam fora da faixa das trilhas no solo.
- Planeje desorbitagem de fim de vida e prevenção de colisões desde o início; confira as regras atuais de mitigação de detritos.
```

![Interface](assets/print.png)

![Gráfico da teia de cascas](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara1464 demo                                  # demo determinística
./bin/ara1464 plan exemplo/constelacao.json         # planejar a partir de JSON
./bin/ara1464 plan exemplo/constelacao.json --lang pt
./bin/ara1464 grafico assets/grafico.svg            # gráfico SVG da teia
./bin/ara1464 serve                                 # http://127.0.0.1:14640
./bin/ara1464 --version
make check                                          # vet + testes + diff do gráfico
```

JSON de entrada: `{"name": "...", "planes": 36, "sats_per_plane": 18,
"altitude_km": 1200, "inclination_deg": 87.4, "min_elevation_deg": 10}`
(planos/satélites 1–200, altitude 160–36000 km, inclinação 0–180°,
elevação mínima 0–80°).

## API (só local, 127.0.0.1:14640)

- `GET /api/health` → `{"ok":true,"agente":"ara1464","porta":14640}`
- `GET /api/demo` → resultado da casca demo em JSON
- `POST /api/plan` → resultado do plano em JSON (400 em entrada inválida)

## Testes

`make test` roda `go vet` e `go test`: física orbital (período de Kepler,
geometria da pegada, latência, monotonicidade de cobertura/revisita,
score e faixas de impacto no céu, validação de entrada), API
health/demo/plan/erros, gráfico determinístico, página trilíngue (seletor
EN/PT/ES, conjuntos de chaves i18n equivalentes, toda nota/faixa
traduzida) e os três READMEs linkados. `make check` também compara
`assets/grafico.svg` com uma nova execução de `grafico` e exercita
`demo` + `plan` no exemplo.

## Privacidade

Local-first: o servidor escuta só em `127.0.0.1:14640`, sem rede externa,
sem CDN, sem telemetria, sem dependências. Nada sai da sua máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
