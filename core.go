
package main

import (
	"fmt"
	"math"
)

// Session is one rehabilitation training session (fictional units, teaching model).
type Session struct {
	GripN       float64 `json:"grip_n"`
	FeedbackMs  float64 `json:"feedback_ms"`
	SuccessRate float64 `json:"success_rate"`
	Fatigue     float64 `json:"fatigue"`
}

type Resultado struct {
	Score    float64  `json:"score"`
	Headline string   `json:"headline"`
	Lines    []string `json:"lines"`
	Limits   []string `json:"limits"`
}

func clamp(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }
func round1(v float64) float64       { return math.Round(v*10) / 10 }

// SessionScore: success 55 + grip 20 + feedback latency 15 + low fatigue 10.
func SessionScore(s Session) float64 {
	success := clamp(s.SuccessRate, 0, 1) * 55
	grip := clamp(s.GripN/40, 0, 1) * 20
	feedback := clamp(1-s.FeedbackMs/500, 0, 1) * 15
	fatigue := clamp(1-s.Fatigue/10, 0, 1) * 10
	return round1(success + grip + feedback + fatigue)
}

func t(lang, en, pt, es string) string {
	switch lang {
	case "pt":
		return pt
	case "es":
		return es
	default:
		return en
	}
}

func limits(lang string) []string {
	return []string{
		t(lang, "Reflection notebook only — not a medical device, controls no prosthesis.",
			"Apenas caderno de reflexão — não é dispositivo médico, não controla nenhuma prótese.",
			"Solo un cuaderno de reflexión — no es un dispositivo médico, no controla ninguna prótesis."),
		t(lang, "Pain, skin issues or sudden drops mean stop and talk to the care team.",
			"Dor, problemas de pele ou quedas bruscas significam parar e falar com a equipe de cuidado.",
			"Dolor, problemas de piel o caídas bruscas significan parar y hablar con el equipo de cuidado."),
		t(lang, "Scores are a simplified teaching model, not a clinical assessment.",
			"Os escores são um modelo didático simplificado, não uma avaliação clínica.",
			"Las puntuaciones son un modelo didáctico simplificado, no una evaluación clínica."),
	}
}

// Notebook aggregates sessions: per-session lines, average score, trend, best.
func Notebook(sessions []Session, lang string) Resultado {
	if len(sessions) == 0 {
		sessions = []Session{{GripN: 20, FeedbackMs: 150, SuccessRate: 0.7, Fatigue: 5}}
	}
	lines := []string{}
	sum, best, bestIdx := 0.0, -1.0, 0
	for i, s := range sessions {
		sc := SessionScore(s)
		sum += sc
		if sc > best {
			best, bestIdx = sc, i
		}
		lines = append(lines, fmt.Sprintf("%s %d · score %.1f · grip %.0f N · feedback %.0f ms · success %.0f%% · fatigue %.0f/10",
			t(lang, "Session", "Sessão", "Sesión"), i+1, sc, s.GripN, s.FeedbackMs, clamp(s.SuccessRate, 0, 1)*100, s.Fatigue))
	}
	avg := round1(sum / float64(len(sessions)))
	trend := round1(SessionScore(sessions[len(sessions)-1]) - SessionScore(sessions[0]))
	lines = append(lines,
		fmt.Sprintf("%s: %+.1f %s", t(lang, "Trend first to last", "Tendência primeira à última", "Tendencia primera a última"),
			trend, t(lang, "points", "pontos", "puntos")),
		fmt.Sprintf("%s: %s %d (%.1f)", t(lang, "Best session", "Melhor sessão", "Mejor sesión"),
			t(lang, "session", "sessão", "sesión"), bestIdx+1, best))
	headline := fmt.Sprintf("%s — %d %s", t(lang, "Readiness notebook", "Caderno de prontidão", "Cuaderno de preparación"),
		len(sessions), t(lang, "session(s)", "sessão(ões)", "sesión(es)"))
	return Resultado{Score: avg, Headline: headline, Lines: lines, Limits: limits(lang)}
}

func DemoSessions() []Session {
	return []Session{
		{GripN: 14, FeedbackMs: 220, SuccessRate: 0.52, Fatigue: 7},
		{GripN: 18, FeedbackMs: 180, SuccessRate: 0.62, Fatigue: 6},
		{GripN: 22, FeedbackMs: 150, SuccessRate: 0.71, Fatigue: 5},
		{GripN: 26, FeedbackMs: 120, SuccessRate: 0.79, Fatigue: 4},
		{GripN: 29, FeedbackMs: 95, SuccessRate: 0.86, Fatigue: 3},
	}
}

func Demo(lang string) Resultado {
	r := Notebook(DemoSessions(), lang)
	r.Headline = t(lang, "Demo notebook, 5 sessions (2026-12-18)",
		"Caderno demo, 5 sessões (2026-12-18)", "Cuaderno demo, 5 sesiones (2026-12-18)")
	return r
}
