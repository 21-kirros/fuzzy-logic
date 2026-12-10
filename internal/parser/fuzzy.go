package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"lab3/internal/domain"
)

var (
	ruleRe = regexp.MustCompile(`(?i)^\s*ЕСЛИ\s+(.+?)\s+ТО\s+(.+?)\s*$`)
	condRe = regexp.MustCompile(`^\s*(\d+)\s*=\s*(\d+)\s*$`)
	outRe  = regexp.MustCompile(`^\s*(\d+)\s*=\s*(\d+)\s*$`)
)

func ParseFuzzyRule(raw string, vars []domain.Variable) (domain.ParsedFuzzyRule, error) {
	m := ruleRe.FindStringSubmatch(raw)
	if m == nil {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("ожидается формат «ЕСЛИ <var_id> = <term_id> [&|] ... ТО <out_var_id> = <out_term_id>»")
	}

	lhsPart := strings.TrimSpace(m[1])
	rhsPart := strings.TrimSpace(m[2])

	varMap := make(map[int]domain.Variable, len(vars))
	termOwner := make(map[int]int)
	for _, v := range vars {
		varMap[v.ID] = v
		for _, t := range v.Terms {
			termOwner[t.ID] = v.ID
		}
	}

	outMatch := outRe.FindStringSubmatch(rhsPart)
	if outMatch == nil {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("после ТО ожидается формат «<out_var_id> = <out_term_id>»")
	}
	outVarID, err := strconv.Atoi(outMatch[1])
	if err != nil {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("некорректный id выходной переменной")
	}
	outTermID, err := strconv.Atoi(outMatch[2])
	if err != nil {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("некорректный id выходного терма")
	}

	outVar, ok := varMap[outVarID]
	if !ok {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("выходная переменная id=%d не найдена", outVarID)
	}
	if !outVar.IsOutput {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("переменная #%d (%s) не отмечена как выходная", outVarID, outVar.Name)
	}
	if ownerID, exists := termOwner[outTermID]; !exists || ownerID != outVarID {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("выходной терм id=%d не принадлежит переменной #%d", outTermID, outVarID)
	}

	type rawChunk struct {
		logicOp string
		expr    string
	}
	chunks := make([]rawChunk, 0)
	pendingOp := ""
	start := 0

	for i := 0; i < len(lhsPart); i++ {
		ch := lhsPart[i]
		if ch == '&' || ch == '|' {
			expr := strings.TrimSpace(lhsPart[start:i])
			if expr == "" {
				return domain.ParsedFuzzyRule{}, fmt.Errorf("пустое условие рядом с «%c»", ch)
			}
			chunks = append(chunks, rawChunk{logicOp: pendingOp, expr: expr})
			pendingOp = string(ch)
			start = i + 1
		}
	}
	tail := strings.TrimSpace(lhsPart[start:])
	if tail == "" {
		return domain.ParsedFuzzyRule{}, fmt.Errorf("правило не может заканчиваться оператором «%s»", pendingOp)
	}
	chunks = append(chunks, rawChunk{logicOp: pendingOp, expr: tail})

	conditions := make([]domain.FuzzyCondition, 0, len(chunks))
	for _, ch := range chunks {
		cm := condRe.FindStringSubmatch(ch.expr)
		if cm == nil {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("некорректное условие «%s»: нужно «<var_id> = <term_id>»", ch.expr)
		}
		varID, err := strconv.Atoi(cm[1])
		if err != nil {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("некорректный id переменной в «%s»", ch.expr)
		}
		termID, err := strconv.Atoi(cm[2])
		if err != nil {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("некорректный id терма в «%s»", ch.expr)
		}

		v, exists := varMap[varID]
		if !exists {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("переменная id=%d не найдена", varID)
		}
		if v.IsOutput {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("выходную переменную #%d (%s) нельзя использовать в условии ЕСЛИ", varID, v.Name)
		}
		if ownerID, tExists := termOwner[termID]; !tExists || ownerID != varID {
			return domain.ParsedFuzzyRule{}, fmt.Errorf("терм id=%d не принадлежит переменной #%d (%s)", termID, varID, v.Name)
		}

		conditions = append(conditions, domain.FuzzyCondition{
			VarID:   varID,
			TermID:  termID,
			LogicOp: ch.logicOp,
		})
	}

	return domain.ParsedFuzzyRule{
		Conditions: conditions,
		OutVarID:   outVarID,
		OutTermID:  outTermID,
	}, nil
}
