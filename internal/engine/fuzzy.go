package engine

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"lab3/internal/domain"
)

func Membership(term domain.Term, x float64) float64 {
	switch term.FuncType {
	case "triangle":
		if len(term.Params) != 3 {
			return 0
		}
		a, b, c := term.Params[0], term.Params[1], term.Params[2]
		if x <= a || x >= c {
			return 0
		}
		if x == b {
			return 1
		}
		if x < b {
			if b-a == 0 {
				return 1
			}
			return clamp01((x - a) / (b - a))
		}
		if c-b == 0 {
			return 1
		}
		return clamp01((c - x) / (c - b))

	case "gaussian":
		if len(term.Params) != 2 {
			return 0
		}
		mean, sigma := term.Params[0], term.Params[1]
		if sigma <= 0 {
			if x == mean {
				return 1
			}
			return 0
		}
		d := x - mean
		return clamp01(math.Exp(-(d * d) / (2 * sigma * sigma)))

	default: // "trapezoid": [a, b, c, d]
		if len(term.Params) != 4 {
			return 0
		}
		a, b, c, d := term.Params[0], term.Params[1], term.Params[2], term.Params[3]
		if x <= a || x >= d {
			return 0
		}
		if x >= b && x <= c {
			return 1
		}
		if x < b {
			if b-a == 0 {
				return 1
			}
			return clamp01((x - a) / (b - a))
		}
		if d-c == 0 {
			return 1
		}
		return clamp01((d - x) / (d - c))
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func EvaluateFuzzy(
	vars []domain.Variable,
	rules []domain.FuzzyRule,
	inputs map[int]float64,
	outVarID int,
) (domain.InferenceResult, error) {
	varMap := make(map[int]domain.Variable, len(vars))
	termMap := make(map[int]domain.Term)
	for _, v := range vars {
		varMap[v.ID] = v
		for _, t := range v.Terms {
			termMap[t.ID] = t
		}
	}

	outVar, ok := varMap[outVarID]
	if !ok {
		return domain.InferenceResult{}, fmt.Errorf("выходная переменная id=%d не найдена", outVarID)
	}

	degreeLookup := make(map[int]float64)
	fuzzified := make([]domain.FuzzifiedInput, 0, len(inputs))

	varIDs := make([]int, 0, len(inputs))
	for id := range inputs {
		varIDs = append(varIDs, id)
	}
	sort.Ints(varIDs)

	for _, vid := range varIDs {
		val := inputs[vid]
		v, exists := varMap[vid]
		if !exists {
			continue
		}
		degMap := make(map[string]float64, len(v.Terms))
		for _, t := range v.Terms {
			mu := Membership(t, val)
			degreeLookup[t.ID] = mu
			degMap[t.Name] = math.Round(mu*1000) / 1000
		}
		fuzzified = append(fuzzified, domain.FuzzifiedInput{
			VarID:      v.ID,
			VarName:    v.Name,
			InputValue: val,
			Degrees:    degMap,
		})
	}

	const steps = 200
	startX, endX := outVar.RangeStart, outVar.RangeEnd
	if endX <= startX {
		startX, endX = 0, 100
	}
	stepSize := (endX - startX) / float64(steps)
	aggY := make([]float64, steps+1)

	fired := make([]domain.FiredRuleTrace, 0)
	explanation := make([]string, 0)

	for _, r := range rules {
		if len(r.Parsed.Conditions) == 0 || r.Parsed.OutVarID != outVarID {
			continue
		}
		outTerm, hasOutTerm := termMap[r.Parsed.OutTermID]
		if !hasOutTerm {
			continue
		}

		var currentStrength float64
		condSteps := make([]string, 0, len(r.Parsed.Conditions))
		humanConds := make([]string, 0, len(r.Parsed.Conditions))

		for idx, cond := range r.Parsed.Conditions {
			condVar := varMap[cond.VarID]
			condTerm := termMap[cond.TermID]
			mu := degreeLookup[cond.TermID]

			condText := fmt.Sprintf("%s = %s (μ=%.3f)", condVar.Name, condTerm.Name, mu)
			humanConds = append(humanConds, fmt.Sprintf("%s = %s", condVar.Name, condTerm.Name))

			if idx == 0 {
				currentStrength = mu
				condSteps = append(condSteps, "Старт: "+condText)
				continue
			}

			if cond.LogicOp == "|" {
				before := currentStrength
				currentStrength = math.Max(currentStrength, mu)
				condSteps = append(condSteps, fmt.Sprintf("| ИЛИ: max(%.3f, %.3f) = %.3f [%s]", before, mu, currentStrength, condText))
			} else {
				before := currentStrength
				currentStrength = math.Min(currentStrength, mu)
				condSteps = append(condSteps, fmt.Sprintf("& И: min(%.3f, %.3f) = %.3f [%s]", before, mu, currentStrength, condText))
			}
		}

		if currentStrength > 0 {
			for i := 0; i <= steps; i++ {
				x := startX + float64(i)*stepSize
				clipped := math.Min(currentStrength, Membership(outTerm, x))
				if clipped > aggY[i] {
					aggY[i] = clipped
				}
			}

			humanRule := fmt.Sprintf("ЕСЛИ %s ТО %s = %s",
				strings.Join(humanConds, " И "),
				outVar.Name,
				outTerm.Name,
			)
			fired = append(fired, domain.FiredRuleTrace{
				RuleID:         r.ID,
				RawExpression:  r.RawExpression,
				HumanRule:      humanRule,
				Activation:     math.Round(currentStrength*1000) / 1000,
				ConditionSteps: condSteps,
			})
			explanation = append(explanation, fmt.Sprintf(
				"Правило #%d (%s) сработало со степенью %.3f → %s",
				r.ID, humanRule, currentStrength, strings.Join(condSteps, "; "),
			))
		}
	}

	var num, den float64
	curve := make([]domain.CurvePoint, 0, steps+1)
	for i := 0; i <= steps; i++ {
		x := startX + float64(i)*stepSize
		y := aggY[i]
		num += x * y
		den += y
		curve = append(curve, domain.CurvePoint{
			X: math.Round(x*100) / 100,
			Y: math.Round(y*1000) / 1000,
		})
	}

	crisp := startX
	if den > 0 {
		crisp = num / den
	} else {
		explanation = append(explanation, "Ни одно правило не сработало с ненулевой степенью; возвращена начальная граница шкалы.")
	}

	domTerm := ""
	domDeg := 0.0
	for _, t := range outVar.Terms {
		d := Membership(t, crisp)
		if d >= domDeg {
			domDeg = d
			domTerm = t.Name
		}
	}

	return domain.InferenceResult{
		OutVarID:         outVar.ID,
		OutVarName:       outVar.Name,
		CrispOutput:      math.Round(crisp*100) / 100,
		DominantTerm:     domTerm,
		DominantDegree:   math.Round(domDeg*1000) / 1000,
		FuzzifiedInputs:  fuzzified,
		FiredRules:       fired,
		OutputCurve:      curve,
		ExplanationLines: explanation,
	}, nil
}
