<p align="center"><img src="assets/demo.gif" alt="ARA 2072 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2072 logo" width="120"></p>

# ARA 2072 — Caderno de Próteses Neurais

**Próteses, feedback e reabilitação — sessão a sessão, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2072/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 2072 é um caderno de tecnologia de reabilitação: registre sessões com força de preensão, latência de feedback sensorial, sucesso nas tarefas e fadiga, e ele calcula um escore transparente de prontidão por sessão, a tendência entre sessões e a melhor sessão até aqui.

- Fórmula de escore transparente (sucesso, preensão, latência de feedback, fadiga)
- Tendência e melhor sessão detectadas no caderno
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 2072](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara2072 demo
./bin/ara2072 notebook exemplo/sessoes.json
./bin/ara2072 grafico assets/grafico.svg
./bin/ara2072 serve   # http://127.0.0.1:20720
make check
```

## Demo determinística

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

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2072","porta":20720}` |
| GET | `/api/demo?lang=en\|pt\|es` | deterministic demo result |
| POST | `/api/notebook` | pontua sessões `{sessions:[{grip_n,feedback_ms,success_rate,fatigue}], lang}` ou uma sessão única |

## Testes

`make check` roda a suíte de testes (incluindo as checagens trilíngues de UI/README), regenera o gráfico e compara byte a byte, e executa a demo e o comando do exemplo.

## Privacidade

Roda só em `127.0.0.1:20720`. Sem rede externa, sem CDN, sem telemetria, sem contas. Só biblioteca padrão, zero dependências. Suas entradas nunca saem desta máquina.

## Limites honestos

Apenas caderno de reflexão — **não é dispositivo médico**. Não controla nenhuma prótese, não prescreve exercícios e não substitui protesistas, fisioterapeutas ou médicos. Os escores são um modelo didático simplificado; decisões de reabilitação pertencem à equipe que conhece a pessoa.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
