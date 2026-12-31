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

type sizingJobRecord struct {
	mu        sync.Mutex
	status    model.HardwareSizingJobStatus
	startedAt time.Time
	cancel    context.CancelFunc
}

type sizingJobStore struct {
	mu   sync.RWMutex
	seq  atomic.Int64
	jobs map[string]*sizingJobRecord
}

func newSizingJobStore() *sizingJobStore {
	return &sizingJobStore{jobs: make(map[string]*sizingJobRecord)}
}

func (s *sizingJobStore) create(modelName string, tasks []model.SizingTaskItem, cancel context.CancelFunc) *sizingJobRecord {
	id := fmt.Sprintf("sizing-%d-%d", time.Now().Unix(), s.seq.Add(1))
	pruned := 0
	for _, t := range tasks {
		if t.Status == "pruned" {
			pruned++
		}
	}
	cpTasks := make([]model.SizingTaskItem, len(tasks))
	copy(cpTasks, tasks)
	rec := &sizingJobRecord{
		startedAt: time.Now(),
		cancel:    cancel,
		status: model.HardwareSizingJobStatus{
			JobID:          id,
			Status:         "pending",
			ModelName:      modelName,
			Progress:       0.04,
			ProgressText:   fmt.Sprintf("已规划 %d 个任务（L1 剪枝 %d 个），正在启动并发选型...", len(tasks), pruned),
			TotalTasks:     len(tasks),
			CompletedTasks: pruned,
			PrunedTasks:    pruned,
			Tasks:          cpTasks,
		},
	}
	s.mu.Lock()
	s.jobs[id] = rec
	s.mu.Unlock()
	return rec
}

func (s *sizingJobStore) get(id string) (*sizingJobRecord, bool) {
	s.mu.RLock()
	rec, ok := s.jobs[id]
	s.mu.RUnlock()
	return rec, ok
}

func (r *sizingJobRecord) snapshot() model.HardwareSizingJobStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := r.status
	if r.status.Tasks != nil {
		cp.Tasks = make([]model.SizingTaskItem, len(r.status.Tasks))
		copy(cp.Tasks, r.status.Tasks)
	}
	if cp.Status == "pending" || cp.Status == "running" {
		cp.ElapsedSec = time.Since(r.startedAt).Seconds()
	}
	return cp
}

func (r *sizingJobRecord) update(fn func(st *model.HardwareSizingJobStatus)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fn(&r.status)
}

