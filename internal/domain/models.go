package domain

type Variable struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	RangeStart float64 `json:"range_start"`
	RangeEnd   float64 `json:"range_end"`
	IsOutput   bool    `json:"is_output"`
	Terms      []Term  `json:"terms,omitempty"`
}

type Term struct {
	ID         int       `json:"id"`
	VariableID int       `json:"variable_id"`
	Name       string    `json:"name"`
	FuncType   string    `json:"func_type"` // "trapezoid", "triangle", "gaussian"
	Params     []float64 `json:"params"`    // trapezoid: [a,b,c,d], triangle: [a,b,c], gaussian: [mean,sigma]
}

type FuzzyCondition struct {
	VarID   int    `json:"var_id"`
	TermID  int    `json:"term_id"`
	LogicOp string `json:"logic_op"` // "", "&", "|"
}

type ParsedFuzzyRule struct {
	Conditions []FuzzyCondition `json:"conditions"`
	OutVarID   int              `json:"out_var_id"`
	OutTermID  int              `json:"out_term_id"`
}

type FuzzyRule struct {
	ID            int             `json:"id"`
	RawExpression string          `json:"raw_expression"`
	Parsed        ParsedFuzzyRule `json:"parsed"`
}

type FuzzifiedInput struct {
	VarID      int                `json:"var_id"`
	VarName    string             `json:"var_name"`
	InputValue float64            `json:"input_value"`
	Degrees    map[string]float64 `json:"degrees"`
}

type FiredRuleTrace struct {
	RuleID         int      `json:"rule_id"`
	RawExpression  string   `json:"raw_expression"`
	HumanRule      string   `json:"human_rule"`
	Activation     float64  `json:"activation"`
	ConditionSteps []string `json:"condition_steps"`
}

type CurvePoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type EvaluateRequest struct {
	Inputs   map[int]float64 `json:"inputs"`
	OutVarID int             `json:"out_var_id"`
}

type InferenceResult struct {
	OutVarID         int              `json:"out_var_id"`
	OutVarName       string           `json:"out_var_name"`
	CrispOutput      float64          `json:"crisp_output"`
	DominantTerm     string           `json:"dominant_term"`
	DominantDegree   float64          `json:"dominant_degree"`
	FuzzifiedInputs  []FuzzifiedInput `json:"fuzzified_inputs"`
	FiredRules       []FiredRuleTrace `json:"fired_rules"`
	OutputCurve      []CurvePoint     `json:"output_curve"`
	ExplanationLines []string         `json:"explanation_lines"`
}
