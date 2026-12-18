<p align="center"><img src="assets/demo.gif" alt="ARA 1856 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1856 logo" width="120"></p>

# ARA 1856 — Planejador de Viagem com Pets

**Tamanho da caixa de transporte, água, pausas e documentos para viajar com seu pet — localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1856/actions/workflows/ci.yml/badge.svg)

## O que faz

Para cada pet, confira o volume da caixa de transporte e a heurística de tamanho de cabine, estime água e pausas de conforto para a duração da viagem, conte os documentos a preparar e receba uma nota de prontidão com alertas claros.

- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código
- Sem dependências externas. Só biblioteca padrão. (Go)

## Interface

![ARA 1856](assets/print.png)

## Demo determinística (offline, dados fictícios fixos) — resultados principais

| | |
|---|---|
| Pets | 2 |
| Prontos para cabine | 1 |
| Água para levar (ml) | 670 |
| Pausas de conforto | 2 |
| Prontidão média (0–100) | 90 |
| Documentos a preparar | 6 |

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

```bash
./bin/ara1856 demo
./bin/ara1856 plan exemplo/plano.json
./bin/ara1856 grafico assets/grafico.svg
./bin/ara1856 serve   # http://127.0.0.1:18560
make check           # verificação completa: testes + diff do gráfico + demo + exemplo
```

## API JSON local

- `GET /api/health` → `{"ok":true,"agente":"ara1856","porta":18560}`
- `GET /api/demo` → demo input + result
- `POST /api/plan` with the JSON shape of `exemplo/plano.json`

## Testes

```bash
make test
```

Tests cover the domain calculations, the three interface languages (same
i18n key set in EN/PT/ES, selector, saved preference) and that the three
READMEs exist and link to each other.

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1:18560`, sem contas, sem chamadas à nuvem, sem CDN e sem telemetria. Seus dados nunca saem do computador.

## Limites honestos

Regras de caixa de transporte e documentos variam por companhia, país e espécie e mudam com frequência. Este planejador é um auxílio de checklist, não orientação veterinária ou oficial — confirme as regras atuais com a transportadora e seu veterinário antes de viajar.

## Licença

MIT — veja [LICENSE](LICENSE).
