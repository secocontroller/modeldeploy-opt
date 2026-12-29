package api

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"modbaselib/internal/db"
	"modbaselib/internal/model"
	"modbaselib/internal/repository"
	"modbaselib/internal/seed"
)

func TestAsyncSimJobsAndBundleIntegration(t *testing.T) {
	var cancelCount atomic.Int32
	var slowMode atomic.Bool

	mockMS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/modules":
			_ = json.NewEncoder(w).Encode(map[string]any{"modules": []map[string]any{{"id": "throughput_optimizer"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/modules/throughput_optimizer/form-schema":
			_ = json.NewEncoder(w).Encode(map[string]any{"moduleId": "throughput_optimizer", "version": "2.1.0", "fields": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/jobs":
			var body struct {
				ModuleID          string   `json:"module_id"`
				FormSchemaVersion string   `json:"form_schema_version"`
				ExplicitlyTouched []string `json:"explicitly_touched"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.FormSchemaVersion != "2.1.0" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Validation failed", "fieldErrors": map[string]string{"form_schema_version": "Field required"}})
				return
			}
			if len(body.ExplicitlyTouched) == 0 {
				t.Errorf("expected explicitly_touched to be populated")
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "remote-1", "status": "running"})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/cancel"):
			cancelCount.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "cancelled"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/result"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"job_id": "remote-1",
				"records": []map[string]any{{
					"config": map[string]any{
						"parallel_p":             "TP=4 | PP=1 | DP=2",
						"parallel_d":             "TP=2 | PP=1 | DP=4",
						"p_devices_per_instance": 8,
						"d_devices_per_instance": 8,
						"p_batch_size":           64,
						"d_batch_size":           128,
						"p_concurrency":          42,
						"d_concurrency":          84,
					},
					"summary": map[string]any{
						"mode":         "pd_ratio",
						"balanced_qps": 4.5,
						"pd_ratio":     1.0,
						"p_qps":        4.5,
						"d_qps":        7.2,
						"ttft_ms":      131.5,
						"tpot_ms":      8.8,
					},
				}},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/jobs/"):
			if slowMode.Load() {
				_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "remote-1", "status": "running", "progress": 0.2, "progress_text": "running slow sweep", "poll_interval_ms": 500})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "remote-1", "status": "succeeded", "progress": 1.0, "progress_text": "done", "result_ready": true})
		}
	}))
	defer mockMS.Close()
	t.Setenv("MODBASELIB_MSMODELING_URL", mockMS.URL)

	tmpDB := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(tmpDB)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	repo := repository.New(conn)
	if err := seed.EnsureSeedData(repo); err != nil {
		t.Fatal(err)
	}

	baselines, err := repo.ListBaselines(repository.BaselineFilter{})
	if err != nil || len(baselines) == 0 {
		t.Fatalf("expected seeded baselines, err=%v len=%d", err, len(baselines))
	}
	var pdBaseline model.ScenarioBaseline
	for _, b := range baselines {
		if strings.Contains(b.Code, "BL-DSV41F-950PR-2N16C-PD-001") {
			pdBaseline = b
			break
		}
	}
	if pdBaseline.ID == 0 {
		t.Fatal("missing BL-DSV41F-950PR-2N16C-PD-001 baseline")
	}

	mux := http.NewServeMux()
	NewHandler(repo).RegisterRoutes(mux)

	// 1. Verify /api/v1/health reports HTTP mode
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code=%d body=%s", rec.Code, rec.Body.String())
	}
	var health map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &health)
	if health["msmodeling_available"] != true || health["msmodeling_mode"] != "http" {
		t.Fatalf("unexpected health: %+v", health)
	}

	// 2. Submit async simulation job and poll to succeeded
	payload := model.RecommendRequest{
		BaselineID:          pdBaseline.ID,
		ChipModel:           "Ascend 950PR",
		NodeCount:           2,
		TotalNPUs:           16,
		InputLen:            16384,
		OutputLen:           1024,
		Concurrency:         64,
		TargetTTFTMS:        150,
		TargetTPOTMS:        10,
		TargetQPS:           9.0,
		PrefixCacheHitRatio: 0.25,
		UseSimulation:       true,
	}
	rawPayload, _ := json.Marshal(payload)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/simulate/jobs", bytes.NewReader(rawPayload))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("create job code=%d body=%s", rec.Code, rec.Body.String())
	}
	var job model.SimulationJobStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &job)
	if job.JobID == "" {
		t.Fatalf("missing job_id: %s", rec.Body.String())
	}
	if len(job.InputParams) == 0 {
		t.Fatalf("expected input_params immediately in 202 response, got %+v", job)
	}
	for _, k := range []string{"model-id", "device", "num-devices", "input-length", "output-length"} {
		if _, ok := job.InputParams[k]; !ok {
			t.Fatalf("missing expected input_params key %q in %+v", k, job.InputParams)
		}
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/recommend/simulate/jobs/"+job.JobID, nil)
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		_ = json.Unmarshal(rec.Body.Bytes(), &job)
		if job.Status == "succeeded" || job.Status == "failed" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if job.Status != "succeeded" || job.Recipe == nil || !job.Recipe.FromSimulation {
		t.Fatalf("job did not succeed cleanly: %+v", job)
	}
	if len(job.Simulation.InputParams) == 0 {
		t.Fatalf("expected simulation.input_params to be populated on completion, got %+v", job.Simulation)
	}
	if len(job.Simulation.ConfigDiffs) == 0 {
		t.Fatalf("expected simulation.config_diffs to be populated on completion, got %+v", job.Simulation)
	}
	if job.Simulation.RecommendedTotalDevices != 32 {
		t.Fatalf("expected 32 recommended devices for 9 QPS @ 4.5 QPS/16cards, got %+v", job.Simulation)
	}

	// 3. Second identical submit should hit cache immediately (HTTP 200)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/simulate/jobs", bytes.NewReader(rawPayload))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected cache hit HTTP 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var cachedJob model.SimulationJobStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &cachedJob)
	if len(cachedJob.InputParams) == 0 {
		t.Fatalf("expected cache hit response to include input_params, got %+v", cachedJob)
	}

	// 3b. Verify fast/mock simulation job returns input_params immediately and populates diffs on completion
	mockPayload := payload
	mockPayload.InputLen = 4096
	mockPayload.FastSimMode = true
	rawMock, _ := json.Marshal(mockPayload)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/simulate/jobs", bytes.NewReader(rawMock))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("fast mock job code=%d body=%s", rec.Code, rec.Body.String())
	}
	var mockJob model.SimulationJobStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &mockJob)
	if len(mockJob.InputParams) == 0 {
		t.Fatalf("expected fast mock job 202 response to include input_params, got %+v", mockJob)
	}
	mockDeadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(mockDeadline) {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/recommend/simulate/jobs/"+mockJob.JobID, nil)
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		_ = json.Unmarshal(rec.Body.Bytes(), &mockJob)
		if mockJob.Status == "succeeded" || mockJob.Status == "failed" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if mockJob.Status != "succeeded" || mockJob.Simulation == nil || len(mockJob.Simulation.InputParams) == 0 || len(mockJob.Simulation.ConfigDiffs) == 0 {
		t.Fatalf("expected fast mock job to succeed with input_params and config_diffs, got %+v", mockJob)
	}

	// 4. Download bundle with use_simulation:true and inspect packaged scripts
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/bundle", bytes.NewReader(rawPayload))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("bundle code=%d body=%s", rec.Code, rec.Body.String())
	}
	gr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	var prefillScript string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(hdr.Name, "prefill") && strings.HasSuffix(hdr.Name, ".sh") {
			data, _ := io.ReadAll(tr)
			prefillScript += string(data) + "\n"
		}
	}
	hasServeFlags := strings.Contains(prefillScript, "--tensor-parallel-size 4") && strings.Contains(prefillScript, "--max-num-seqs 42")
	hasLauncherFlags := strings.Contains(prefillScript, "--tp-size 4") && strings.Contains(prefillScript, "--dp-size 2") && strings.Contains(prefillScript, "--dp-size-local 2") && strings.Contains(prefillScript, "max_num_seqs=42")
	if !hasServeFlags && !hasLauncherFlags {
		t.Fatalf("expected simulated prefill flags in bundle, got:\n%s", prefillScript)
	}

	// 5. Cancel slow job propagates cancellation
	slowMode.Store(true)
	cancelPayload := payload
	cancelPayload.InputLen = 32768 // bypass cache
	rawCancel, _ := json.Marshal(cancelPayload)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/simulate/jobs", bytes.NewReader(rawCancel))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var slowJob model.SimulationJobStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &slowJob)
	time.Sleep(150 * time.Millisecond)

	req = httptest.NewRequest(http.MethodPost, "/api/v1/recommend/simulate/jobs/"+slowJob.JobID+"/cancel", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel code=%d body=%s", rec.Code, rec.Body.String())
	}
	time.Sleep(150 * time.Millisecond)
	if cancelCount.Load() < 1 {
		t.Fatalf("expected remote cancel to be called, count=%d", cancelCount.Load())
	}
}
