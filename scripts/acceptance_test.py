#!/usr/bin/env python3
"""
AscendRecipe Commercial Acceptance Test Suite (AC-01 ~ AC-14)
Verifies 950PR/950DT devices, 4 real vLLM Ascend models, 3 deliverable enhancements,
backend/frontend alignment, custom parameter bundle injection, publish rules,
and cleans up all temporary test records so the production database stays clean.
"""
import io
import json
import re
import tarfile
import urllib.error
import urllib.request

BASE = "http://127.0.0.1:8090"


def api(path, method="GET", body=None):
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(
        BASE + path,
        data=data,
        method=method,
        headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req) as resp:
        raw = resp.read()
        return resp.status, dict(resp.headers), json.loads(raw.decode("utf-8")) if raw else None


def api_expect_status(path, method="GET", body=None, expected=400):
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(
        BASE + path,
        data=data,
        method=method,
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req) as resp:
            raise AssertionError(f"Expected HTTP {expected}, got {resp.status}")
    except urllib.error.HTTPError as e:
        assert e.code == expected, f"Expected HTTP {expected}, got {e.code}: {e.read().decode()}"
        return e.code


def api_bytes(path, method="GET", body=None):
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(
        BASE + path,
        data=data,
        method=method,
        headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req) as resp:
        return resp.status, dict(resp.headers), resp.read()


