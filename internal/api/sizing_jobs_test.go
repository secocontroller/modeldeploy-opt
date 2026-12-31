package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"modbaselib/internal/db"
	"modbaselib/internal/model"
	"modbaselib/internal/repository"
	"modbaselib/internal/seed"
)

func TestAsyncSizingJobsAPI(t *testing.T) {
	tmpDB := filepath.Join(t.TempDir(), "sizing_test.db")
	conn, err := db.Open(tmpDB)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	repo := repository.New(conn)
	if err := seed.EnsureSeedData(repo); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	NewHandler(repo).RegisterRoutes(mux)

	payload := model.HardwareSizingRequest{
		ModelQuery:     "DeepSeek-V4.1-Flash",
		InputLen:       8192,
		OutputLen:      1024,
		TargetTTFTMS:   300,
		TargetTPOTMS:   20,
		TargetQPS:      4,
		DeviceCounts:   []int{8},
		MaxConcurrency: 4,
		FastSimMode:    true,
	}
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sizing/jobs", bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("create sizing job expected 202, got %d body=%s", rec.Code, rec.Body.String())
	}

	var job model.HardwareSizingJobStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil {
		t.Fatal(err)
	}
	if job.JobID == "" || job.TotalTasks == 0 {
		t.Fatalf("unexpected initial sizing job: %+v", job)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/sizing/jobs/"+job.JobID, nil)
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		_ = json.Unmarshal(rec.Body.Bytes(), &job)
		if job.Status == "succeeded" || job.Status == "failed" || job.Status == "cancelled" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if job.Status != "succeeded" {
		t.Fatalf("expected sizing job succeeded, got %+v", job)
	}
	if len(job.Recommendations) == 0 || len(job.Recommendations) > 3 {
		t.Fatalf("expected 1..3 recommendations, got %d (tasks=%+v rejected=%+v)", len(job.Recommendations), job.Tasks, job.Rejected)
	}
	if job.Recommendations[0].Score <= 0 || job.Recommendations[0].SummaryReason == "" {
		t.Fatalf("expected scored recommendation with reason, got %+v", job.Recommendations[0])
	}
	for _, tk := range job.Tasks {
		if tk.Progress < 1.0 || tk.ProgressText == "" {
			t.Fatalf("expected completed task %s to have progress=1.0 and progress_text, got progress=%v text=%q status=%s", tk.TaskID, tk.Progress, tk.ProgressText, tk.Status)
		}
	}

	// Verify cancel endpoint accepts valid job ID
	req = httptest.NewRequest(http.MethodPost, "/api/v1/sizing/jobs/"+job.JobID+"/cancel", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel endpoint returned %d: %s", rec.Code, rec.Body.String())
	}
}
