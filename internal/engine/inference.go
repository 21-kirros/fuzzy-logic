package engine

import (
	"fmt"
	"strings"

	"lab3/internal/domain"
)

// Evaluate выполняет прямой логический вывод по фактам рабочей памяти и строит объяснение
func Evaluate(
	facts []domain.Fact,
	rules []domain.Rule,
	vars map[int]domain.Variable,
	vals map[int]domain.VariableValue,
	actions map[int]domain.Action,
) domain.InferenceResult {
	workingMemory := make(map[int]domain.VariableValue)
	for _, f := range facts {
		if v, ok := vals[f.ValueID]; ok && v.VariableID == f.VariableID {
			workingMemory[f.VariableID] = v
		}
	}

	var triggered []domain.TriggeredRuleInfo
	for _, rule := range rules {
		matched, trace := checkRule(rule.Parsed, workingMemory, vars, vals)
		if matched {
			act := actions[rule.Parsed.ActionID]
			humanRule := formatHumanRule(rule.Parsed, vars, vals, act)
			triggered = append(triggered, domain.TriggeredRuleInfo{
				RuleID:      rule.ID,
				RawRule:     rule.RawExpression,
				HumanRule:   humanRule,
				ActionText:  act.Description,
				Explanation: fmt.Sprintf("Правило #%d сработало, так как: %s → Рекомендуемое действие: «%s»", rule.ID, strings.Join(trace, "; "), act.Description),
			})
		}
	}

	conclusion := "Ни одно правило из базы знаний не подошло под заданные факты."
	if len(triggered) > 0 {
		var acts []string
		for _, t := range triggered {
			acts = append(acts, t.ActionText)
		}
		conclusion = "Вывод завершён. Сработало правил: " + fmt.Sprintf("%d. Итог: %s", len(triggered), strings.Join(acts, ", "))
	}

	return domain.InferenceResult{
		TriggeredRules: triggered,
		Conclusion:     conclusion,
	}
}

func checkRule(
	parsed domain.ParsedRule,
	wm map[int]domain.VariableValue,
	vars map[int]domain.Variable,
	vals map[int]domain.VariableValue,
) (bool, []string) {
	var result bool
	var trace []string

	for i, cond := range parsed.Conditions {
		factVal, exists := wm[cond.VarID]
		targetVal := vals[cond.ValID]
		condOK := false
		reason := ""

		if exists {
			condOK = compareValues(factVal, targetVal, cond.Operator)
			if condOK {
				reason = fmt.Sprintf("%s (%s) %s %s", vars[cond.VarID].Name, formatVal(factVal), cond.Operator, formatVal(targetVal))
			}
		}

		if i == 0 {
			result = condOK
		} else if cond.LogicOp == "&" {
			result = result && condOK
		} else if cond.LogicOp == "|" {
			result = result || condOK
		}

		if condOK && reason != "" {
			trace = append(trace, reason)
		}
	}
	return result, trace
}

func compareValues(fact, target domain.VariableValue, op string) bool {
	if fact.NumValue != nil && target.NumValue != nil {
		a, b := *fact.NumValue, *target.NumValue
		switch op {
		case "=":
			return a == b
		case "!=":
			return a != b
		case "<":
			return a < b
		case ">":
			return a > b
		case "<=":
			return a <= b
		case ">=":
			return a >= b
		}
	}
	switch op {
	case "=":
		return fact.ID == target.ID || fact.TextValue == target.TextValue
	case "!=":
		return fact.ID != target.ID && fact.TextValue != target.TextValue
	}
	return false
}

func formatVal(v domain.VariableValue) string {
	if v.TextValue != "" && v.NumValue != nil {
		return fmt.Sprintf("%s (%.2f)", v.TextValue, *v.NumValue)
	}
	if v.NumValue != nil {
		return fmt.Sprintf("%.2f", *v.NumValue)
	}
	return v.TextValue
}

func formatHumanRule(p domain.ParsedRule, vars map[int]domain.Variable, vals map[int]domain.VariableValue, act domain.Action) string {
	var sb strings.Builder
	sb.WriteString("ЕСЛИ ")
	for i, c := range p.Conditions {
		if i > 0 {
			opWord := "И"
			if c.LogicOp == "|" {
				opWord = "ИЛИ"
			}
			sb.WriteString(" " + opWord + " ")
		}
		sb.WriteString(fmt.Sprintf("%s %s %s", vars[c.VarID].Name, c.Operator, formatVal(vals[c.ValID])))
	}
	sb.WriteString(" ТО " + act.Description)
	return sb.String()
}
