package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"modbaselib/internal/engine"
	"modbaselib/internal/model"
)

type simJobRecord struct {
	mu        sync.Mutex
	status    model.SimulationJobStatus
	startedAt time.Time
	cancel    context.CancelFunc
}

type simJobStore struct {
	mu   sync.RWMutex
	seq  atomic.Int64
	jobs map[string]*simJobRecord
}

func newSimJobStore() *simJobStore {
	return &simJobStore{jobs: make(map[string]*simJobRecord)}
}

func (s *simJobStore) create(baselineID int64, cancel context.CancelFunc) *simJobRecord {
	id := fmt.Sprintf("sim-%d-%d", time.Now().Unix(), s.seq.Add(1))
	rec := &simJobRecord{
		startedAt: time.Now(),
		cancel:    cancel,
		status: model.SimulationJobStatus{
			JobID:        id,
			BaselineID:   baselineID,
			Status:       "pending",
			Progress:     0.02,
			ProgressText: "仿真任务已创建，正在准备参数...",
		},
	}
	s.mu.Lock()
	s.jobs[id] = rec
	s.mu.Unlock()
	return rec
}

func (s *simJobStore) get(id string) (*simJobRecord, bool) {
	s.mu.RLock()
	rec, ok := s.jobs[id]
	s.mu.RUnlock()
	return rec, ok
}

func (r *simJobRecord) snapshot() model.SimulationJobStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := r.status
	if cp.Status == "pending" || cp.Status == "running" {
		cp.ElapsedSec = time.Since(r.startedAt).Seconds()
	}
	return cp
}

func (r *simJobRecord) update(fn func(st *model.SimulationJobStatus)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fn(&r.status)
}

