<p align="center"><img src="assets/demo.gif" alt="ARA 2072 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2072 logo" width="120"></p>

# ARA 2072 — Cuaderno de Prótesis Neurales

**Prótesis, retroalimentación y rehabilitación — sesión a sesión, solo en su máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2072/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2072 es un cuaderno de tecnología de rehabilitación: registre sesiones con fuerza de agarre, latencia de retroalimentación sensorial, éxito en tareas y fatiga, y calcula una puntuación transparente de preparación por sesión, la tendencia entre sesiones y la mejor sesión hasta ahora.

- Fórmula de puntuación transparente (éxito, agarre, latencia de retroalimentación, fatiga)
- Tendencia y mejor sesión detectadas en el cuaderno
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 2072](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar de Go.

```bash
./bin/ara2072 demo
./bin/ara2072 notebook exemplo/sessoes.json
./bin/ara2072 grafico assets/grafico.svg
./bin/ara2072 serve   # http://127.0.0.1:20720
make check
```

## Demo determinista

```text
ARA 2072 — Neural Prosthetics Notebook (demo, 2026-12-18)
score 64.8
Demo notebook, 5 sessions (2026-12-18)
- Session 1 · score 47.0 · grip 14 N · feedback 220 ms · success 52% · fatigue 7/10
- Session 2 · score 56.7 · grip 18 N · feedback 180 ms · success 62% · fatigue 6/10
- Session 3 · score 65.6 · grip 22 N · feedback 150 ms · success 71% · fatigue 5/10
- Session 4 · score 73.9 · grip 26 N · feedback 120 ms · success 79% · fatigue 4/10
- Session 5 · score 81.0 · grip 29 N · feedback 95 ms · success 86% · fatigue 3/10
- Trend first to last: +34.0 points
- Best session: session 5 (81.0)
! Reflection notebook only — not a medical device, controls no prosthesis.
! Pain, skin issues or sudden drops mean stop and talk to the care team.
! Scores are a simplified teaching model, not a clinical assessment.
```

## Ejemplo de entrada

Vea [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2072","porta":20720}` |
| GET | `/api/demo?lang=en\|pt\|es` | deterministic demo result |
| POST | `/api/notebook` | puntúa sesiones `{sessions:[{grip_n,feedback_ms,success_rate,fatigue}], lang}` o una sesión única |

## Pruebas

`make check` ejecuta la suite de pruebas (incluidas las comprobaciones trilingües de UI/README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando del ejemplo.

## Privacidad

Funciona solo en `127.0.0.1:20720`. Sin red externa, sin CDN, sin telemetría, sin cuentas. Solo biblioteca estándar, cero dependencias. Sus datos nunca salen de esta máquina.

## Límites honestos

Solo un cuaderno de reflexión — **no es un dispositivo médico**. No controla ninguna prótesis, no prescribe ejercicios y no reemplaza a protesistas, fisioterapeutas ni médicos. Las puntuaciones son un modelo didáctico simplificado; las decisiones de rehabilitación pertenecen al equipo que conoce a la persona.

## Licencia

MIT © 2026 allyxzs. Vea [LICENSE](LICENSE).
