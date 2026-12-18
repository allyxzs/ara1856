<p align="center"><img src="assets/demo.gif" alt="ARA 1856 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1856 logo" width="120"></p>

# ARA 1856 — Planificador de Viaje con Mascotas

**Tamaño del transportín, agua, pausas y documentos para viajar con tu mascota — localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1856/actions/workflows/ci.yml/badge.svg)

## Qué hace

Para cada mascota, revisa el volumen del transportín y la heurística de tamaño de cabina, estima agua y pausas de confort según la duración, cuenta los documentos a preparar y recibe una nota de preparación con avisos claros.

- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código
- Sin dependencias externas. Solo biblioteca estándar. (Go)

## Interfaz

![ARA 1856](assets/print.png)

## Demo determinista (sin conexión, datos ficticios fijos) — resultados clave

| | |
|---|---|
| Mascotas | 2 |
| Listos para cabina | 1 |
| Agua para llevar (ml) | 670 |
| Pausas de confort | 2 |
| Preparación media (0–100) | 90 |
| Documentos a preparar | 6 |

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

```bash
./bin/ara1856 demo
./bin/ara1856 plan exemplo/plano.json
./bin/ara1856 grafico assets/grafico.svg
./bin/ara1856 serve   # http://127.0.0.1:18560
make check           # verificación completa: pruebas + diff del gráfico + demo + ejemplo
```

## API JSON local

- `GET /api/health` → `{"ok":true,"agente":"ara1856","porta":18560}`
- `GET /api/demo` → demo input + result
- `POST /api/plan` with the JSON shape of `exemplo/plano.json`

## Pruebas

```bash
make test
```

Tests cover the domain calculations, the three interface languages (same
i18n key set in EN/PT/ES, selector, saved preference) and that the three
READMEs exist and link to each other.

## Privacidad

Todo corre en tu máquina: el servidor escucha solo en `127.0.0.1:18560`, sin cuentas, sin llamadas a la nube, sin CDN y sin telemetría. Tus datos nunca salen de la computadora.

## Límites honestos

Las reglas de transportín y documentos varían por aerolínea, país y especie y cambian a menudo. Este planificador es una ayuda de lista de verificación, no asesoría veterinaria ni oficial — confirma las reglas actuales con la aerolínea y tu veterinario antes de viajar.

## Licencia

MIT — ver [LICENSE](LICENSE).
