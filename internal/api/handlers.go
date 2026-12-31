package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"modbaselib/internal/engine"
	"modbaselib/internal/model"
	"modbaselib/internal/repository"
)

type simCacheEntry struct {
	result    *model.SimulationOptimizeResult
	expiresAt time.Time
}

type Handler struct {
	repo       *repository.Repository
	simMu      sync.Mutex
	simCache   map[string]simCacheEntry
	simJobs    *simJobStore
	sizingJobs *sizingJobStore
}

func NewHandler(repo *repository.Repository) *Handler {
	return &Handler{
		repo:       repo,
		simCache:   map[string]simCacheEntry{},
		simJobs:    newSimJobStore(),
		sizingJobs: newSizingJobStore(),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/health", h.handleHealth)
	mux.HandleFunc("GET /api/v1/dashboard/stats", h.handleDashboardStats)

	mux.HandleFunc("GET /api/v1/hardware", h.handleListHardware)
	mux.HandleFunc("POST /api/v1/hardware", h.handleCreateHardware)
	mux.HandleFunc("GET /api/v1/hardware/{id}", h.handleGetHardware)
	mux.HandleFunc("PUT /api/v1/hardware/{id}", h.handleUpdateHardware)
	mux.HandleFunc("DELETE /api/v1/hardware/{id}", h.handleDeleteHardware)

	// Canonical AI Card Profile aliases
	mux.HandleFunc("GET /api/v1/cards", h.handleListHardware)
	mux.HandleFunc("POST /api/v1/cards", h.handleCreateHardware)
	mux.HandleFunc("GET /api/v1/cards/{id}", h.handleGetHardware)
	mux.HandleFunc("PUT /api/v1/cards/{id}", h.handleUpdateHardware)
	mux.HandleFunc("DELETE /api/v1/cards/{id}", h.handleDeleteHardware)

	mux.HandleFunc("GET /api/v1/models", h.handleListModels)
	mux.HandleFunc("GET /api/v1/models/hf-metadata", h.handleFetchHFMetadata)
	mux.HandleFunc("POST /api/v1/models", h.handleCreateModel)
	mux.HandleFunc("GET /api/v1/models/{id}", h.handleGetModel)
	mux.HandleFunc("PUT /api/v1/models/{id}", h.handleUpdateModel)
	mux.HandleFunc("DELETE /api/v1/models/{id}", h.handleDeleteModel)

	mux.HandleFunc("GET /api/v1/baselines", h.handleListBaselines)
	mux.HandleFunc("POST /api/v1/baselines", h.handleCreateBaseline)
	mux.HandleFunc("POST /api/v1/baselines/import/vllm-recipe", h.handleImportVLLMRecipe)
	mux.HandleFunc("GET /api/v1/baselines/{id}", h.handleGetBaseline)
	mux.HandleFunc("PUT /api/v1/baselines/{id}", h.handleUpdateBaseline)
	mux.HandleFunc("DELETE /api/v1/baselines/{id}", h.handleDeleteBaseline)
	mux.HandleFunc("POST /api/v1/baselines/{id}/fork", h.handleForkBaseline)
	mux.HandleFunc("GET /api/v1/baselines/{id}/bundle", h.handleDownloadBaselineBundle)

	mux.HandleFunc("GET /api/v1/baselines/{id}/deliverables", h.handleListDeliverables)
	mux.HandleFunc("POST /api/v1/baselines/{id}/deliverables", h.handleCreateDeliverable)
	mux.HandleFunc("PUT /api/v1/deliverables/{id}", h.handleUpdateDeliverable)
	mux.HandleFunc("DELETE /api/v1/deliverables/{id}", h.handleDeleteDeliverable)

	mux.HandleFunc("POST /api/v1/recommend", h.handleRecommend)
	mux.HandleFunc("POST /api/v1/recommend/simulate", h.handleSimulateBaseline)
	mux.HandleFunc("POST /api/v1/recommend/simulate/jobs", h.handleCreateSimJob)
	mux.HandleFunc("GET /api/v1/recommend/simulate/jobs/{id}", h.handleGetSimJob)
	mux.HandleFunc("POST /api/v1/recommend/simulate/jobs/{id}/cancel", h.handleCancelSimJob)
	mux.HandleFunc("POST /api/v1/recommend/recipe", h.handleGenerateCustomRecipe)
	mux.HandleFunc("POST /api/v1/recommend/bundle", h.handleDownloadRecipeBundle)

	mux.HandleFunc("POST /api/v1/sizing/jobs", h.handleCreateSizingJob)
	mux.HandleFunc("GET /api/v1/sizing/jobs/{id}", h.handleGetSizingJob)
	mux.HandleFunc("POST /api/v1/sizing/jobs/{id}/cancel", h.handleCancelSizingJob)

	mux.HandleFunc("GET /api/v1/validations", h.handleListValidations)
	mux.HandleFunc("POST /api/v1/validations", h.handleCreateValidation)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetDashboardStats()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	msStatus := engine.CheckMSModelingStatus(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"status":               "ok",
		"stats":                stats,
		"msmodeling_available": msStatus.Available,
		"msmodeling_mode":      msStatus.Mode,
		"msmodeling_url":       msStatus.Endpoint,
		"msmodeling_bin":       msStatus.BinPath,
		"msmodeling_error":     msStatus.Error,
		"throughput_optimizer": "msmodeling inference throughput-optimizer",
	})
}

