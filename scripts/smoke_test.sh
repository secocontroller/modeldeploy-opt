#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8090}"

echo "[INFO] 1/5 Checking /api/v1/health..."
curl --fail -s "${BASE_URL}/api/v1/health" | python3 -m json.tool | head -n 20

echo "[INFO] 2/5 Checking frontend HTML & Vue 3 local runtime..."
curl --fail -s -I "${BASE_URL}/" | head -n 3
curl --fail -s -I "${BASE_URL}/assets/vendor/vue.global.prod.js" | head -n 3

echo "[INFO] 3/5 Testing core Recommendation & Recipe Generator (including typo normalization 'deekseek v4.1 Flash')..."
curl --fail -s -X POST "${BASE_URL}/api/v1/recommend" \
  -H "Content-Type: application/json" \
  -d '{
    "model_query": "deekseek v4.1 Flash",
    "chip_model": "Ascend 950PR",
    "node_count": 2,
    "total_npus": 16,
    "input_len": 16384,
    "output_len": 1024,
    "concurrency": 64,
    "target_ttft_ms": 150,
    "target_tpot_ms": 10
  }' | python3 -c '
import json, sys
d = json.load(sys.stdin)
print("[OK] Normalized Model :", d["normalized_model"])
print("[OK] Match Note       :", d.get("model_match_note", ""))
print("[OK] Candidates Count :", len(d["candidates"]))
top = d["candidates"][0]
print("[OK] Top Baseline     :", top["baseline"]["code"], "Score:", top["total_score"], "SLA:", top["sla_feasibility"])
rcp = d["top_recipe"]
print("[OK] Recipe ID        :", rcp["recipe_id"], "Sections:", len(rcp["sections"]))
'

echo "[INFO] 4/5 Testing .tar.gz deployment bundle download..."
curl --fail -s -X POST "${BASE_URL}/api/v1/recommend/bundle" \
  -H "Content-Type: application/json" \
  -d '{"baseline_id": 1, "chip_model": "Ascend 950PR", "node_count": 2, "total_npus": 16, "input_len": 16384, "output_len": 1024, "target_ttft_ms": 150, "target_tpot_ms": 10}' \
  -o /tmp/modbaselib_test_bundle.tar.gz
tar -tzf /tmp/modbaselib_test_bundle.tar.gz
rm -f /tmp/modbaselib_test_bundle.tar.gz

echo "[INFO] 5/5 Testing Validation Run submission & SLA auto-verdict..."
curl --fail -s -X POST "${BASE_URL}/api/v1/validations" \
  -H "Content-Type: application/json" \
  -d '{
    "baseline_id": 1,
    "project_name": "SmokeTest-950PR-Verify",
    "tester": "AutoVerifier",
    "target_chip": "Ascend 950PR",
    "target_nodes": 2,
    "target_npus": 16,
    "workload_desc": "16K+1K @ c=64",
    "target_ttft_ms": 150,
    "target_tpot_ms": 10,
    "measured_ttft_p90_ms": 129.0,
    "measured_tpot_p90_ms": 8.7,
    "measured_throughput_tps": 5020,
    "accuracy_pass": true,
    "notes": "Automated E2E smoke test verification."
  }' | python3 -c 'import json,sys; d=json.load(sys.stdin); print("[OK] Validation ID:", d["id"], "Verdict:", d["sla_verdict"])'

echo "[PASS] All ModBaseLib end-to-end smoke checks succeeded!"