func (h *Handler) handleCreateSizingJob(w http.ResponseWriter, r *http.Request) {
	var req model.HardwareSizingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid sizing request payload")
		return
	}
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
	baselines, _ := h.repo.ListBaselines(struct {
		ModelID       int64
		BusinessType  string
		ChipModel     string
		EngineName    string
		DeployMode    string
		Maturity      string
		PublishStatus string
		ReuseScope    string
		CustomerName  string
		Keyword       string
	}{})

	targetModel, _ := engine.ResolveTargetModel(model.RecommendRequest{
		ModelQuery: req.ModelQuery,
		ModelID:    req.ModelID,
	}, models)
	if targetModel == nil {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("未在模型档案库找到模型「%s」", req.ModelQuery))
		return
	}
	candidateCards := engine.ResolveSizingCards(req, cards)
	tasks, err := engine.PlanSizingTasks(req, targetModel, candidateCards)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	rec := h.sizingJobs.create(targetModel.Name, tasks, cancel)

	go func() {
		defer cancel()
		isMock := req.FastSimMode || engine.MSModelingMockMode()
		backendMode := ""
		if isMock {
			backendMode = "mock"
		} else {
			stInfo := engine.CheckMSModelingStatus(ctx)
			backendMode = stInfo.Mode
		}
		rec.update(func(st *model.HardwareSizingJobStatus) {
			st.Status = "running"
			st.BackendMode = backendMode
			if backendMode == "mock" {
				st.ProgressText = fmt.Sprintf("正在使用快速模拟模式并行评估 %d 款硬件...", len(candidateCards))
			} else if backendMode == "http" {
				st.ProgressText = fmt.Sprintf("已连接 msModeling HTTP，正在并行评估 %d 款硬件...", len(candidateCards))
			} else if backendMode == "cli" {
				st.ProgressText = fmt.Sprintf("正在通过 msModeling CLI 并行评估 %d 款硬件...", len(candidateCards))
			} else {
				st.ProgressText = "未检测到可用的 msModeling 服务"
			}
		})

		engine.RunHardwareSizingParallel(ctx, req, targetModel, candidateCards, tasks, func(idx int, item model.SizingTaskItem) {
			rec.update(func(st *model.HardwareSizingJobStatus) {
				if idx >= 0 && idx < len(st.Tasks) {
					st.Tasks[idx] = item
				}
				done, running, succ, fail, pruned := 0, 0, 0, 0, 0
				progSum := 0.0
				for _, tk := range st.Tasks {
					progSum += tk.Progress
					switch tk.Status {
					case "running":
						running++
					case "pruned":
						pruned++
						done++
					case "succeeded":
						succ++
						done++
					case "no_feasible", "failed", "cancelled":
						fail++
						done++
					}
				}
				st.PrunedTasks = pruned
				st.CompletedTasks = done
				st.SucceededTasks = succ
				st.FailedTasks = fail
				st.ElapsedSec = time.Since(rec.startedAt).Seconds()
				if st.TotalTasks > 0 {
					p := progSum / float64(st.TotalTasks)
					if p > st.Progress {
						st.Progress = p
					}
					if st.Progress >= 0.96 {
						st.Progress = 0.96
					}
				}
				if st.Status != "cancelled" {
					st.ProgressText = fmt.Sprintf("并发寻优进度：%d / %d 已完成（运行中 %d，成功 %d，剪枝 %d）", done, st.TotalTasks, running, succ, pruned)
				}
			})
		})

		if ctx.Err() != nil {
			rec.update(func(st *model.HardwareSizingJobStatus) {
				st.Status = "cancelled"
				st.ProgressText = "硬件选型任务已取消"
				st.ElapsedSec = time.Since(rec.startedAt).Seconds()
				st.Error = "cancelled"
			})
			return
		}

		recs, rejected := engine.EvaluateSizingRecommendations(req, targetModel, candidateCards, baselines, tasks)
		rec.update(func(st *model.HardwareSizingJobStatus) {
			st.Status = "succeeded"
			st.Progress = 1.0
			st.ElapsedSec = time.Since(rec.startedAt).Seconds()
			st.Recommendations = recs
			st.Rejected = rejected
			if len(recs) > 0 {
				st.ProgressText = fmt.Sprintf("已完成选型评估，产出 %d 套推荐方案（最高分 %.1f）", len(recs), recs[0].Score)
			} else {
				st.ProgressText = "已完成评估，但未找到满足全部 SLA 约束的可行方案"
			}
		})
		log.Printf("[INFO] Sizing job=%s model=%s cards=%d tasks=%d recs=%d elapsed=%.1fs",
			rec.status.JobID, targetModel.Name, len(candidateCards), len(tasks), len(recs), time.Since(rec.startedAt).Seconds())
	}()

	writeJSON(w, http.StatusAccepted, rec.snapshot())
}

func (h *Handler) handleGetSizingJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := h.sizingJobs.get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "sizing job not found")
		return
	}
	writeJSON(w, http.StatusOK, rec.snapshot())
}

func (h *Handler) handleCancelSizingJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, ok := h.sizingJobs.get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "sizing job not found")
		return
	}
	rec.mu.Lock()
	cancel := rec.cancel
	if rec.status.Status == "pending" || rec.status.Status == "running" {
		rec.status.Status = "cancelled"
		rec.status.ProgressText = "正在取消硬件选型任务..."
		rec.status.ElapsedSec = time.Since(rec.startedAt).Seconds()
	}
	rec.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeJSON(w, http.StatusOK, rec.snapshot())
}
