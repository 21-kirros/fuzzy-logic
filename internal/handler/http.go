package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"lab3/internal/domain"
	"lab3/internal/engine"
	"lab3/internal/parser"
)

type Store interface {
	CreateVariable(ctx context.Context, name string, start, end float64, isOutput bool) (domain.Variable, error)
	DeleteVariable(ctx context.Context, id int) error
	CreateTerm(ctx context.Context, varID int, name, funcType string, params []float64) (domain.Term, error)
	DeleteTerm(ctx context.Context, termID int) error
	ListVariablesWithTerms(ctx context.Context) ([]domain.Variable, error)
	CreateRule(ctx context.Context, rawExpr string, parsed domain.ParsedFuzzyRule) (domain.FuzzyRule, error)
	DeleteRule(ctx context.Context, ruleID int) error
	ListRules(ctx context.Context) ([]domain.FuzzyRule, error)
}

type Handler struct {
	store Store
	webFS fs.FS
}

func New(store Store, webFS fs.FS) *Handler {
	return &Handler{store: store, webFS: webFS}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/api/state", h.handleGetState)

	mux.HandleFunc("/api/variables", h.handleVariables)
	mux.HandleFunc("/api/variables/", h.handleVariableByID)

	mux.HandleFunc("/api/terms", h.handleTerms)
	mux.HandleFunc("/api/terms/", h.handleTermByID)

	mux.HandleFunc("/api/rules", h.handleRules)
	mux.HandleFunc("/api/rules/", h.handleRuleByID)

	mux.HandleFunc("/api/evaluate", h.handleEvaluate)
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(h.webFS, "index.html")
	if err != nil {
		http.Error(w, "не удалось прочитать index.html: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Handler) handleGetState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	vars, err := h.store.ListVariablesWithTerms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	rules, err := h.store.ListRules(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"variables": vars,
		"rules":     rules,
	})
}

func (h *Handler) handleVariables(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Name       string  `json:"name"`
		RangeStart float64 `json:"range_start"`
		RangeEnd   float64 `json:"range_end"`
		IsOutput   bool    `json:"is_output"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "имя переменной обязательно")
		return
	}
	if req.RangeEnd <= req.RangeStart {
		writeError(w, http.StatusBadRequest, "верхняя граница диапазона должна быть больше нижней")
		return
	}

	v, err := h.store.CreateVariable(r.Context(), req.Name, req.RangeStart, req.RangeEnd, req.IsOutput)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *Handler) handleVariableByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTrailingID(r.URL.Path, "/api/variables/")
	if !ok {
		writeError(w, http.StatusBadRequest, "некорректный id переменной")
		return
	}
	if r.Method != http.MethodDelete {
		methodNotAllowed(w)
		return
	}
	if err := h.store.DeleteVariable(r.Context(), id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) handleTerms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		VariableID int       `json:"variable_id"`
		Name       string    `json:"name"`
		FuncType   string    `json:"func_type"`
		Params     []float64 `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.VariableID <= 0 || req.Name == "" {
		writeError(w, http.StatusBadRequest, "укажите переменную и название терма")
		return
	}
	if req.FuncType == "" {
		req.FuncType = "trapezoid"
	}
	if err := validateTermParams(req.FuncType, req.Params); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.store.CreateTerm(r.Context(), req.VariableID, req.Name, req.FuncType, req.Params)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *Handler) handleTermByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTrailingID(r.URL.Path, "/api/terms/")
	if !ok {
		writeError(w, http.StatusBadRequest, "некорректный id терма")
		return
	}
	if r.Method != http.MethodDelete {
		methodNotAllowed(w)
		return
	}
	if err := h.store.DeleteTerm(r.Context(), id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) handleRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		RawExpression string `json:"raw_expression"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	req.RawExpression = strings.TrimSpace(req.RawExpression)
	if req.RawExpression == "" {
		writeError(w, http.StatusBadRequest, "текст правила не может быть пустым")
		return
	}

	vars, err := h.store.ListVariablesWithTerms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	parsed, err := parser.ParseFuzzyRule(req.RawExpression, vars)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	rule, err := h.store.CreateRule(r.Context(), req.RawExpression, parsed)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (h *Handler) handleRuleByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTrailingID(r.URL.Path, "/api/rules/")
	if !ok {
		writeError(w, http.StatusBadRequest, "некорректный id правила")
		return
	}
	if r.Method != http.MethodDelete {
		methodNotAllowed(w)
		return
	}
	if err := h.store.DeleteRule(r.Context(), id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req domain.EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if req.OutVarID <= 0 {
		writeError(w, http.StatusBadRequest, "выберите выходную переменную")
		return
	}

	vars, err := h.store.ListVariablesWithTerms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	rules, err := h.store.ListRules(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	res, err := engine.EvaluateFuzzy(vars, rules, req.Inputs, req.OutVarID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func validateTermParams(funcType string, params []float64) error {
	switch funcType {
	case "triangle":
		if len(params) != 3 {
			return fmt.Errorf("для треугольной функции нужно 3 параметра [a, b, c]")
		}
		if !(params[0] <= params[1] && params[1] <= params[2]) {
			return fmt.Errorf("параметры треугольника должны идти по неубыванию: a <= b <= c")
		}
	case "gaussian":
		if len(params) != 2 {
			return fmt.Errorf("для гауссовой функции нужно 2 параметра [mean, sigma]")
		}
		if params[1] <= 0 {
			return fmt.Errorf("sigma для гауссовой функции должна быть больше 0")
		}
	case "trapezoid":
		if len(params) != 4 {
			return fmt.Errorf("для трапециевидной функции нужно 4 параметра [a, b, c, d]")
		}
		if !(params[0] <= params[1] && params[1] <= params[2] && params[2] <= params[3]) {
			return fmt.Errorf("параметры трапеции должны идти по неубыванию: a <= b <= c <= d")
		}
	default:
		return fmt.Errorf("неизвестный тип функции принадлежности: %s", funcType)
	}
	return nil
}

func parseTrailingID(path, prefix string) (int, bool) {
	raw := strings.TrimPrefix(path, prefix)
	raw = strings.Trim(raw, "/")
	if raw == "" || strings.Contains(raw, "/") {
		return 0, false
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
}