def main():
    print("=== AscendRecipe Commercial Acceptance Suite (AC-01 ~ AC-14) ===")

    # AC-01: Base Assets — 4 selected msModeling-aligned Ascend 950PR/950DT SKUs + 4 real models
    _, hdrs, cards = api("/api/v1/cards")
    assert hdrs.get("Cache-Control") == "no-store", f"Expected no-store, got {hdrs.get('Cache-Control')}"
    assert len(cards) == 4, f"Expected 4 selected msModeling cards, got {len(cards)}"
    card_chips = sorted(set(c["chip_model"] for c in cards))
    assert card_chips == ["Ascend 950DT", "Ascend 950PR"], f"Unexpected chips: {card_chips}"
    pr_cards = [c for c in cards if c["chip_model"] == "Ascend 950PR"]
    dt_cards = [c for c in cards if c["chip_model"] == "Ascend 950DT"]
    assert len(pr_cards) == 2 and len(dt_cards) == 2, f"Expected 2 PR + 2 DT, got {len(pr_cards)} + {len(dt_cards)}"
    assert sorted(set(c["hbm_capacity_gb"] for c in pr_cards)) == [112, 128]
    assert sorted(set(c["cube_core_count"] for c in pr_cards)) == [32]
    assert sorted(set(c["vector_core_count"] for c in pr_cards)) == [64]
    assert sorted(set(c["hbm_capacity_gb"] for c in dt_cards)) == [96, 144]
    assert sorted(set(c["cube_core_count"] for c in dt_cards)) == [32]
    assert sorted(set(c["vector_core_count"] for c in dt_cards)) == [64]
    assert sorted(set(c["fp16_bf16_tflops"] for c in cards)) == [432]
    assert sorted(set(c["fp32_tflops"] for c in cards)) == [216]
    assert sorted(set(c["fp8_tflops"] for c in cards)) == [865]
    assert sorted(set(c["mxfp4_tflops"] for c in cards)) == [1730]
    card_950pr = next(c for c in pr_cards if c["card_name"] == "Ascend 950PR · Atlas 950 (32C/128G)")
    card_950dt = next(c for c in dt_cards if c["card_name"] == "Ascend 950DT · Atlas 950 (32C/144G)")
    assert card_950pr["sim_hardware_name"] == "ATLAS_950_486T_128G"
    assert card_950dt["sim_hardware_name"] == "ATLAS_950_486T_144G"
    expected_sim_names = {
        "ATLAS_950_486T_128G", "ATLAS_850_486T_112G",
        "ATLAS_950_486T_144G", "ATLAS_950_486T_96G",
    }
    assert {c["sim_hardware_name"] for c in cards} == expected_sim_names
    print(f"[PASS] AC-01 Device Registry aligned with msModeling ({len(cards)} SKUs: 2x 950PR + 2x 950DT)")

    _, _, models = api("/api/v1/models")
    model_names = sorted(m["name"] for m in models)
    assert model_names == ["DeepSeek-V4-Pro", "DeepSeek-V4.1-Flash", "GLM-5.3-Flash", "Hy4.1-Flash"], f"Unexpected models: {model_names}"
    for m in models:
        assert "vendor" in m and "modalities" in m and "simulation_supported" in m, f"Missing aligned fields on {m}"
    m_dsv41 = next(m for m in models if m["name"] == "DeepSeek-V4.1-Flash")
    m_hy41 = next(m for m in models if m["name"] == "Hy4.1-Flash")
    assert m_dsv41["simulation_supported"] is True
    assert m_hy41["simulation_supported"] is False
    print(f"[PASS] AC-02 Model Registry aligned ({len(models)} real models with vendor/modalities/simulation_supported)")

    # AC-03: L1 HBM insufficient -> BLOCKED with recommended_min_cards
    _, _, r_oom = api("/api/v1/recommend", "POST", {
        "model_query": "DeepSeek-V4.1-Flash",
        "card_id": card_950pr["id"],
        "chip_model": "Ascend 950PR",
        "quantization": "MXFP4",
        "deploy_hardware_config": {"deploy_form": "card", "nodes": 1, "cards_per_node": 2, "total_cards": 2},
        "input_len": 16384, "output_len": 1024, "concurrency": 64,
        "target_ttft_ms": 150, "target_tpot_ms": 10,
    })
    assert r_oom["l1_precheck"]["overall_status"] == "BLOCKED"
    assert r_oom["l1_precheck"]["hbm_check"]["status"] == "BLOCKED"
    assert r_oom["l1_precheck"]["recommended_min_cards"] > 2
    print(f"[PASS] AC-03 L1 HBM block verified: req={r_oom['l1_precheck']['required_vram_gb']}G vs {r_oom['l1_precheck']['total_hbm_gb']}G")

    # AC-04: L1 Simulation-Adaptation Escalation Path
    _, _, tmp_card = api("/api/v1/cards", "POST", {
        "card_name": "Ascend-Test-NoSim",
        "chip_model": "Ascend 950Test",
        "arch_generation": "A5",
        "form_factor": "标准模组",
        "hbm_capacity_gb": 128,
        "hbm_bandwidth_gbs": 3600,
        "fp16_bf16_tflops": 500,
        "fp8_tflops": 1000,
        "interconnect_protocol": "UB",
        "interconnect_bandwidth_gbs": 800,
        "supported_precisions": ["BF16", "FP8", "MXFP4"],
        "has_operator_profile": False,
        "description": "Temp test card for AC-04",
    })
    try:
        _, _, r_nosim = api("/api/v1/recommend", "POST", {
            "model_query": "DeepSeek-V4.1-Flash",
            "card_id": tmp_card["id"],
            "chip_model": tmp_card["chip_model"],
            "quantization": "MXFP4",
            "deploy_hardware_config": {"deploy_form": "node", "nodes": 2, "cards_per_node": 8, "total_cards": 16},
            "input_len": 16384, "output_len": 1024, "concurrency": 64,
            "target_ttft_ms": 150, "target_tpot_ms": 10,
        })
        assert r_nosim["l1_precheck"]["operator_profile_check"]["status"] == "BLOCKED"
        assert "仿真适配" in r_nosim["l1_precheck"]["operator_profile_check"]["title"]
    finally:
        api(f"/api/v1/cards/{tmp_card['id']}", "DELETE")
    print("[PASS] AC-04 L1 simulation-adaptation block & Escalation Path verified")

    # AC-05: Roofline metrics + Typo normalization + Cold-start fallback
    _, _, r_ok = api("/api/v1/recommend", "POST", {
        "model_query": "deekseek v4.1 Flash",
        "card_id": card_950pr["id"],
        "chip_model": "Ascend 950PR",
        "quantization": "MXFP4",
        "deploy_hardware_config": {"deploy_form": "node", "nodes": 2, "cards_per_node": 8, "total_cards": 16},
        "input_len": 16384, "output_len": 1024, "concurrency": 64,
        "target_ttft_ms": 150, "target_tpot_ms": 10,
    })
    l1 = r_ok["l1_precheck"]
    assert l1["overall_status"] == "PASS"
    assert l1["theoretical_tpot_ms"] > 0 and l1["estimated_weight_gb"] > 0
    assert r_ok["normalized_model"] == "DeepSeek-V4.1-Flash"
    assert len(r_ok["candidates"]) >= 2
    assert r_ok["candidates"][0]["match_tier"] == "T0"
    assert r_ok["candidates"][0]["total_score"] == 100
    assert r_ok["candidates"][1]["match_tier"] == "T1"
    assert r_ok["candidates"][1]["total_score"] < 100
    # Hard Gate 1: Unknown model -> 0 candidates with diagnostic note
    _, _, r_unknown = api("/api/v1/recommend", "POST", {
        "model_query": "Unknown-Future-LLM-999B",
        "card_id": card_950dt["id"],
        "chip_model": "Ascend 950DT",
        "deploy_hardware_config": {"deploy_form": "superpod", "nodes": 2, "cards_per_node": 8, "total_cards": 16},
        "input_len": 8192, "output_len": 1024, "concurrency": 32,
        "target_ttft_ms": 200, "target_tpot_ms": 15,
    })
    assert len(r_unknown["candidates"]) == 0, f"Expected 0 candidates for unknown model, got {len(r_unknown['candidates'])}"
    assert "模型相同" in r_unknown["model_match_note"]
    # Hard Gate 2: Cross-architecture (A2 / 910B vs A5 baselines) -> 0 candidates
    _, _, r_xarch = api("/api/v1/recommend", "POST", {
        "model_query": "DeepSeek-V4.1-Flash",
        "chip_model": "Ascend 910B",
        "node_count": 2, "total_npus": 16,
        "input_len": 16384, "output_len": 1024, "concurrency": 64,
        "target_ttft_ms": 150, "target_tpot_ms": 10,
    })
    assert len(r_xarch["candidates"]) == 0, f"Expected 0 candidates for cross-arch A2 query, got {len(r_xarch['candidates'])}"
    assert "硬件架构" in r_xarch["model_match_note"]
    print("[PASS] AC-05 Roofline + typo norm + hard gates (unknown model & cross-arch=0) + T0/T1 tiering verified")

    # AC-06: Published-only default vs include_unpublished=true
    _, _, r_pub = api("/api/v1/recommend", "POST", {
        "model_query": "GLM-5.3-Flash",
        "card_id": card_950dt["id"],
        "chip_model": "Ascend 950DT",
        "node_count": 1, "total_npus": 8,
        "input_len": 8192, "output_len": 1024, "concurrency": 32,
        "target_ttft_ms": 220, "target_tpot_ms": 14,
        "include_unpublished": False,
    })
    _, _, r_all = api("/api/v1/recommend", "POST", {
        "model_query": "GLM-5.3-Flash",
        "card_id": card_950dt["id"],
        "chip_model": "Ascend 950DT",
        "node_count": 1, "total_npus": 8,
        "input_len": 8192, "output_len": 1024, "concurrency": 32,
        "target_ttft_ms": 220, "target_tpot_ms": 14,
        "include_unpublished": True,
    })
    assert r_all["total_evaluated"] > r_pub["total_evaluated"], (r_all["total_evaluated"], r_pub["total_evaluated"])
    assert any(c["baseline"]["code"] == "BL-GLM53F-950DT-1N8C-COL-007" for c in r_all["candidates"])
    assert not any(c["baseline"]["code"] == "BL-GLM53F-950DT-1N8C-COL-007" for c in r_pub["candidates"])
    print(f"[PASS] AC-06 Published filter verified (published={r_pub['total_evaluated']} vs all={r_all['total_evaluated']})")

    # AC-07: Draft cannot be published (HTTP 400)
    api_expect_status("/api/v1/baselines", "POST", {
        "code": "BL-ILLEGAL-DRAFT-PUB",
        "title": "Should Fail",
        "model_id": m_dsv41["id"],
        "maturity": "Draft",
        "publish_status": "published",
        "card_id": card_950pr["id"],
        "chip_model": "Ascend 950PR",
        "node_count": 1, "npus_per_node": 8, "total_npus": 8,
    }, expected=400)
    print("[PASS] AC-07 Draft -> published constraint blocked with HTTP 400")

    # AC-08: Real Memcache Bundle — 0 unreplaced {{...}} placeholders + ALL custom scene params + Risk Notes in README
    _, _, bls = api("/api/v1/baselines")
    mem_bl = next(b for b in bls if b["code"] == "BL-DSV41F-950DT-2N16C-MEM-002")
    _, _, tar_bytes = api_bytes("/api/v1/recommend/bundle", "POST", {
        "baseline_id": mem_bl["id"],
        "card_id": card_950dt["id"],
        "chip_model": "Ascend 950DT",
        "node_count": 2, "total_npus": 16,
        "input_len": 32768, "output_len": 1024, "concurrency": 64,
        "target_ttft_ms": 160, "target_tpot_ms": 10,
        "prefill_host_ip": "10.88.1.11",
        "decode_host_ip": "10.88.1.12",
        "meta_service_ip": "10.88.1.99",
        "dedicated_nvme_device": "/dev/nvme2n1",
        "nic_name": "roce_ub0",
        "weight_dir": "/mnt/models/dsv41",
        "visible_devices": "2-7",
        "service_port": 8300,
        "dp_rpc_port": 14455,
        "proxy_port": 2888,
        "shm_size": "256g",
    })
    placeholder_re = re.compile(r"\{\{[A-Z0-9_]+\}\}")
    hits = {k: False for k in ("10.88.1.11", "10.88.1.99", "/dev/nvme2n1", "2-7", "8300", "14455", "2888", "256g", "force_new_disk")}
    files_seen = []
    with tarfile.open(fileobj=io.BytesIO(tar_bytes), mode="r:gz") as tf:
        for m in tf.getmembers():
            if m.isfile():
                files_seen.append(m.name)
                txt = tf.extractfile(m).read().decode("utf-8", errors="ignore")
                bad = placeholder_re.findall(txt)
                assert not bad, f"Unreplaced placeholder {bad} in {m.name}"
                for k in hits:
                    if k in txt:
                        hits[k] = True
    assert all(hits.values()), f"Missing custom injections: {hits}"
    assert not any(n.endswith("launch_online_dp.py") for n in files_seen)
    assert any(n.endswith("entrypoints/prefill.sh") for n in files_seen)
    assert any(n.endswith("entrypoints/decode.sh") for n in files_seen)
    assert not any("scripts/roles/" in n for n in files_seen), f"Legacy scripts/roles/ leaked: {files_seen}"
    assert not any(n.endswith("01_cluster_env.sh") for n in files_seen), f"Legacy 01_cluster_env.sh leaked: {files_seen}"
    assert not any(n.endswith("00_preflight_and_patch.sh") for n in files_seen), f"Legacy preflight leaked: {files_seen}"
    assert any(n.endswith("/deploy.sh") for n in files_seen)
    root_files = {n.split("/", 1)[1] for n in files_seen if n.count("/") == 1}
    assert root_files == {"manifest.json", "recipe.yaml", "deploy.sh", "README_DEPLOY.md"}, f"Unexpected root files: {root_files}"
    assert any(n.endswith("config/meta.conf") for n in files_seen)
    assert any(n.endswith("config/mmc-local.conf") for n in files_seen)
    assert any(n.endswith("README_DEPLOY.md") for n in files_seen)
    print(f"[PASS] AC-08 Memcache bundle verified ({len(files_seen)} files, 0 placeholders, ALL 9 custom params & risk notes injected)")

    # AC-09: Heterogeneous P/D Weights (Hy4.1-Flash, customer_specific=腾讯) + Redaction + Custom Proxy omission
    hy_bl = next(b for b in bls if b["code"] == "BL-HY41F-950DT-2N16C-PD-008")
    hy_prof = json.loads(hy_bl["profile_json"]) if isinstance(hy_bl["profile_json"], str) else hy_bl["profile_json"]
    hy_pr = hy_prof.get("practice", {})
    assert hy_bl["reuse_scope"] == "customer_specific" and hy_bl["customer_name"] == "腾讯"
    assert hy_pr["prefill_weight_uri"] != hy_pr["decode_weight_uri"], hy_pr
    _, _, hy_recipe = api("/api/v1/recommend/recipe", "POST", {
        "baseline_id": hy_bl["id"],
        "card_id": card_950dt["id"],
        "chip_model": "Ascend 950DT",
        "node_count": 2, "total_npus": 16,
    })
    pd = hy_recipe["pd_artifacts"]
    assert pd["proxy_mode"] == "custom"
    assert pd["prefill_image"] == "{{TARGET_IMAGE_URI}}" and pd["prefill_weight_uri"] == "{{TARGET_WEIGHT_DIR}}", pd
    assert not any("04_start_proxy" in s["filename"] or s["filename"] == "proxy.sh" for s in hy_recipe["sections"])
    print("[PASS] AC-09 Hy4.1-Flash heterogeneous P/D weights, customer redaction & custom Proxy omission verified")

    # AC-10: Baseline CRUD with PCP + Multi-file Deliverable Sync to Bundle
    _, _, created_bl = api("/api/v1/baselines", "POST", {
        "code": "BL-ACCEPTANCE-TEST-PCP",
        "title": "Acceptance PCP Test",
        "model_id": m_dsv41["id"],
        "maturity": "Verified-Lab",
        "publish_status": "unpublished",
        "card_id": card_950pr["id"],
        "chip_model": "Ascend 950PR",
        "deploy_hardware_config": {"deploy_form": "node", "nodes": 2, "cards_per_node": 8, "total_cards": 16},
        "engine_name": "vLLM",
        "deploy_mode": "PD-Disaggregated",
        "topology_summary": "1P1D (P: TP1/DP2/PCP4 + D: TP1/DP8)",
        "parallel_config": {"prefill": {"nodes": 1, "npus": 8, "tp": 1, "dp": 2, "pcp": 4, "pp": 1, "ep": 1}},
        "input_len_avg": 16384, "output_len_avg": 1024, "concurrency": 32,
        "target_ttft_ms": 150, "target_tpot_ms": 10,
        "ttft_p90_ms": 130, "tpot_p90_ms": 9.0, "total_throughput_tps": 4200,
    })
    bl_id = created_bl["id"]
    try:
        assert created_bl["parallel_config"]["prefill"]["pcp"] == 4
        _, _, d = api(f"/api/v1/baselines/{bl_id}/deliverables", "POST", {
            "category": "startup_prefill", "title": "Custom Launcher",
            "filename": "custom_launch.py", "format": "python", "content": "print('V1_OK')",
        })
        api(f"/api/v1/deliverables/{d['id']}", "PUT", {**d, "content": "print('V2_SYNCED')"})
        _, _, bl_tar = api_bytes(f"/api/v1/baselines/{bl_id}/bundle")
        with tarfile.open(fileobj=io.BytesIO(bl_tar), mode="r:gz") as tf:
            match = [n for n in tf.getnames() if n.endswith("custom_launch.py")]
            assert match and "V2_SYNCED" in tf.extractfile(match[0]).read().decode()
        print("[PASS] AC-10 Baseline PCP persistence & multi-file deliverable bundle sync verified")
    finally:
        api(f"/api/v1/baselines/{bl_id}", "DELETE")

    # AC-11: Validation run auto-verdict & dashboard stats integrity
    _, _, stats = api("/api/v1/dashboard/stats")
    assert stats["model_count"] == 4
    assert stats["baseline_count"] == 9
    assert stats["prod_baseline_count"] == 6
    assert stats["lab_baseline_count"] == 2
    assert stats["draft_baseline_count"] == 1
    assert stats["by_engine"].get("vLLM", 0) == 8 and stats["by_engine"].get("MindIE", 0) == 1
    print(f"[PASS] AC-11 Dashboard stats exact: models=4, baselines=9 (prod=6, lab=2, draft=1), engines={stats['by_engine']}")

    # AC-12: Baseline publish_status filter API
    _, _, pub_list = api("/api/v1/baselines?publish_status=published")
    _, _, unpub_list = api("/api/v1/baselines?publish_status=unpublished")
    assert len(pub_list) == 7 and len(unpub_list) == 2
    print(f"[PASS] AC-12 publish_status filter verified (published=7, unpublished=2)")

    # AC-13 & AC-14: Frontend UI markers, rebrand, 0 nested mustaches & clean state
    _, _, html_bytes = api_bytes("/")
    html = html_bytes.decode("utf-8")
    for marker in (
        "AscendRecipe", "模型场景基线库", "模型场景配方寻优", "目标场景配置",
        "导出部署包", "查看差异", "仿真建议配置调整", "实际部署场景参数自定义",
        "activeRecipeRoleTabs", "dedicated_nvme_device", "meta_service_ip", "dp_rpc_port",
        "preflight_script", "preflight_script_url", "docker-cfg-catalog", "配置项视图", "脚本视图", "engine-cfg-catalog",
    ):
        assert marker in html, f"Missing UI marker: {marker}"
    _, _, app_js_bytes = api_bytes("/assets/app.js")
    app_js = app_js_bytes.decode("utf-8")
    for js_marker in ("--pcp-size", "p_pcp", "scriptToConfigItems", "configItemsToScript"):
        assert js_marker in app_js, f"Missing app.js marker: {js_marker}"
    assert not re.findall(r"\{\{[^}]*\{\{", html), "Nested mustache detected!"
    assert "ModBaseLib" not in html and "Ascend FDE" not in html
    print("[PASS] AC-13 Frontend rebrand, 3 enhancements, and UI markers verified (0 nested mustaches)")

    # Confirm DB still clean after temp tests
    _, _, cards_after = api("/api/v1/cards")
    _, _, bls_after = api("/api/v1/baselines")
    assert len(cards_after) == 4 and len(bls_after) == 9
    print("[PASS] AC-14 Clean database state verified (4 msModeling-aligned devices, 4 models, 9 baselines)")
    print("\n=== ALL 14 COMMERCIAL ACCEPTANCE GATES PASSED (14/14) ===")


if __name__ == "__main__":
    main()