func (h *Handler) handleCreateSimJob(w http.ResponseWriter, r *http.Request) {
	var req model.RecommendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.BaselineID <= 0 {
		writeErr(w, http.StatusBadRequest, "baseline_id is required")
		return
	}
	bt, err := normalizeAndValidateBusinessType(req.BusinessType)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	req.BusinessType = bt
	if req.BusinessType != "text_gen" {
		writeErr(w, http.StatusBadRequest, "当前业务类型暂未接入 msModeling 仿真建模，请使用「直接生成配方」基于实测基线生成部署方案")
		return
	}
	b, err := h.repo.GetBaseline(req.BaselineID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "baseline not found")
		return
	}
	if b.BusinessType != "" && b.BusinessType != "text_gen" {
		writeErr(w, http.StatusBadRequest, "当前业务类型暂未接入 msModeling 仿真建模，请使用「直接生成配方」基于实测基线生成部署方案")
		return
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

	// Fast path: reuse cached simulation result immediately.
	cacheKey := simulationCacheKey(req, *b)
	if cached := h.lookupSimCache(cacheKey); cached != nil {
		inputParams := cached.InputParams
		if inputParams == nil {
			if optSpec, specErr := engine.BuildThroughputOptimizerSpec(req, *b, spec, card); specErr == nil {
				inputParams = engine.BuildThroughputOptimizerWebParams(optSpec)
				cached.InputParams = inputParams
			}
		}
		recipe := h.buildRecipeWithSim(req, *b, models, cards, cached)
		rec := h.simJobs.create(b.ID, nil)
		rec.update(func(st *model.SimulationJobStatus) {
			st.Status = "succeeded"
			st.BackendMode = cached.BackendMode
			st.RemoteJobID = cached.RemoteJobID
			st.Progress = 1.0
			st.ProgressText = "命中仿真缓存，已即时生成优化配方"
			st.ElapsedSec = 0
			st.InputParams = inputParams
			st.Simulation = cached
			st.Recipe = recipe
		})
		writeJSON(w, http.StatusOK, rec.snapshot())
		return
	}

	// Validate model/scenario spec eagerly so bad requests return 400 right away.
	optSpec, err := engine.BuildThroughputOptimizerSpec(req, *b, spec, card)
	if err != nil {
		writeErr(w, recipeErrorStatus(err), err.Error())
		return
	}
	inputParams := engine.BuildThroughputOptimizerWebParams(optSpec)

	ctx, cancel := context.WithCancel(context.Background())
	rec := h.simJobs.create(b.ID, cancel)
	rec.update(func(st *model.SimulationJobStatus) {
		st.InputParams = inputParams
	})

	go func() {
		defer cancel()
		isMock := req.FastSimMode || engine.MSModelingMockMode()
		if isMock {
			rec.update(func(st *model.SimulationJobStatus) {
				st.Status = "running"
				st.BackendMode = "mock"
				st.Progress = 0.05
				st.ProgressText = "已启用快速仿真模式（Mock），正在准备标准输入参数..."
			})
		} else {
			statusInfo := engine.CheckMSModelingStatus(ctx)
			rec.update(func(st *model.SimulationJobStatus) {
				st.Status = "running"
				st.BackendMode = statusInfo.Mode
				st.Progress = 0.05
				if statusInfo.Mode == "http" {
					st.ProgressText = fmt.Sprintf("已连接 msModeling HTTP (%s)，正在提交任务...", statusInfo.Endpoint)
				} else if statusInfo.Mode == "cli" {
					st.ProgressText = "正在通过本地 msmodeling CLI 执行寻优..."
				}
			})
		}

		sim, runErr := engine.RunThroughputOptimizerWithProgress(ctx, req, *b, spec, card, func(progress float64, text string, remoteJobID string) {
			rec.update(func(st *model.SimulationJobStatus) {
				if st.Status == "cancelled" {
					return
				}
				st.Status = "running"
				if progress > st.Progress {
					st.Progress = progress
				}
				if text != "" {
					st.ProgressText = text
				}
				if remoteJobID != "" {
					st.RemoteJobID = remoteJobID
				}
			})
		})

		if ctx.Err() != nil {
			rec.update(func(st *model.SimulationJobStatus) {
				st.Status = "cancelled"
				st.ProgressText = "仿真任务已取消"
				st.ElapsedSec = time.Since(rec.startedAt).Seconds()
				st.Error = "cancelled"
			})
			return
		}
		if runErr != nil {
			if sim != nil && sim.InputParams == nil {
				sim.InputParams = inputParams
			}
			rec.update(func(st *model.SimulationJobStatus) {
				st.Status = "failed"
				st.ProgressText = "仿真寻优失败"
				st.ElapsedSec = time.Since(rec.startedAt).Seconds()
				if sim != nil && sim.InputParams != nil {
					st.InputParams = sim.InputParams
				}
				st.Simulation = sim
				st.Error = runErr.Error()
			})
			log.Printf("[WARN] Async msModeling job=%s baseline=%s failed: %v", rec.status.JobID, b.Code, runErr)
			return
		}

		if sim.InputParams == nil {
			sim.InputParams = inputParams
		}
		h.storeSimCache(cacheKey, sim)
		recipe := h.buildRecipeWithSim(req, *b, models, cards, sim)
		rec.update(func(st *model.SimulationJobStatus) {
			st.Status = "succeeded"
			st.BackendMode = sim.BackendMode
			st.RemoteJobID = sim.RemoteJobID
			st.Progress = 1.0
			st.ProgressText = "仿真寻优已完成并生成推荐配方"
			st.ElapsedSec = time.Since(rec.startedAt).Seconds()
			st.InputParams = sim.InputParams
			st.Simulation = sim
			st.Recipe = recipe
		})
		log.Printf("[INFO] Async msModeling job=%s baseline=%s mode=%s backend=%s ttft=%.2f tpot=%.2f tps=%.2f elapsed=%.1fs",
			rec.status.JobID, b.Code, sim.Mode, sim.BackendMode, sim.TTFTMS, sim.TPOTMS, sim.ThroughputTPS, sim.ElapsedSec)
	}()

	writeJSON(w, http.StatusAccepted, rec.snapshot())
}

func (h *Handler) handleGetSimJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := h.simJobs.get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation job not found")
		return
	}
	writeJSON(w, http.StatusOK, rec.snapshot())
}

func (h *Handler) handleCancelSimJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := h.simJobs.get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation job not found")
		return
	}
	rec.mu.Lock()
	cancel := rec.cancel
	if rec.status.Status == "pending" || rec.status.Status == "running" {
		rec.status.Status = "cancelled"
		rec.status.ProgressText = "正在取消仿真任务..."
		rec.status.ElapsedSec = time.Since(rec.startedAt).Seconds()
	}
	rec.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeJSON(w, http.StatusOK, rec.snapshot())
}

func (h *Handler) buildRecipeWithSim(req model.RecommendRequest, b model.ScenarioBaseline, models []model.ModelSpec, cards []model.AICardProfile, sim *model.SimulationOptimizeResult) *model.DeploymentRecipe {
	cands, _, _, _ := engine.MatchBaselines(req, models, []model.ScenarioBaseline{b}, cards)
	cand := model.MatchCandidate{Baseline: b, TotalScore: 80, MatchGrade: "High", SLAFeasibility: "LIKELY_PASS"}
	if len(cands) > 0 {
		cand = cands[0]
	}
	recipe := engine.GenerateRecipe(req, cand, b.Deliverables, cards)
	engine.ApplySimulationToRecipe(recipe, req, b, sim)
	return recipe
}