func (h *Handler) handleDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetDashboardStats()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) handleListHardware(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListHardwareProfiles()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) handleGetHardware(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hardware id")
		return
	}
	hw, err := h.repo.GetHardwareProfile(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "hardware profile not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hw)
}

func (h *Handler) handleCreateHardware(w http.ResponseWriter, r *http.Request) {
	var card model.AICardProfile
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	card.CardName = strings.TrimSpace(card.CardName)
	card.ChipModel = strings.TrimSpace(card.ChipModel)
	if card.CardName == "" || card.ChipModel == "" {
		writeErr(w, http.StatusBadRequest, "card_name and chip_model are required")
		return
	}
	if card.HBMCapacityGB <= 0 {
		writeErr(w, http.StatusBadRequest, "hbm_capacity_gb must be positive")
		return
	}
	id, err := h.repo.CreateHardwareProfile(&card)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeErr(w, http.StatusConflict, fmt.Sprintf("card_name '%s' already exists", card.CardName))
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	created, _ := h.repo.GetHardwareProfile(id)
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) handleUpdateHardware(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hardware id")
		return
	}
	var card model.AICardProfile
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	card.ID = id
	card.CardName = strings.TrimSpace(card.CardName)
	card.ChipModel = strings.TrimSpace(card.ChipModel)
	if card.CardName == "" || card.ChipModel == "" {
		writeErr(w, http.StatusBadRequest, "card_name and chip_model are required")
		return
	}
	if card.HBMCapacityGB <= 0 {
		writeErr(w, http.StatusBadRequest, "hbm_capacity_gb must be positive")
		return
	}
	if err := h.repo.UpdateHardwareProfile(&card); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "ai card profile not found")
			return
		}
		if strings.Contains(err.Error(), "UNIQUE") {
			writeErr(w, http.StatusConflict, fmt.Sprintf("card_name '%s' already exists", card.CardName))
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, _ := h.repo.GetHardwareProfile(id)
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleDeleteHardware(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid hardware id")
		return
	}
	card, err := h.repo.GetHardwareProfile(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "ai card profile not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	refs, err := h.repo.ListBaselineRefsByCard(card.ID, card.ChipModel)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	sameChipCount, _ := h.repo.CountHardwareByChip(card.ChipModel)
	if len(refs) > 0 && sameChipCount <= 1 {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":          fmt.Sprintf("AI card '%s' (%s) is referenced by %d scenario baseline(s) and cannot be deleted", card.CardName, card.ChipModel, len(refs)),
			"baseline_refs":  refs,
			"baseline_count": len(refs),
		})
		return
	}
	if err := h.repo.DeleteHardwareProfile(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func (h *Handler) handleListModels(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListModels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) handleGetModel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid model id")
		return
	}
	m, err := h.repo.GetModel(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "model not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func validateArchiveURI(field, raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" || strings.Contains(s, "{{") {
		return nil
	}
	isWinDrive := len(s) >= 2 && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) && s[1] == ':'
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") || strings.HasPrefix(s, "~") || isWinDrive {
		return fmt.Errorf("%s 不能填写本地路径 (%s)，请填写公网或制品库可访问的归档 URI（如 https://www.modelscope.cn/models/...）", field, s)
	}
	ls := strings.ToLower(s)
	if strings.HasPrefix(ls, "https://") || strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "obs://") || strings.HasPrefix(ls, "s3://") || strings.HasPrefix(ls, "hf://") || strings.HasPrefix(ls, "ms://") {
		return nil
	}
	return fmt.Errorf("%s 必须使用公网或制品库可访问的归档协议（https://、http://、obs://、s3://、hf://、ms://），当前值为 %s", field, s)
}

