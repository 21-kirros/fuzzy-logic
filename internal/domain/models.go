package domain

type Variable struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type VariableValue struct {
	ID         int      `json:"id"`
	VariableID int      `json:"variable_id"`
	TextValue  string   `json:"text_value"`
	NumValue   *float64 `json:"num_value"`
}

type Action struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
}

// Condition описывает элементарное условие: <var_id> <op> <val_id>
type Condition struct {
	VarID    int    `json:"var_id"`
	Operator string `json:"operator"` // "=", "<", ">", "<=", ">=", "!="
	ValID    int    `json:"val_id"`
	LogicOp  string `json:"logic_op"` // "&", "|" или "" для первого условия
}

type ParsedRule struct {
	Conditions []Condition `json:"conditions"`
	ActionID   int         `json:"action_id"`
}

type Rule struct {
	ID            int        `json:"id"`
	RawExpression string     `json:"raw_expression"`
	Parsed        ParsedRule `json:"parsed"`
}

// Fact — факт в рабочей памяти (переменная = выбранное значение)
type Fact struct {
	VariableID int `json:"variable_id"`
	ValueID    int `json:"value_id"`
}

// InferenceResult — результат работы машины вывода с объяснением
type InferenceResult struct {
	TriggeredRules []TriggeredRuleInfo `json:"triggered_rules"`
	Conclusion     string              `json:"conclusion"`
}

type TriggeredRuleInfo struct {
	RuleID      int    `json:"rule_id"`
	RawRule     string `json:"raw_rule"`
	HumanRule   string `json:"human_rule"`
	ActionText  string `json:"action_text"`
	Explanation string `json:"explanation"`
}
