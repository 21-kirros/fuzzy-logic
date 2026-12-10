package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"lab3/internal/domain"
	"lab3/internal/engine"
	"lab3/internal/parser"
	"lab3/internal/repository"
)

type Handler struct {
	repo *repository.PostgresRepo
}

func NewHandler(repo *repository.PostgresRepo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", h.getState)
	mux.HandleFunc("POST /api/variables", h.createVariable)
	mux.HandleFunc("POST /api/values", h.createValue)
	mux.HandleFunc("DELETE /api/values/{id}", h.deleteValue)
	mux.HandleFunc("POST /api/actions", h.createAction)
	mux.HandleFunc("DELETE /api/actions/{id}", h.deleteAction)
	mux.HandleFunc("POST /api/rules", h.createRule)
	mux.HandleFunc("DELETE /api/rules/{id}", h.deleteRule)
	mux.HandleFunc("POST /api/evaluate", h.evaluate)
}

func (h *Handler) getState(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars, err := h.repo.ListVariables(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	vals, err := h.repo.ListAllValues(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	actions, err := h.repo.ListActions(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rules, err := h.repo.ListRules(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"variables": vars,
		"values":    vals,
		"actions":   actions,
		"rules":     rules,
	})
}

func (h *Handler) createVariable(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		writeErr(w, http.StatusBadRequest, "имя переменной не может быть пустым")
		return
	}
	v, err := h.repo.CreateVariable(r.Context(), req.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *Handler) createValue(w http.ResponseWriter, r *http.Request) {
	var req domain.VariableValue
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.VariableID == 0 {
		writeErr(w, http.StatusBadRequest, "некорректные данные значения")
		return
	}
	if req.TextValue == "" && req.NumValue == nil {
		writeErr(w, http.StatusBadRequest, "укажите текстовое или числовое значение")
		return
	}
	v, err := h.repo.CreateValue(r.Context(), req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *Handler) deleteValue(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.DeleteValue(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Description == "" {
		writeErr(w, http.StatusBadRequest, "описание действия не может быть пустым")
		return
	}
	a, err := h.repo.CreateAction(r.Context(), req.Description)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *Handler) deleteAction(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.DeleteAction(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createRule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RawExpression string `json:"raw_expression"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	ctx := r.Context()
	varsMap, valsMap, actsMap, err := h.loadLookups(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	parsed, err := parser.ParseAndValidate(req.RawExpression, varsMap, valsMap, actsMap)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	rule, err := h.repo.CreateRule(ctx, req.RawExpression, parsed)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (h *Handler) deleteRule(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.DeleteRule(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) evaluate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Facts []domain.Fact `json:"facts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	ctx := r.Context()
	varsMap, valsMap, actsMap, err := h.loadLookups(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rules, err := h.repo.ListRules(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	res := engine.Evaluate(req.Facts, rules, varsMap, valsMap, actsMap)
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) loadLookups(ctx context.Context) (map[int]domain.Variable, map[int]domain.VariableValue, map[int]domain.Action, error) {
	vars, err := h.repo.ListVariables(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	vals, err := h.repo.ListAllValues(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	acts, err := h.repo.ListActions(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	varsMap := make(map[int]domain.Variable, len(vars))
	for _, v := range vars {
		varsMap[v.ID] = v
	}
	valsMap := make(map[int]domain.VariableValue, len(vals))
	for _, v := range vals {
		valsMap[v.ID] = v
	}
	actsMap := make(map[int]domain.Action, len(acts))
	for _, a := range acts {
		actsMap[a.ID] = a
	}
	return varsMap, valsMap, actsMap, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
