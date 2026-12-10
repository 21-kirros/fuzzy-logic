package parser

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"lab3/internal/domain"
)

var condRegex = regexp.MustCompile(`^\s*(\d+)\s*(=|!=|<=|>=|<|>)\s*(\d+)\s*$`)

// ParseAndValidate разбирает строку вида: ЕСЛИ 4 = 10 & 3 = 7 & 2 < 5 ТО 3
func ParseAndValidate(
	raw string,
	vars map[int]domain.Variable,
	vals map[int]domain.VariableValue,
	actions map[int]domain.Action,
) (domain.ParsedRule, error) {
	text := strings.TrimSpace(raw)
	if !strings.HasPrefix(text, "ЕСЛИ ") {
		return domain.ParsedRule{}, errors.New("правило должно начинаться со слова 'ЕСЛИ'")
	}

	parts := strings.Split(text, " ТО ")
	if len(parts) != 2 {
		return domain.ParsedRule{}, errors.New("правило должно содержать ровно одно ключевое слово 'ТО'")
	}

	antecedent := strings.TrimSpace(strings.TrimPrefix(parts[0], "ЕСЛИ"))
	consequent := strings.TrimSpace(parts[1])

	if antecedent == "" {
		return domain.ParsedRule{}, errors.New("пустая часть условия после 'ЕСЛИ'")
	}

	actionID, err := strconv.Atoi(consequent)
	if err != nil {
		return domain.ParsedRule{}, fmt.Errorf("после 'ТО' должен быть числовой ID действия, получено: %q", consequent)
	}
	if _, ok := actions[actionID]; !ok {
		return domain.ParsedRule{}, fmt.Errorf("действие с ID=%d не найдено в базе знаний", actionID)
	}

	conditions, err := parseAntecedent(antecedent, vars, vals)
	if err != nil {
		return domain.ParsedRule{}, err
	}

	return domain.ParsedRule{
		Conditions: conditions,
		ActionID:   actionID,
	}, nil
}

func parseAntecedent(expr string, vars map[int]domain.Variable, vals map[int]domain.VariableValue) ([]domain.Condition, error) {
	// Разбиваем выражение на токены условий и логических связок (&, |)
	var rawConds []string
	var logicOps []string

	current := strings.Builder{}
	for _, r := range expr {
		if r == '&' || r == '|' {
			rawConds = append(rawConds, current.String())
			logicOps = append(logicOps, string(r))
			current.Reset()
		} else {
			current.WriteRune(r)
		}
	}
	rawConds = append(rawConds, current.String())

	var result []domain.Condition
	for i, rc := range rawConds {
		matches := condRegex.FindStringSubmatch(rc)
		if matches == nil {
			return nil, fmt.Errorf("некорректный формат условия %q (ожидается: <var_id> = <value_id>)", strings.TrimSpace(rc))
		}

		varID, _ := strconv.Atoi(matches[1])
		op := matches[2]
		valID, _ := strconv.Atoi(matches[3])

		v, ok := vars[varID]
		if !ok {
			return nil, fmt.Errorf("переменная с ID=%d не существует", varID)
		}
		val, ok := vals[valID]
		if !ok {
			return nil, fmt.Errorf("значение с ID=%d не существует", valID)
		}
		if val.VariableID != varID {
			return nil, fmt.Errorf("значение ID=%d не принадлежит переменной %q (ID=%d)", valID, v.Name, varID)
		}

		lOp := ""
		if i > 0 {
			lOp = logicOps[i-1]
		}

		result = append(result, domain.Condition{
			VarID:    varID,
			Operator: op,
			ValID:    valID,
			LogicOp:  lOp,
		})
	}
	return result, nil
}