func validateModelArchiveURIs(m *model.ModelSpec) error {
	for i, v := range m.Variants {
		if err := validateArchiveURI(fmt.Sprintf("variants[%d].archive_url", i), v.ArchiveURL); err != nil {
			return err
		}
		cp := strings.TrimSpace(v.Checkpoint)
		if strings.HasPrefix(cp, "/") || strings.HasPrefix(cp, "./") || strings.HasPrefix(cp, "../") || strings.HasPrefix(cp, "~") {
			return fmt.Errorf("variants[%d].checkpoint 不能填写本地路径 (%s)，请填写权重标识名称", i, cp)
		}
	}
	return nil
}

func validateBaselineArchiveURIs(b *model.ScenarioBaseline) error {
	if err := validateArchiveURI("weight_uri", b.WeightURI); err != nil {
		return err
	}
	if len(b.ProfileJSON) > 0 {
		var prof struct {
			Practice struct {
				PrefillWeight   string `json:"prefill_weight_uri"`
				DecodeWeight    string `json:"decode_weight_uri"`
				ColocatedWeight string `json:"colocated_weight_uri"`
			} `json:"practice"`
		}
		if json.Unmarshal(b.ProfileJSON, &prof) == nil {
			for k, v := range map[string]string{
				"profile_json.practice.prefill_weight_uri":   prof.Practice.PrefillWeight,
				"profile_json.practice.decode_weight_uri":    prof.Practice.DecodeWeight,
				"profile_json.practice.colocated_weight_uri": prof.Practice.ColocatedWeight,
			} {
				if err := validateArchiveURI(k, v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (h *Handler) handleCreateModel(w http.ResponseWriter, r *http.Request) {
	var m model.ModelSpec
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	if strings.TrimSpace(m.Name) == "" {
		writeErr(w, http.StatusBadRequest, "model name is required")
		return
	}
	if err := validateModelArchiveURIs(&m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := h.repo.CreateModel(&m)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	log.Printf("[INFO] Created model id=%d name=%s", id, m.Name)
	writeJSON(w, http.StatusCreated, m)
}

func (h *Handler) handleUpdateModel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid model id")
		return
	}
	var m model.ModelSpec
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	if strings.TrimSpace(m.Name) == "" {
		writeErr(w, http.StatusBadRequest, "model name is required")
		return
	}
	if err := validateModelArchiveURIs(&m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.UpdateModel(id, &m); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, _ := h.repo.GetModel(id)
	log.Printf("[INFO] Updated model id=%d name=%s (referenced_baselines=%d)", id, m.Name, updated.BaselineCount)
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleDeleteModel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid model id")
		return
	}
	refs, err := h.repo.GetModelBaselineRefs(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(refs) > 0 {
		msg := fmt.Sprintf("model is referenced by %d scenario baseline(s) (%s) and cannot be deleted", len(refs), strings.Join(refs, ", "))
		log.Printf("[WARN] Rejected model delete id=%d: %s", id, msg)
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":                msg,
			"referenced_baselines": refs,
			"referenced_count":     len(refs),
		})
		return
	}
	if err := h.repo.DeleteModel(id); errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "model not found")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	log.Printf("[INFO] Deleted model id=%d", id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) handleListBaselines(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var modelID int64
	if ms := q.Get("model_id"); ms != "" {
		modelID, _ = strconv.ParseInt(ms, 10, 64)
	}
	list, err := h.repo.ListBaselines(repository.BaselineFilter{
		ModelID:       modelID,
		BusinessType:  strings.ToLower(strings.TrimSpace(q.Get("business_type"))),
		ChipModel:     q.Get("chip_model"),
		EngineName:    q.Get("engine_name"),
		DeployMode:    q.Get("deploy_mode"),
		Maturity:      q.Get("maturity"),
		PublishStatus: q.Get("publish_status"),
		ReuseScope:    q.Get("reuse_scope"),
		CustomerName:  q.Get("customer_name"),
		Keyword:       q.Get("keyword"),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []model.ScenarioBaseline{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) handleGetBaseline(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	b, err := h.repo.GetBaseline(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "baseline not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *Handler) handleCreateBaseline(w http.ResponseWriter, r *http.Request) {
	var b model.ScenarioBaseline
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	if b.ModelID == 0 || strings.TrimSpace(b.ChipModel) == "" {
		writeErr(w, http.StatusBadRequest, "model_id and chip_model are required")
		return
	}
	if err := validateBaselineArchiveURIs(&b); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	bt, err := normalizeAndValidateBusinessType(b.BusinessType)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	b.BusinessType = bt
	b.Title = strings.TrimSpace(b.Title)
	id, err := h.repo.CreateBaseline(&b)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Also save any inline deliverables if supplied
	for i := range b.Deliverables {
		b.Deliverables[i].BaselineID = id
		_, _ = h.repo.CreateDeliverable(&b.Deliverables[i])
	}
	created, _ := h.repo.GetBaseline(id)
	log.Printf("[INFO] Created baseline id=%d code=%s", id, b.Code)
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) handleImportVLLMRecipe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		YAMLContent     string   `json:"yaml_content"`
		Variant         string   `json:"variant"`
		EnabledFeatures []string `json:"enabled_features"`
		UpstreamPath    string   `json:"upstream_path"`
		CardID          int64    `json:"card_id"`
		Save            bool     `json:"save"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	cards, _ := h.repo.ListHardwareProfiles()
	var targetCard *model.AICardProfile
	if req.CardID > 0 {
		for i := range cards {
			if cards[i].ID == req.CardID {
				targetCard = &cards[i]
				break
			}
		}
	}
	if targetCard == nil && len(cards) > 0 {
		targetCard = &cards[0]
	}

	recipeV2, blPreview, err := engine.ImportVLLMRecipeYAML(req.YAMLContent, req.Variant, req.EnabledFeatures, req.UpstreamPath, targetCard)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	resp := map[string]any{
		"recipe_v2":        recipeV2,
		"recipe_yaml":      engine.MarshalRecipeV2YAML(recipeV2),
		"baseline_preview": blPreview,
	}
	if req.Save {
		models, _ := h.repo.ListModels()
		for _, m := range models {
			if strings.EqualFold(m.Name, blPreview.ModelName) {
				blPreview.ModelID = m.ID
				break
			}
		}
		if blPreview.ModelID == 0 {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("模型档案库中未找到「%s」，请先创建模型档案后再入库", blPreview.ModelName))
			return
		}
		id, err := h.repo.CreateBaseline(blPreview)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		saved, _ := h.repo.GetBaseline(id)
		resp["saved_baseline"] = saved
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleUpdateBaseline(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	var b model.ScenarioBaseline
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	bt, err := normalizeAndValidateBusinessType(b.BusinessType)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	b.BusinessType = bt
	if err := validateBaselineArchiveURIs(&b); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.UpdateBaseline(id, &b); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, _ := h.repo.GetBaseline(id)
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleDeleteBaseline(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	if err := h.repo.DeleteBaseline(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	log.Printf("[INFO] Deleted baseline id=%d", id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) handleForkBaseline(w http.ResponseWriter, r *http.Request) {
	parentID, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid parent baseline id")
		return
	}
	var req model.ForkBaselineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	child, err := h.repo.ForkBaseline(parentID, req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	log.Printf("[INFO] Forked baseline parent=%d -> child=%d (%s)", parentID, child.ID, child.Code)
	writeJSON(w, http.StatusCreated, child)
}

func (h *Handler) handleListDeliverables(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	list, err := h.repo.ListDeliverables(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) handleCreateDeliverable(w http.ResponseWriter, r *http.Request) {
	baselineID, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	var d model.Deliverable
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	d.BaselineID = baselineID
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Filename) == "" {
		writeErr(w, http.StatusBadRequest, "title and filename are required")
		return
	}
	if _, err := h.repo.CreateDeliverable(&d); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *Handler) handleUpdateDeliverable(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid deliverable id")
		return
	}
	var d model.Deliverable
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	if err := h.repo.UpdateDeliverable(id, &d); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	d.ID = id
	writeJSON(w, http.StatusOK, d)
}

func (h *Handler) handleDeleteDeliverable(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid deliverable id")
		return
	}
	if err := h.repo.DeleteDeliverable(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func normalizeAndValidateBusinessType(raw string) (string, error) {
	bt := strings.ToLower(strings.TrimSpace(raw))
	if bt == "" {
		return "text_gen", nil
	}
	switch bt {
	case "text_gen", "image_gen", "audio_interactive", "video_gen":
		return bt, nil
	default:
		return "", fmt.Errorf("无效的业务类型: %s", raw)
	}
}

func (h *Handler) handleRecommend(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid recommend request")
		return
	}
	bt, err := normalizeAndValidateBusinessType(req.BusinessType)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	req.BusinessType = bt
	models, err := h.repo.ListModels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cards, err := h.repo.ListHardwareProfiles()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	blFilter := repository.BaselineFilter{}
	if !req.IncludeUnpublished {
		blFilter.PublishStatus = "published"
	}
	if req.GeneralOnly {
		blFilter.ReuseScope = "general"
	}
	baselines, err := h.repo.ListBaselines(blFilter)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	candidates, targetModel, matchNote, fallbackUsed := engine.MatchBaselines(req, models, baselines, cards)
	targetCard := engine.ResolveTargetCard(req, cards)
	var topBaseline *model.ScenarioBaseline
	if len(candidates) > 0 {
		topBaseline = &candidates[0].Baseline
	}
	l1 := engine.EvaluateL1Precheck(req, targetModel, targetCard, topBaseline)

	resp := model.RecommendResponse{
		ModelMatchNote: matchNote,
		FallbackUsed:   fallbackUsed,
		TotalEvaluated: len(baselines),
		L1Precheck:     l1,
		Candidates:     candidates,
	}
	if targetModel != nil {
		resp.NormalizedModel = targetModel.Name
	} else {
		resp.NormalizedModel = req.ModelQuery
	}

	if len(candidates) > 0 {
		top := candidates[0]
		dels, _ := h.repo.ListDeliverables(top.Baseline.ID)
		resp.TopRecipe = engine.GenerateRecipe(req, top, dels, cards)
	}
	log.Printf("[INFO] Recommend query model=%q chip=%q nodes=%d npus=%d -> matched=%d fallback=%v l1=%s",
		req.ModelQuery, req.ChipModel, req.NodeCount, req.TotalNPUs, len(candidates), fallbackUsed, l1.OverallStatus)
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleSimulateBaseline(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.BaselineID <= 0 {
		writeErr(w, http.StatusBadRequest, "baseline_id is required")
		return
	}
	sim, err := h.runBaselineSimulation(r, req)
	if err != nil {
		status := recipeErrorStatus(err)
		if sim != nil && sim.Status == "NO_FEASIBLE" {
			status = http.StatusUnprocessableEntity
		}
		writeJSON(w, status, map[string]any{"error": err.Error(), "simulation": sim})
		return
	}
	writeJSON(w, http.StatusOK, sim)
}

func (h *Handler) handleGenerateCustomRecipe(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.BaselineID <= 0 {
		writeErr(w, http.StatusBadRequest, "baseline_id is required")
		return
	}
	recipe, err := h.buildRecipeFromRequest(r, req)
	if err != nil {
		writeErr(w, recipeErrorStatus(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, recipe)
}

func (h *Handler) handleDownloadRecipeBundle(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.BaselineID <= 0 {
		writeErr(w, http.StatusBadRequest, "baseline_id is required")
		return
	}
	recipe, err := h.buildRecipeFromRequest(r, req)
	if err != nil {
		writeErr(w, recipeErrorStatus(err), err.Error())
		return
	}
	archive, err := engine.BuildBundleTarGz(recipe)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	filename := fmt.Sprintf("%s-bundle.tar.gz", recipe.RecipeID)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(archive)
}

func (h *Handler) handleDownloadBaselineBundle(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid baseline id")
		return
	}
	b, err := h.repo.GetBaseline(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "baseline not found")
		return
	}
	req := model.RecommendRequest{
		ChipModel:       b.ChipModel,
		NodeCount:       b.NodeCount,
		TotalNPUs:       b.TotalNPUs,
		BusinessType:    b.BusinessType,
		WorkloadProfile: b.WorkloadProfile,
		SLATargets:      b.SLATargets,
		InputLen:        b.InputLenAvg,
		OutputLen:       b.OutputLenAvg,
		Concurrency:     b.Concurrency,
		TargetTTFTMS:    b.TTFTP90MS,
		TargetTPOTMS:    b.TPOTP90MS,
	}
	cards, _ := h.repo.ListHardwareProfiles()
	cand := model.MatchCandidate{Baseline: *b, TotalScore: 100, MatchGrade: "Exact", SLAFeasibility: "LIKELY_PASS"}
	recipe := engine.GenerateRecipe(req, cand, b.Deliverables, cards)
	archive, err := engine.BuildBundleTarGz(recipe)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	filename := fmt.Sprintf("%s-deliverables.tar.gz", b.Code)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(archive)
}

func (h *Handler) handleListValidations(w http.ResponseWriter, r *http.Request) {
	var bid int64
	if s := r.URL.Query().Get("baseline_id"); s != "" {
		bid, _ = strconv.ParseInt(s, 10, 64)
	}
	list, err := h.repo.ListValidationRuns(bid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) handleCreateValidation(w http.ResponseWriter, r *http.Request) {
	var v model.ValidationRun
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid validation payload")
		return
	}
	if v.BaselineID <= 0 || strings.TrimSpace(v.ProjectName) == "" {
		writeErr(w, http.StatusBadRequest, "baseline_id and project_name are required")
		return
	}
	if _, err := h.repo.CreateValidationRun(&v); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	log.Printf("[INFO] Recorded validation run id=%d baseline=%d verdict=%s", v.ID, v.BaselineID, v.SLAVerdict)
	writeJSON(w, http.StatusCreated, v)
}

func recipeErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	msg := err.Error()
	if strings.Contains(msg, "baseline not found") {
		return http.StatusNotFound
	}
	if strings.Contains(msg, "required") || strings.Contains(msg, "not marked simulation_supported") || strings.Contains(msg, "not supported") || strings.Contains(msg, "PD baseline needs") {
		return http.StatusBadRequest
	}
	return http.StatusBadGateway
}

func (h *Handler) buildRecipeFromRequest(r *http.Request, req model.RecommendRequest) (*model.DeploymentRecipe, error) {
	b, err := h.repo.GetBaseline(req.BaselineID)
	if err != nil {
		return nil, fmt.Errorf("baseline not found")
	}
	models, _ := h.repo.ListModels()
	cards, _ := h.repo.ListHardwareProfiles()
	cands, _, _, _ := engine.MatchBaselines(req, models, []model.ScenarioBaseline{*b}, cards)
	cand := model.MatchCandidate{Baseline: *b, TotalScore: 80, MatchGrade: "High", SLAFeasibility: "LIKELY_PASS"}
	if len(cands) > 0 {
		cand = cands[0]
	}
	recipe := engine.GenerateRecipe(req, cand, b.Deliverables, cards)
	if !req.UseSimulation {
		return recipe, nil
	}
	sim, err := h.runBaselineSimulation(r, req)
	if err != nil {
		return nil, err
	}
	engine.ApplySimulationToRecipe(recipe, req, *b, sim)
	return recipe, nil
}

func (h *Handler) runBaselineSimulation(r *http.Request, req model.RecommendRequest) (*model.SimulationOptimizeResult, error) {
	b, err := h.repo.GetBaseline(req.BaselineID)
	if err != nil {
		return nil, fmt.Errorf("baseline not found")
	}
	cacheKey := simulationCacheKey(req, *b)
	if cached := h.lookupSimCache(cacheKey); cached != nil {
		return cached, nil
	}
	models, _ := h.repo.ListModels()
	cards, _ := h.repo.ListHardwareProfiles()
	var spec *model.ModelSpec
	for i := range models {
		if models[i].ID == b.ModelID {
			spec = &models[i]
			break
		}
	}
	card := engine.ResolveTargetCard(req, cards)
	if card == nil && b.CardID != nil {
		card = engine.ResolveTargetCard(model.RecommendRequest{CardID: *b.CardID, ChipModel: b.ChipModel}, cards)
	}
	sim, err := engine.RunThroughputOptimizer(r.Context(), req, *b, spec, card)
	if err != nil {
		return sim, err
	}
	h.storeSimCache(cacheKey, sim)
	log.Printf("[INFO] msModeling optimize baseline=%s mode=%s ttft=%.2f tpot=%.2f tps=%.2f elapsed=%.1fs",
		b.Code, sim.Mode, sim.TTFTMS, sim.TPOTMS, sim.ThroughputTPS, sim.ElapsedSec)
	return sim, nil
}

func simulationCacheKey(req model.RecommendRequest, b model.ScenarioBaseline) string {
	total := req.TotalNPUs
	if req.DeployHardwareConfig != nil && req.DeployHardwareConfig.TotalCards > 0 {
		total = req.DeployHardwareConfig.TotalCards
	}
	isMock := req.FastSimMode || engine.MSModelingMockMode()
	return fmt.Sprintf("%d|%d|%s|%d|%d|%d|%d|%.3f:%v|%.3f|%.3f|%.3f|%d|%v|%v|%s|%s|%d|%v|%s|%s|%v",
		b.ID, req.CardID, req.ChipModel, total, req.InputLen, req.OutputLen, req.Concurrency,
		req.PrefixCacheHitRatio, req.PrefixCacheHitRatioSet, req.TargetQPS, req.TargetTTFTMS, req.TargetTPOTMS,
		req.MaxBatchedTokens, req.EnableDecodeKVOffload, req.EnablePrefillKVOffload,
		req.SimMode, req.SpeculativeMethod, req.NumSpeculativeTokens, req.CompileEnabled,
		req.Quantization, b.DeployMode, isMock)
}

func (h *Handler) lookupSimCache(key string) *model.SimulationOptimizeResult {
	h.simMu.Lock()
	defer h.simMu.Unlock()
	ent, ok := h.simCache[key]
	if !ok || time.Now().After(ent.expiresAt) {
		return nil
	}
	return ent.result
}

func (h *Handler) storeSimCache(key string, sim *model.SimulationOptimizeResult) {
	h.simMu.Lock()
	defer h.simMu.Unlock()
	h.simCache[key] = simCacheEntry{result: sim, expiresAt: time.Now().Add(15 * time.Minute)}
}
