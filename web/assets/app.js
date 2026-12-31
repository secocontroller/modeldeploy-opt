const { createApp } = Vue;

const app = createApp({
  data() {
    return {
      activeView: 'baselines',
      modelRegistryPage: 'list',
      modelRegistryNavToken: 0,
      hwCreateToken: 0,
      stats: {},
      hardwareList: [],
      models: [],
      baselines: [],
      allBaselines: [],
      validations: [],
      toastMsg: '',

      // Recommend & Recipe state (pre-filled with user's flagship scenario!)
      recLoading: false,
      showRecAdvanced: false,
      l1Expanded: false,
      simDiffExpanded: false,
      showClusterParams: false,
      recipeViewTab: 'scripts',
      recipeWorkbenchTab: 'deploy',
      recipeDetailView: 'items',
      recipeRoleTab: 'prefill',
      dockerRunExpanded: false,
      recProgress: { visible: false, running: false, hasError: false, steps: [] },
      msmodelingStatus: null,
      simJob: null,
      simJobExpanded: true,
      simPollTimer: null,
      useSimRecommendations: true,
      simAppliedRecipe: null,

      // Hardware Sizing (multi-hardware parallel msModeling evaluation)
      sizingLoading: false,
      showSizingAdvanced: false,
      sizingTasksExpanded: false,
      sizingHwDropdownOpen: false,
      sizingHwSearch: '',
      sizingPollTimer: null,
      sizingJob: null,
      sizingDetailRec: null,
      sizingForm: {
        model_query: 'DeepSeek-V4.1-Flash',
        candidate_card_ids: [],
        input_len: 16384,
        output_len: 1024,
        target_ttft_ms: 150,
        target_tpot_ms: 10,
        target_qps: 4,
        prefix_cache_hit_ratio: 0,
        quantize_linear: '',
        quantize_attention: '',
        speculative_method: '',
        num_speculative_tokens: 4,
        allow_pd_disagg: true,
        allow_heterogeneous_pd: true,
        sort_preference: 'min_cards',
        max_concurrency: 4,
        fast_mode: false
      },
      baseFallbackRecipe: null,
      selectedRecCompareIds: [],
      gapInspectCandidate: null,
      recForm: {
        model_query: 'DeepSeek-V4.1-Flash',
        business_type: 'text_gen',
        workload_profile: {
          resolution: '1024x1024',
          steps: 28,
          batch_images: 1,
          input_audio_sec: 10,
          output_audio_sec: 15,
          video_duration_s: 5
        },
        sla_targets: {
          e2e_latency_s: 5,
          images_per_min: 12,
          videos_per_min: 2,
          ttfa_ms: 300,
          rtf: 0.5,
          qps: 10
        },
        card_id: 0,
        chip_model: 'Ascend 950PR',
        deploy_form: 'node',
        interconnect_type: 'UB / HCCS',
        inter_node_network: 'RoCE v2 400G',
        host_ddr_gb: 1024,
        node_count: 2,
        cards_per_node: 8,
        total_npus: 16,
        input_len: 16384,
        output_len: 1024,
        concurrency: 0,
        prefix_cache_hit_ratio: '',
        target_qps: 0,
        sim_mode: '',
        fast_mode: false,
        enable_decode_kv_offload: false,
        compile_enabled: false,
        target_ttft_ms: 150,
        target_tpot_ms: 10,
        engine_name: '',
        deploy_mode: '',
        quantization: '',
        multimodal_enabled: false,
        include_cross_model: false,
        include_unpublished: false,
        general_only: false,
        prefill_host_ip: '10.10.1.11',
        decode_host_ip: '10.10.1.12',
        proxy_host_ip: '',
        proxy_mode: '',
        nic_name: 'enp189s0f0',
        weight_dir: '',
        target_image_uri: '',
        target_weight_uri: '',
        visible_devices: '0-7',
        prefill_visible_devices: '',
        decode_visible_devices: '',
        service_port: 8000,
        proxy_port: 1999,
        dp_rpc_port: 13355,
        shm_size: '512g',
        meta_service_ip: '',
        dedicated_nvme_device: '/dev/nvme0n1'
      },
      recResult: null,
      selectedCandidate: null,
      selectedRecipeMode: '',
      activeRecipe: null,
      activeRecipeTab: '',

      // Baselines filter, sort & detail workbench
      customerOptions: ['腾讯', '字节', '蚂蚁', '小红书', '阿里', '百度', '美团', '华为云', '其它'],
      blFilter: { keyword: '', model_id: '', chip_model: '', maturity: '', publish_status: '', reuse_scope: '', customer_name: '' },
      blSortBy: 'updated',
      showCompareModal: false,
      detailBaseline: null,
      detailTab: 'overview',
      detailStep: 1,
      detailDeliverableTab: 'prefill',
      editingBaselineId: 0,

      // Models base registry filter & weight archive modal
      modelFilter: { keyword: '', family: '', arch_type: '', task_type: '' },
      selectedModelDetail: null,
      editingVariantIdx: null, // -1 for new, >=0 for editing existing
      variantForm: {
        name: '', param_spec: '', checkpoint: '', quant_format: 'FP8',
        archive_url: '', internal_mirror_url: '', checksum: '',
        disk_gb: 0, min_vram_gb: 0, recommended_chips_str: '', notes: ''
      },

      // Hardware base registry filter
      hwFilter: { series: '', fp8: '' },

      // Deliverables workbench
      selectedDelBaselineID: null,
      currentDeliverables: [],
      showDelModal: false,
      delForm: { id: 0, category: 'startup_prefill', title: '', filename: '', format: 'bash', description: '', content: '' },

      // Fork modal
      showForkModal: false,
      forkParent: {},
      forkForm: {
        new_code: '', new_title: '', new_version: 'v2.0', maturity: 'Verified-Lab',
        owner_fde: '', project_source: '', optimization_diff: '',
        chip_model: '', ttft_p90_ms: 0, tpot_p90_ms: 0, total_throughput_tps: 0, validation_run_id: null
      },

      // Validation modal
      showValidationModal: false,
      valForm: {
        baseline_id: 0, project_name: '', tester: '', target_chip: 'Ascend 950PR',
        target_nodes: 2, target_npus: 16, workload_desc: '16K input + 1K output @ concurrency 64',
        target_ttft_ms: 150, target_tpot_ms: 10, measured_ttft_p90_ms: 132, measured_tpot_p90_ms: 8.8,
        measured_throughput_tps: 4950, accuracy_pass: true, notes: ''
      },

      // New baseline modal
      showNewBaselineModal: false,
      newBlStep: 1,
      newBlDeliverableTab: 'prefill',
      pendingFileImportField: '',
      verifyUploadCategory: '性能压测',
      previewAttachment: null,
      showAddSlaReq: false,
      newSlaReqDraft: { name: '', unit: '' },
      showAddSlaRes: false,
      newSlaResDraft: { name: '', unit: '' },
      showPreflightEditor: false,
      activeContainerTab: 'prefill',
      npuPrecisionOptions: ['BF16', 'FP16', 'FP8', 'MXFP8', 'MXFP4', 'W8A8', 'W8A8C8', 'W4A8', 'W4A8C8', 'W4A16', 'W8A16'],
      registrySnapshot: { families: [], models: [], artifacts: [] },
      newBlForm: {
        code: '', title: '', model_id: 0, model_name: '', artifact_key: '', model_variant: '', weight_uri: '',
        version: 'v1.0', maturity: 'Verified-Lab', publish_status: 'published',
        reuse_scope: 'general', customer_name: '其它',
        card_id: 0, chip_model: '', node_form_factor: '', node_count: 1, npus_per_node: 8, total_npus: 8,
        deploy_hardware_config: {
          deploy_form: 'node',
          nodes: 1,
          cards_per_node: 8,
          total_cards: 8,
          interconnect_type: 'HCCS / UB',
          inter_node_network: 'RoCE v2 400G',
          host_ddr_gb: 1024
        },
        engine_name: 'vLLM', engine_version: '', cann_version: '',
        deploy_mode: 'PD-Disaggregated', kv_pool_enabled: false, topology_summary: '', quantization: 'FP8', kv_cache_dtype: 'fp8',
        topology_spec: {
          p_instances: 1, d_instances: 1,
          p_nodes_per_instance: 1, d_nodes_per_instance: 1,
          p_tp: 1, p_dp: 8, p_pp: 1, p_ep: 1, p_pcp: 1,
          d_tp: 1, d_dp: 8, d_pp: 1, d_ep: 1,
          c_tp: 8, c_dp: 1, c_pp: 1, c_ep: 1
        },
        input_len_avg: 4096, output_len_avg: 1024, concurrency: 32, qps: 0, prefix_cache_hit_ratio: 0,
        target_ttft_ms: 150, target_tpot_ms: 10,
        ttft_p90_ms: 0, tpot_p90_ms: 0, total_throughput_tps: 0,
        image_uri: '', owner_fde: '', summary: '',
        sla_req_custom: [], sla_res_custom: [],
        practice: {
          pd_same_artifacts: true,
          proxy_mode: 'custom',
          kv_transfer_backend: 'Mooncake (RDMA)',
          multi_node_launcher: 'dp_rpc',
          weight_distribution: 'shared_fs',
          proxy_orchestration_api: '',
          proxy_interface_doc_url: '',
          proxy_interface_docs: [],
          restricted_items: [],
          replacement_guide: '',
          prefill_weight_mode: 'registry',
          decode_weight_mode: 'registry',
          colocated_weight_mode: 'registry',
          prefill_custom_weight_label: '',
          decode_custom_weight_label: '',
          colocated_custom_weight_label: '',
          prefill_custom_quant: '',
          decode_custom_quant: '',
          colocated_custom_quant: '',
          prefill_image: '', decode_image: '', proxy_image: '', colocated_image: '', memcache_image: '',
          prefill_weight_uri: '', decode_weight_uri: '', colocated_weight_uri: '',
          pd_same_container: true,
          container_configs: {
            prefill: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            decode: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            proxy: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            memcache: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            colocated: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' }
          },
          prefill_docker_args: '',
          decode_docker_args: '',
          proxy_docker_args: '',
          memcache_docker_args: '',
          colocated_docker_args: '',
          deploy_config: '', prefill_node_config: '', decode_node_config: '', proxy_node_config: '', colocated_node_config: '', memcache_node_config: '',
          deploy_env_view: 'items', deploy_env_items: [], deploy_env_preamble: '',
          role_specs: {
            prefill: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.90,
              enable_prefix_cache: true,
              enable_chunked_prefill: true,
              enable_spec_decode: false,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            },
            decode: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.92,
              enable_prefix_cache: false,
              enable_chunked_prefill: false,
              enable_spec_decode: true,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            },
            colocated: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.90,
              enable_prefix_cache: true,
              enable_chunked_prefill: false,
              enable_spec_decode: false,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            }
          },
          preflight_script: '',
          preflight_script_url: '',
          preflight_script_name: '',
          risk_notes: '',
          host_requirements: {
            npu_driver_hdk: '',
            npu_driver_hdk_uri: ''
          },
          verify_attachments: [],
          verify_script_url: '',
          manual_attachments: [],
          manual_doc_url: '',
          verify_script: '',
          extra_files: [],
          external_repo_url: ''
        }
      },

      // Create / Edit model modal
      showModelModal: false,
      modelForm: {
        id: 0, code: '', name: '', family: 'DeepSeek', task_type: 'LLM', arch_type: 'MoE',
        total_params_b: 500, active_params_b: 16, prefill_active_params_b: 8,
        attention_type: 'MLA', max_context_len: 131072, kv_bytes_per_token: 0,
        has_vision_tower: false, has_engram_memory: false, engram_size_gb: 0,
        spec_decode_method: '', tokenizer_mode: 'auto', reasoning_parser: '', tool_call_parser: '',
        architecture_notes: '', variants: [], baseline_count: 0
      }
    };
  },

  computed: {
    registryModelCount() {
      try {
        if (window.ModelRegistryStore) {
          const db = window.ModelRegistryStore.load();
          if (db && Array.isArray(db.models)) return db.models.length;
        }
      } catch (e) {}
      return (this.models || []).length;
    },
    baselineModelOptions() {
      const seen = new Set();
      const opts = [];
      (this.registrySnapshot.models || []).forEach(rm => {
        if (!rm || !rm.name) return;
        const key = rm.name.toLowerCase();
        if (seen.has(key)) return;
        seen.add(key);
        const backend = (this.models || []).find(bm => (bm.name || '').toLowerCase() === key);
        opts.push({ name: rm.name, registryModel: rm, backendModel: backend || null });
      });
      (this.models || []).forEach(bm => {
        if (!bm || !bm.name) return;
        const key = bm.name.toLowerCase();
        if (seen.has(key)) return;
        seen.add(key);
        opts.push({ name: bm.name, registryModel: null, backendModel: bm });
      });
      return opts;
    },
    isNewBlPDDisagg() {
      return this.newBlForm.deploy_mode === 'PD-Disaggregated' || this.newBlForm.deploy_mode === 'PD-Memcache';
    },
    isNewBlMultiNode() {
      return (Number(this.newBlForm && this.newBlForm.node_count) || 1) > 1;
    },
    newBlNodeAllocation() {
      const ts = (this.newBlForm && this.newBlForm.topology_spec) || {};
      const total = Math.max(1, Number(this.newBlForm && this.newBlForm.node_count) || 1);
      if (!this.isNewBlPDDisagg) {
        return { pNodes: 0, dNodes: 0, used: total, total, match: true };
      }
      const pNodes = Math.max(1, Number(ts.p_instances) || 1) * Math.max(1, Number(ts.p_nodes_per_instance) || 1);
      const dNodes = Math.max(1, Number(ts.d_instances) || 1) * Math.max(1, Number(ts.d_nodes_per_instance) || 1);
      const used = pNodes + dNodes;
      return { pNodes, dNodes, used, total, match: used === total };
    },
    isNewBlMemcache() {
      return this.isNewBlPDDisagg && (Number(this.newBlForm.node_count) || 1) > 1 && !!(this.newBlForm.kv_pool_enabled || this.newBlForm.deploy_mode === 'PD-Memcache');
    },
    deployModeShortLabel() {
      if (this.newBlForm.deploy_mode === 'Colocated') return this.isNewBlMemcache ? 'PD混合 + KV池化' : 'PD混合';
      if (this.isNewBlMemcache) return 'PD分离 + KV池化';
      return 'PD分离';
    },
    computedTopologySummary() {
      const ts = (this.newBlForm && this.newBlForm.topology_spec) || {};
      const fmtPar = (tp, dp, pp, ep, pcp) => {
        const parts = [`TP${Math.max(1, Number(tp) || 1)}`, `DP${Math.max(1, Number(dp) || 1)}`];
        if ((Number(pcp) || 1) > 1) parts.push(`PCP${Number(pcp)}`);
        if ((Number(pp) || 1) > 1) parts.push(`PP${Number(pp)}`);
        if ((Number(ep) || 1) > 1) parts.push(`EP${Number(ep)}`);
        return parts.join('/');
      };
      if (this.isNewBlPDDisagg) {
        const pCnt = Math.max(1, Number(ts.p_instances) || 1);
        const dCnt = Math.max(1, Number(ts.d_instances) || 1);
        return `${pCnt}P${dCnt}D (P: ${fmtPar(ts.p_tp, ts.p_dp, ts.p_pp, ts.p_ep, ts.p_pcp)} + D: ${fmtPar(ts.d_tp, ts.d_dp, ts.d_pp, ts.d_ep, 1)})`;
      }
      return `PD混合 (${fmtPar(ts.c_tp, ts.c_dp, ts.c_pp, ts.c_ep, 1)})`;
    },
    newBlDeliverableTabs() {
      const p = (this.newBlForm && this.newBlForm.practice) || {};
      const hasText = (v) => !!(v && String(v).trim());
      if (this.isNewBlPDDisagg) {
        const proxyFilled = p.proxy_mode === 'custom'
          ? true
          : (hasText(p.proxy_node_config) || hasText(p.proxy_docker_args));
        const roleFilled = (r) => {
          const rs = (p.role_specs && p.role_specs[r]) || {};
          return hasText(p[r + '_node_config']) || (rs.start_mode === 'structured' && hasText(rs.engine_args_text));
        };
        const tabs = [
          { key: 'prefill', label: 'Prefill (P)', filled: roleFilled('prefill') },
          { key: 'decode', label: 'Decode (D)', filled: roleFilled('decode') }
        ];
        if (p.proxy_mode !== 'custom') {
          tabs.push({ key: 'proxy', label: 'Proxy', filled: proxyFilled });
        }
        if (this.isNewBlMemcache) {
          tabs.push({ key: 'kv_pool', label: 'KV池化 (Memcache)', filled: hasText(p.memcache_node_config) });
        }
        return tabs;
      }
      const rsCol = (p.role_specs && p.role_specs.colocated) || {};
      const colocatedTabs = [
        { key: 'colocated', label: '推理服务节点', filled: hasText(p.colocated_node_config) || (rsCol.start_mode === 'structured' && hasText(rsCol.engine_args_text)) }
      ];
      if (this.isNewBlMemcache) {
        colocatedTabs.push({ key: 'kv_pool', label: 'KV池化 (Memcache)', filled: hasText(p.memcache_node_config) });
      }
      return colocatedTabs;
    },
    newBlManifestItems() {
      return this.buildNewBlDeliverables();
    },
    newBlSlaStatus() {
      const mTtft = Number(this.newBlForm.ttft_p90_ms) || 0;
      const mTpot = Number(this.newBlForm.tpot_p90_ms) || 0;
      const tTtft = Number(this.newBlForm.target_ttft_ms) || 0;
      const tTpot = Number(this.newBlForm.target_tpot_ms) || 0;
      return {
        hasMeasured: mTtft > 0 || mTpot > 0,
        ttftPass: tTtft > 0 && mTtft > 0 ? mTtft <= tTtft : null,
        tpotPass: tTpot > 0 && mTpot > 0 ? mTpot <= tTpot : null
      };
    },
    validationPassRate() {
      const total = this.stats.validation_count || 0;
      if (!total) return '—';
      const pass = this.stats.validation_pass_count || 0;
      return `${Math.round((pass / total) * 100)}%`;
    },
    baselineKpiStats() {
      const list = (this.allBaselines && this.allBaselines.length) ? this.allBaselines : (this.baselines || []);
      const res = {
        total: list.length,
        pubTotal: 0, pubProd: 0, pubPoc: 0,
        unpubTotal: 0, unpubProd: 0, unpubPoc: 0, unpubDraft: 0
      };
      list.forEach(b => {
        const pub = b.publish_status || (b.maturity === 'Draft' ? 'unpublished' : 'published');
        if (pub === 'published') {
          res.pubTotal += 1;
          if (b.maturity === 'Verified-Prod') res.pubProd += 1;
          else if (b.maturity === 'Verified-Lab') res.pubPoc += 1;
        } else {
          res.unpubTotal += 1;
          if (b.maturity === 'Verified-Prod') res.unpubProd += 1;
          else if (b.maturity === 'Verified-Lab') res.unpubPoc += 1;
          else if (b.maturity === 'Draft') res.unpubDraft += 1;
        }
      });
      return res;
    },
    sortedBaselines() {
      const list = [...(this.baselines || [])];
      if (this.blSortBy === 'ttft_asc') {
        return list.sort((a, b) => (a.ttft_p90_ms || 999999) - (b.ttft_p90_ms || 999999));
      }
      if (this.blSortBy === 'tpot_asc') {
        return list.sort((a, b) => (a.tpot_p90_ms || 999999) - (b.tpot_p90_ms || 999999));
      }
      if (this.blSortBy === 'throughput_desc') {
        return list.sort((a, b) => (b.total_throughput_tps || 0) - (a.total_throughput_tps || 0));
      }
      return list;
    },
    showRecDiagnostics() {
      if (this.recProgress && (this.recProgress.running || this.recProgress.hasError)) return true;
      if (this.recResult && this.recResult.l1_precheck && this.recResult.l1_precheck.overall_status !== 'PASS') return true;
      if (this.recResult && (!this.recResult.candidates || this.recResult.candidates.length === 0)) return true;
      return false;
    },
    compareBaselinesList() {
      const cands = (this.recResult && this.recResult.candidates) || [];
      return cands
        .filter(c => this.selectedRecCompareIds.includes(c.cand_key))
        .map(c => ({
          ...c.baseline,
          cand_key: c.cand_key,
          is_simulated: !!(c.sim_result),
          source_label: c.sim_result ? '基线+仿真寻优' : (c.sim_optimizable ? '可仿真寻优' : '基线库匹配'),
          total_score: c.total_score
        }));
    },
    compareBest() {
      const list = this.compareBaselinesList;
      const posMin = (arr) => {
        const vals = arr.filter(v => v > 0);
        return vals.length ? Math.min(...vals) : 0;
      };
      const posMax = (arr) => {
        const vals = arr.filter(v => v > 0);
        return vals.length ? Math.max(...vals) : 0;
      };
      return {
        ttft: posMin(list.map(b => b.ttft_p90_ms || 0)),
        tpot: posMin(list.map(b => b.tpot_p90_ms || 0)),
        tps: posMax(list.map(b => b.total_throughput_tps || 0)),
        tpsNpu: posMax(list.map(b => b.throughput_per_npu_tps || 0))
      };
    },
    detailPDArtifacts() {
      const b = this.detailBaseline;
      if (!b) return null;
      const mode = String(b.deploy_mode || '').toLowerCase();
      if (!mode.includes('pd-disagg') && !mode.includes('pd-memcache') && !mode.includes('pd分离')) {
        return null;
      }
      const practice = (this.detailBaselineProfile && this.detailBaselineProfile.practice) || {};
      const proxyMode = practice.proxy_mode === 'custom' ? 'custom' : 'bundled';
      return {
        proxy_mode: proxyMode,
        proxy_orchestration_api: practice.proxy_orchestration_api || '',
        proxy_interface_doc_url: practice.proxy_interface_doc_url || '',
        proxy_interface_docs: Array.isArray(practice.proxy_interface_docs) ? practice.proxy_interface_docs : [],
        prefill_image: practice.prefill_image || b.image_uri || '',
        decode_image: practice.decode_image || b.image_uri || '',
        proxy_image: proxyMode === 'bundled' ? (practice.proxy_image || b.image_uri || '') : '',
        prefill_weight_uri: practice.prefill_weight_uri || b.weight_uri || '',
        decode_weight_uri: practice.decode_weight_uri || b.weight_uri || ''
      };
    },
    detailParallelRoles() {
      const pc = (this.detailBaseline && this.detailBaseline.parallel_config) || {};
      const roles = [];
      if (pc.prefill) roles.push({ label: 'Prefill 角色', cfg: pc.prefill });
      if (pc.decode) roles.push({ label: 'Decode 角色', cfg: pc.decode });
      if (pc.colocated) roles.push({ label: 'Colocated 混布角色', cfg: pc.colocated });
      return roles;
    },
    detailBaselineProfile() {
      const raw = this.detailBaseline && this.detailBaseline.profile_json;
      if (!raw) return {};
      if (typeof raw === 'string') {
        try { return JSON.parse(raw); } catch (e) { return {}; }
      }
      return raw;
    },
    isDetailPDDisagg() {
      const m = String((this.detailBaseline && this.detailBaseline.deploy_mode) || '').toLowerCase();
      return m.includes('pd-disagg') || m.includes('pd-memcache') || m.includes('pd分离');
    },
    isDetailMemcache() {
      const m = String((this.detailBaseline && this.detailBaseline.deploy_mode) || '').toLowerCase();
      const pc = (this.detailBaseline && this.detailBaseline.parallel_config) || {};
      return m.includes('memcache') || !!pc.kv_pool_enabled;
    },
    detailPractice() {
      return (this.detailBaselineProfile && this.detailBaselineProfile.practice) || {};
    },
    detailNormEngine() {
      const rawEng = String((this.detailBaseline && this.detailBaseline.engine_name) || 'vLLM').trim();
      if (rawEng === 'vLLM-Ascend' || rawEng === 'vllm-ascend' || rawEng === 'vllm-omni') return 'vLLM';
      if (rawEng === 'SGLang-Ascend' || rawEng === 'sglang-ascend') return 'SGLang';
      return rawEng;
    },
    detailDeliverablesByRole() {
      const g = { prefill: [], decode: [], proxy: [], kv_pool: [], colocated: [], global_config: [], global_verify: [] };
      const list = (this.detailBaseline && this.detailBaseline.deliverables) || [];
      list.forEach(d => {
        if (!d) return;
        const fnLower = String(d.filename || '').toLowerCase();
        if (fnLower.endsWith('_image.txt') || fnLower.endsWith('_weight.txt')) return;
        const k = `${d.category || ''} ${d.filename || ''} ${d.title || ''}`.toLowerCase();
        if (k.includes('prefill') && !k.includes('verify') && !k.includes('smoke')) {
          g.prefill.push(d);
        } else if (k.includes('decode') && !k.includes('verify') && !k.includes('smoke')) {
          g.decode.push(d);
        } else if (k.includes('proxy') && !k.includes('verify') && !k.includes('smoke')) {
          g.proxy.push(d);
        } else if ((k.includes('memcache') || k.includes('kv_pool') || k.includes('kv池')) && !k.includes('verify') && !k.includes('smoke')) {
          g.kv_pool.push(d);
        } else if (k.includes('smoke') || k.includes('verify') || k.includes('benchmark') || k.includes('压测') || k.includes('验收') || k.includes('烟测')) {
          g.global_verify.push(d);
        } else if (k.includes('env') || k.includes('container') || k.includes('patch') || k.includes('cluster') || k.includes('runbook') || k.includes('deploy_config') || k.includes('preflight') || k.includes('容器') || k.includes('环境')) {
          g.global_config.push(d);
        } else if (!this.isDetailPDDisagg) {
          g.colocated.push(d);
        } else {
          g.global_config.push(d);
        }
      });
      return g;
    },
    detailPreflightDeliverables() {
      const g = this.detailDeliverablesByRole;
      return (g.global_config || []).filter(d => {
        const k = `${d.filename || ''} ${d.title || ''}`.toLowerCase();
        return k.includes('preflight') || k.includes('预检');
      });
    },
    detailClusterEnvDeliverables() {
      const g = this.detailDeliverablesByRole;
      return (g.global_config || []).filter(d => {
        const k = `${d.filename || ''} ${d.title || ''}`.toLowerCase();
        return !k.includes('preflight') && !k.includes('预检');
      });
    },
    detailIsPDSameArtifacts() {
      if (!this.isDetailPDDisagg) return false;
      const pImg = (this.detailPDArtifacts && this.detailPDArtifacts.prefill_image) || this.detailPractice.prefill_image || this.detailBaseline.image_uri || '';
      const dImg = (this.detailPDArtifacts && this.detailPDArtifacts.decode_image) || this.detailPractice.decode_image || this.detailBaseline.image_uri || '';
      const pW = (this.detailPDArtifacts && this.detailPDArtifacts.prefill_weight_uri) || this.detailPractice.prefill_weight_uri || this.detailBaseline.weight_uri || '';
      const dW = (this.detailPDArtifacts && this.detailPDArtifacts.decode_weight_uri) || this.detailPractice.decode_weight_uri || this.detailBaseline.weight_uri || '';
      return pImg === dImg && pW === dW;
    },
    activeContainerRoleList() {
      const p = (this.newBlForm && this.newBlForm.practice) || {};
      const list = [];
      if (this.isNewBlPDDisagg) {
        if (p.pd_same_container !== false) {
          list.push({ key: 'prefill', label: 'P / D 共用容器' });
        } else {
          list.push({ key: 'prefill', label: 'Prefill (P)' });
          list.push({ key: 'decode', label: 'Decode (D)' });
        }
        if (p.proxy_mode !== 'custom') {
          list.push({ key: 'proxy', label: 'Proxy' });
        }
      } else {
        list.push({ key: 'colocated', label: '推理容器' });
      }
      if (this.isNewBlMemcache) {
        list.push({ key: 'memcache', label: 'KV池化' });
      }
      return list;
    },
    currentContainerRole() {
      const list = this.activeContainerRoleList;
      if (!list.length) return this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      if (list.some(item => item.key === this.activeContainerTab)) {
        return this.activeContainerTab;
      }
      return list[0].key;
    },
    detailRoleTabs() {
      if (!this.detailBaseline) return [];
      const g = this.detailDeliverablesByRole;
      const p = this.detailPractice;
      if (this.isDetailPDDisagg) {
        const tabs = [
          { key: 'prefill', label: 'Prefill (P)', filled: !!(p.prefill_docker_args || g.prefill.length) },
          { key: 'decode', label: 'Decode (D)', filled: !!(p.decode_docker_args || g.decode.length) },
          { key: 'proxy', label: 'Proxy', filled: p.proxy_mode === 'custom' ? true : !!(p.proxy_docker_args || g.proxy.length) }
        ];
        if (this.isDetailMemcache) {
          tabs.push({ key: 'kv_pool', label: 'KV池化 (Memcache)', filled: !!(p.kv_pool_docker_args || g.kv_pool.length > 0) });
        }
        return tabs;
      }
      const detailColocatedTabs = [
        { key: 'colocated', label: '推理服务节点', filled: !!(p.colocated_docker_args || g.colocated.length) }
      ];
      if (this.isDetailMemcache) {
        detailColocatedTabs.push({ key: 'kv_pool', label: 'KV池化 (Memcache)', filled: !!(p.kv_pool_docker_args || g.kv_pool.length > 0) });
      }
      return detailColocatedTabs;
    },
    selectedBaselineModelArtifacts() {
      const selName = (this.newBlForm.model_name || '').toLowerCase();
      if (!selName) return [];
      const opt = this.baselineModelOptions.find(o => o.name.toLowerCase() === selName);
      if (!opt) return [];

      // 1. Prefer Weight Artifacts created in Model Registry
      if (opt.registryModel) {
        const regArts = (this.registrySnapshot.artifacts || [])
          .filter(a => a.modelId === opt.registryModel.id)
          .sort((a, b) => (b.releaseDate || b.createdAt || '').localeCompare(a.releaseDate || a.createdAt || ''));
        if (regArts.length > 0) {
          return regArts.map(a => {
            const verPart = (a.versionTag && !(a.name || '').includes(a.versionTag)) ? ` (${a.versionTag})` : '';
            const quantPart = a.quantizationMethod && a.quantizationMethod !== 'None'
              ? `${a.weightDtype}/${a.quantizationMethod}`
              : (a.weightDtype || 'FP8');
            return {
              key: a.id,
              label: a.name,
              model_variant: a.name,
              quantization: quantPart,
              weight_uri: a.artifactUri || ''
            };
          });
        }
      }

      // 2. Fallback to backend model variants if no registry artifacts exist
      if (opt.backendModel && Array.isArray(opt.backendModel.variants)) {
        return opt.backendModel.variants.map((v, idx) => ({
          key: `backend-${idx}-${v.name}`,
          label: v.name,
          model_variant: v.name,
          quantization: v.quant_format || 'FP8',
          weight_uri: v.internal_mirror_url || v.archive_url || ''
        }));
      }
      return [];
    },
    selectedRecCard() {
      return (this.hardwareList || []).find(h => h.id === this.recForm.card_id) ||
        (this.hardwareList || []).find(h => h.chip_model === this.recForm.chip_model) || null;
    },
    newBlHardwareSummary() {
      const card = (this.hardwareList || []).find(h => h.id === this.newBlForm.card_id);
      if (!card) return '-';
      const total = this.newBlForm.total_npus || 0;
      const hbmPerCard = card.hbm_capacity_gb || card.hbm_per_npu_gb || 0;
      const totalHBM = hbmPerCard * total;
      return `${card.chip_model} · ${total}卡 · 总HBM ${totalHBM}GB`;
    },
    viewMeta() {
      const map = {
        models: { title: '模型档案库', sub: '' },
        hardware: { title: '设备档案库', sub: '' },
        baselines: { title: '模型场景基线库', sub: '沉淀已验证的商用/实验场景基线、交付形态拓扑与实测 SLA 指标' },
        sizing: { title: '硬件选型评估', sub: '基于模型、负载与 SLA 要求，多任务并行调用 msModeling 评估最优同构/异构硬件组合' },
        recommend: { title: '场景配方寻优', sub: '输入目标模型、昇腾设备与 SLA 要求，自动匹配已发布基线并生成可执行部署配方' }
      };
      return map[this.activeView] || map.models;
    },
    filteredSizingHardwareList() {
      const q = String(this.sizingHwSearch || '').trim().toLowerCase();
      const list = this.hardwareList || [];
      if (!q) return list;
      return list.filter(h =>
        String(h.card_name || '').toLowerCase().includes(q) ||
        String(h.chip_model || '').toLowerCase().includes(q) ||
        String(h.sim_hardware_name || '').toLowerCase().includes(q)
      );
    },
    selectedSizingCards() {
      const ids = new Set(this.sizingForm.candidate_card_ids || []);
      return (this.hardwareList || []).filter(h => ids.has(h.id));
    },
    supportedSizingCardCount() {
      return (this.hardwareList || []).filter(h => h.has_operator_profile).length;
    },
    currentRecipeSection() {
      if (!this.activeRecipe || !this.activeRecipe.sections) return null;
      return this.activeRecipe.sections.find(s => s.key === this.activeRecipeTab) || this.activeRecipe.sections[0];
    },
    activeRecipeYAMLText() {
      const r = this.activeRecipe;
      if (!r) return '';
      if (String(r.recipe_yaml || '').trim()) {
        return String(r.recipe_yaml).trim();
      }
      const header = '# AscendRecipe Declarative Deployment Recipe (ascendrecipe.io/v2)\n' +
        '# Host-independent single source of truth; customize runtime IPs/NIC/ports/paths in config/cluster.env only.\n';
      if (r.recipe_v2 && typeof r.recipe_v2 === 'object') {
        return header + this.toYAMLText(r.recipe_v2, 0);
      }
      const fallback = {
        api_version: 'ascendrecipe.io/v2',
        metadata: {
          recipe_id: r.recipe_id || '',
          generated_at: r.generated_at || '',
          source_baseline_code: r.source_baseline_code || ''
        },
        target: {
          model_name: r.model_name || '',
          model_variant: r.model_variant || '',
          hardware: r.target_hardware || '',
          deploy_mode: r.deploy_mode || '',
          proxy_mode: r.proxy_mode || '',
          topology_summary: r.topology_summary || ''
        },
        artifacts: {
          image_uri: r.image_uri || '',
          weight_uri: r.weight_uri || '',
          quantization: r.quantization || '',
          kv_cache_dtype: r.kv_cache_dtype || ''
        },
        deploy_context: r.deploy_context || {},
        sections: (r.sections || []).map(s => ({
          key: s.key || '',
          title: s.title || '',
          filename: s.filename || '',
          content: s.content || ''
        }))
      };
      return header + this.toYAMLText(fallback, 0);
    },
    isActiveRecipePDDisagg() {
      const m = String((this.activeRecipe && this.activeRecipe.deploy_mode) || '').toLowerCase();
      return m.includes('pd-disagg') || m.includes('pd-memcache') || m.includes('pd分离');
    },
    isActiveRecipeMemcache() {
      const m = String((this.activeRecipe && this.activeRecipe.deploy_mode) || '').toLowerCase();
      return m.includes('memcache');
    },
    activeRecipeGroupedSections() {
      const g = { prefill: [], decode: [], proxy: [], kv_pool: [], colocated: [], global_config: [], global_verify: [] };
      const secs = (this.activeRecipe && this.activeRecipe.sections) || [];
      secs.forEach(sec => {
        if (!sec || sec.key === 'advisory_md') return;
        const k = `${sec.key || ''} ${sec.filename || ''} ${sec.title || ''}`.toLowerCase();
        if (k.includes('prefill') && !k.includes('verify') && !k.includes('smoke')) {
          g.prefill.push(sec);
        } else if (k.includes('decode') && !k.includes('verify') && !k.includes('smoke')) {
          g.decode.push(sec);
        } else if (k.includes('proxy') && !k.includes('verify') && !k.includes('smoke')) {
          g.proxy.push(sec);
        } else if ((k.includes('memcache') || k.includes('kv_pool') || k.includes('kv池')) && !k.includes('verify') && !k.includes('smoke')) {
          g.kv_pool.push(sec);
        } else if (k.includes('smoke') || k.includes('verify') || k.includes('benchmark') || k.includes('压测') || k.includes('验收') || k.includes('烟测')) {
          g.global_verify.push(sec);
        } else if (k.includes('env') || k.includes('container') || k.includes('patch') || k.includes('cluster') || k.includes('runbook') || k.includes('deploy_config') || k.includes('容器') || k.includes('环境')) {
          g.global_config.push(sec);
        } else if (!this.isActiveRecipePDDisagg) {
          g.colocated.push(sec);
        } else {
          g.global_config.push(sec);
        }
      });
      return g;
    },
    simAdjustDiffs() {
      return (this.simAppliedRecipe && Array.isArray(this.simAppliedRecipe.sim_diffs)) ? this.simAppliedRecipe.sim_diffs : [];
    },
    activeRecipeClusterEnvSections() {
      const g = this.activeRecipeGroupedSections;
      return (g.global_config || []).filter(sec => {
        const k = `${sec.filename || ''} ${sec.title || ''} ${sec.key || ''}`.toLowerCase();
        return !k.includes('preflight') && !k.includes('预检');
      });
    },
    activeRecipePreflightSections() {
      const g = this.activeRecipeGroupedSections;
      return (g.global_config || []).filter(sec => {
        const k = `${sec.filename || ''} ${sec.title || ''} ${sec.key || ''}`.toLowerCase();
        return k.includes('preflight') || k.includes('预检');
      });
    },
    activeRecipeLatencyText() {
      const r = this.activeRecipe;
      if (!r) return '—';
      const v2 = r.recipe_v2 || {};
      const bt = (v2.metadata && v2.metadata.business_type) || 'text_gen';
      const sla = (v2.target && v2.target.sla_expected) || {};
      if (bt === 'image_gen' || bt === 'video_gen') {
        return sla.e2e_latency_s ? `E2E ${sla.e2e_latency_s}s` : '—';
      }
      if (bt === 'audio_interactive') {
        const parts = [];
        if (sla.ttfa_ms) parts.push(`TTFA ${sla.ttfa_ms}ms`);
        if (sla.rtf) parts.push(`RTF ${sla.rtf}`);
        return parts.length ? parts.join(' · ') : '—';
      }
      return `TTFT ${r.expected_ttft_ms}ms · TPOT ${r.expected_tpot_ms}ms`;
    },
    activeRecipeThroughputText() {
      const r = this.activeRecipe;
      if (!r) return '—';
      const v2 = r.recipe_v2 || {};
      const bt = (v2.metadata && v2.metadata.business_type) || 'text_gen';
      const sla = (v2.target && v2.target.sla_expected) || {};
      if (bt === 'image_gen') {
        return sla.images_per_min ? `${sla.images_per_min} 张/分钟` : (sla.qps ? `${sla.qps} QPS` : '—');
      }
      if (bt === 'video_gen') {
        return sla.videos_per_min ? `${sla.videos_per_min} 条/分钟` : (sla.qps ? `${sla.qps} QPS` : '—');
      }
      if (bt === 'audio_interactive') {
        return sla.qps ? `${sla.qps} QPS` : '—';
      }
      return r.expected_throughput_tps ? `${Number(r.expected_throughput_tps).toFixed(0)} tok/s` : '—';
    },
    activeRecipeRoleTabs() {
      if (!this.activeRecipe) return [];
      const g = this.activeRecipeGroupedSections;
      const hostFilled = !!(this.activeRecipe.preflight_script_url || this.activeRecipeClusterEnvSections.length || this.activeRecipePreflightSections.length);
      const verifyFilled = !!(this.activeRecipe.manual_doc_url || this.activeRecipe.verify_script_url || (this.activeRecipe.verify_attachments || []).length || (this.activeRecipe.manual_attachments || []).length);
      if (this.isActiveRecipePDDisagg) {
        const pd = this.activeRecipe.pd_artifacts || {};
        const tabs = [
          { key: 'prefill', label: 'Prefill (P)', filled: !!(pd.prefill_image || pd.prefill_weight_uri || g.prefill.length) },
          { key: 'decode', label: 'Decode (D)', filled: !!(pd.decode_image || pd.decode_weight_uri || g.decode.length) }
        ];
        if (this.activeRecipe.proxy_mode !== 'custom' && pd.proxy_mode !== 'custom') {
          tabs.push({ key: 'proxy', label: 'Proxy', filled: !!(pd.proxy_image || g.proxy.length) });
        }
        if (this.isActiveRecipeMemcache) {
          tabs.push({ key: 'kv_pool', label: 'KV池化 (Memcache)', filled: g.kv_pool.length > 0 });
        }
        tabs.push({ key: 'host_env', label: '宿主机与集群配置', filled: hostFilled });
        tabs.push({ key: 'verify_docs', label: '验收测试与手册', filled: verifyFilled });
        return tabs;
      }
      return [
        { key: 'colocated', label: '推理服务节点', filled: !!(this.activeRecipe.image_uri || g.colocated.length) },
        { key: 'host_env', label: '宿主机与集群配置', filled: hostFilled },
        { key: 'verify_docs', label: '验收测试与手册', filled: verifyFilled }
      ];
    },
    modelFamilies() {
      const set = new Set();
      this.models.forEach(m => { if (m.family) set.add(m.family); });
      return Array.from(set).sort();
    },
    filteredModels() {
      const kw = (this.modelFilter.keyword || '').trim().toLowerCase();
      return this.models.filter(m => {
        if (this.modelFilter.family && m.family !== this.modelFilter.family) return false;
        if (this.modelFilter.arch_type && !(m.arch_type || '').toLowerCase().includes(this.modelFilter.arch_type.toLowerCase())) return false;
        if (this.modelFilter.task_type && m.task_type !== this.modelFilter.task_type) return false;
        if (kw) {
          const hay = `${m.name} ${m.code} ${m.repo_id} ${m.family}`.toLowerCase();
          if (!hay.includes(kw)) return false;
        }
        return true;
      });
    },
    modelSummary() {
      const totalModels = this.models.length;
      const families = this.modelFamilies;
      let totalVariants = 0, moeCount = 0, denseCount = 0, visionCount = 0, totalBaselines = 0;
      this.models.forEach(m => {
        totalVariants += (m.variants || []).length;
        if ((m.arch_type || '').toLowerCase().includes('moe')) moeCount++; else denseCount++;
        if (m.has_vision_tower) visionCount++;
        totalBaselines += (m.baseline_count || 0);
      });
      return {
        totalModels,
        familyCount: families.length,
        familiesText: families.join(' / ') || '-',
        totalVariants,
        moeCount,
        denseCount,
        visionCount,
        totalBaselines,
        avgBaselines: totalModels ? (totalBaselines / totalModels).toFixed(1) : '0.0'
      };
    },
    filteredHardware() {
      return this.hardwareList.filter(h => {
        if (this.hwFilter.series && h.chip_series !== this.hwFilter.series) return false;
        if (this.hwFilter.fp8 === 'native' && !h.fp8_native) return false;
        if (this.hwFilter.fp8 === 'quant' && h.fp8_native) return false;
        return true;
      });
    },
    msmodelingStatusLabel() {
      if (!this.msmodelingStatus) return 'msModeling 检测中';
      if (this.msmodelingStatus.msmodeling_available) {
        if (this.msmodelingStatus.msmodeling_mode === 'mock') return '⚡ msModeling 快速模拟';
        if (this.msmodelingStatus.msmodeling_mode === 'http') return '● msModeling HTTP 已连接';
        return '● msModeling CLI 已就绪';
      }
      return '○ msModeling 未连接';
    },
    msmodelingStatusTooltip() {
      if (!this.msmodelingStatus) return '';
      if (this.msmodelingStatus.msmodeling_mode === 'mock') return '服务端已启用快速模拟模式 (MODBASELIB_MSMODELING_MODE=mock)';
      if (this.msmodelingStatus.msmodeling_mode === 'http') return '已连接: ' + (this.msmodelingStatus.msmodeling_url || 'http://127.0.0.1:8000');
      if (this.msmodelingStatus.msmodeling_mode === 'cli') return 'CLI: ' + (this.msmodelingStatus.msmodeling_bin || 'msmodeling');
      return this.msmodelingStatus.msmodeling_error || '请确认 msModeling 后端已启动，或配置 MODBASELIB_MSMODELING_URL / MODBASELIB_MSMODELING_BIN';
    }
  },

  async mounted() {
    if (window.ModelRegistryStore) {
      this.registrySnapshot = window.ModelRegistryStore.load();
    }
    this._sizingHwClickOutside = (e) => {
      if (this.sizingHwDropdownOpen && !(e.target && e.target.closest && e.target.closest('.sizing-hw-multiselect'))) {
        this.sizingHwDropdownOpen = false;
      }
    };
    document.addEventListener('click', this._sizingHwClickOutside);
    await this.refreshAll();
    this.fetchMSModelingHealth();
  },
  beforeUnmount() {
    if (this._sizingHwClickOutside) {
      document.removeEventListener('click', this._sizingHwClickOutside);
    }
    this.stopSizingPolling();
  },

  methods: {
    showToast(msg, durationMs = 2800) {
      this.toastMsg = msg;
      setTimeout(() => { if (this.toastMsg === msg) this.toastMsg = ''; }, durationMs);
    },

    async apiFetch(url, opts = {}) {
      const res = await fetch(url, {
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) },
        ...opts
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({ error: res.statusText }));
        throw new Error(err.error || res.statusText);
      }
      return res.json();
    },

    async refreshAll() {
      const [stats, hw, models, baselines] = await Promise.all([
        this.apiFetch('/api/v1/dashboard/stats'),
        this.apiFetch('/api/v1/cards'),
        this.apiFetch('/api/v1/models'),
        this.apiFetch('/api/v1/baselines')
      ]);
      this.stats = stats;
      this.hardwareList = hw;
      this.models = models;
      this.baselines = baselines;
      this.allBaselines = baselines;
      if (this.hardwareList && this.hardwareList.length) {
        const exists = this.hardwareList.some(h => h.id === this.recForm.card_id);
        if (!exists) {
          const match = this.hardwareList.find(h => h.chip_model === this.recForm.chip_model) || this.hardwareList[0];
          this.recForm.card_id = match.id;
          this.recForm.chip_model = match.chip_model;
        }
        if (!this.sizingForm.candidate_card_ids || !this.sizingForm.candidate_card_ids.length) {
          this.sizingForm.candidate_card_ids = this.hardwareList.filter(h => h.has_operator_profile).map(h => h.id);
        }
      }
    },

    stopSizingPolling() {
      if (this.sizingPollTimer) {
        clearInterval(this.sizingPollTimer);
        this.sizingPollTimer = null;
      }
    },
    sizingStageLabel(stage) {
      if (stage === 'disagg_prefill') return 'Prefill';
      if (stage === 'disagg_decode') return 'Decode';
      return '混部';
    },
    sizingTaskStatusLabel(st) {
      const m = {
        pruned: '已剪枝',
        pending: '待执行',
        running: '仿真中',
        succeeded: '已完成',
        no_feasible: '无可行解',
        failed: '失败',
        cancelled: '已取消'
      };
      return m[st] || st;
    },
    sizingTaskBadgeClass(st) {
      if (st === 'succeeded') return 'badge-green';
      if (st === 'running' || st === 'pending') return 'badge-blue';
      if (st === 'failed' || st === 'no_feasible') return 'badge-red';
      return 'badge-gray';
    },
    toggleSizingCard(cardId) {
      const arr = Array.isArray(this.sizingForm.candidate_card_ids) ? [...this.sizingForm.candidate_card_ids] : [];
      const idx = arr.indexOf(cardId);
      if (idx >= 0) {
        arr.splice(idx, 1);
      } else {
        arr.push(cardId);
      }
      this.sizingForm.candidate_card_ids = arr;
    },
    selectAllSizingCards() {
      this.sizingForm.candidate_card_ids = (this.hardwareList || []).filter(h => h.has_operator_profile).map(h => h.id);
    },
    clearSizingCards() {
      this.sizingForm.candidate_card_ids = [];
    },
    sizingTaskProgressPct(tk) {
      if (!tk) return 0;
      if (typeof tk.progress === 'number' && !Number.isNaN(tk.progress)) {
        return Math.max(0, Math.min(100, Math.round(tk.progress * 100)));
      }
      if (['succeeded', 'no_feasible', 'failed', 'pruned'].includes(tk.status)) return 100;
      return 0;
    },
    async runHardwareSizing() {
      this.stopSizingPolling();
      if (!String(this.sizingForm.model_query || '').trim()) {
        this.showToast('请输入或选择目标模型');
        return;
      }
      if (!this.sizingForm.candidate_card_ids || !this.sizingForm.candidate_card_ids.length) {
        this.showToast('请至少选择一款候选昇腾设备');
        return;
      }
      this.sizingLoading = true;
      this.sizingDetailRec = null;
      this.sizingTasksExpanded = true;
      this.sizingHwDropdownOpen = false;
      const payload = {
        model_query: String(this.sizingForm.model_query || '').trim(),
        candidate_card_ids: this.sizingForm.candidate_card_ids,
        input_len: Math.max(128, Number(this.sizingForm.input_len) || 8192),
        output_len: Math.max(64, Number(this.sizingForm.output_len) || 1024),
        target_ttft_ms: Math.max(1, Number(this.sizingForm.target_ttft_ms) || 150),
        target_tpot_ms: Math.max(0.5, Number(this.sizingForm.target_tpot_ms) || 10),
        target_qps: Math.max(0, Number(this.sizingForm.target_qps) || 0),
        prefix_cache_hit_ratio: Math.max(0, Math.min(0.99, Number(this.sizingForm.prefix_cache_hit_ratio) || 0)),
        quantize_linear: (this.sizingForm.quantize_linear || '').trim(),
        quantize_attention: (this.sizingForm.quantize_attention || '').trim(),
        speculative_method: (this.sizingForm.speculative_method || '').trim(),
        num_speculative_tokens: Math.max(0, Number(this.sizingForm.num_speculative_tokens) || 0),
        allow_pd_disagg: !!this.sizingForm.allow_pd_disagg,
        allow_heterogeneous_pd: !!this.sizingForm.allow_heterogeneous_pd,
        sort_preference: this.sizingForm.sort_preference || 'min_cards',
        max_concurrency: Math.max(1, Math.min(6, Number(this.sizingForm.max_concurrency) || 4)),
        fast_mode: !!this.sizingForm.fast_mode
      };
      try {
        const job = await this.apiFetch('/api/v1/sizing/jobs', {
          method: 'POST',
          body: JSON.stringify(payload)
        });
        this.sizingJob = job;
        this.sizingPollTimer = setInterval(async () => {
          if (!this.sizingJob || !this.sizingJob.job_id) {
            this.stopSizingPolling();
            return;
          }
          try {
            const st = await this.apiFetch('/api/v1/sizing/jobs/' + encodeURIComponent(this.sizingJob.job_id));
            this.sizingJob = st;
            if (st.status === 'succeeded' || st.status === 'failed' || st.status === 'cancelled') {
              this.stopSizingPolling();
              this.sizingLoading = false;
              if (st.status === 'succeeded') {
                const count = (st.recommendations || []).length;
                this.showToast(count > 0 ? `已完成硬件选型评估，产出 ${count} 套推荐方案` : '评估完成，当前约束下未找到可行方案');
              } else if (st.status === 'failed') {
                this.showToast('硬件选型失败: ' + (st.error || '请查看任务明细'));
              }
            }
          } catch (pollErr) {
            this.stopSizingPolling();
            this.sizingLoading = false;
            this.sizingJob = { ...(this.sizingJob || {}), status: 'failed', error: pollErr.message };
          }
        }, this.sizingForm.fast_mode ? 400 : 1200);
      } catch (e) {
        this.sizingLoading = false;
        this.sizingJob = { status: 'failed', progress_text: '硬件选型启动失败', error: e.message, tasks: [] };
        this.showToast('启动选型失败: ' + e.message);
      }
    },
    async cancelSizingJob() {
      if (!this.sizingJob || !this.sizingJob.job_id) return;
      this.stopSizingPolling();
      try {
        const res = await this.apiFetch('/api/v1/sizing/jobs/' + encodeURIComponent(this.sizingJob.job_id) + '/cancel', {
          method: 'POST'
        });
        this.sizingJob = res;
        this.showToast('已请求取消硬件选型任务');
      } catch (e) {
        this.showToast('取消失败: ' + e.message);
      } finally {
        this.sizingLoading = false;
      }
    },
    applySizingToRecommend(rec) {
      if (!rec) return;
      this.recForm.model_query = this.sizingForm.model_query;
      this.recForm.business_type = 'text_gen';
      this.recForm.input_len = Number(this.sizingForm.input_len) || 8192;
      this.recForm.output_len = Number(this.sizingForm.output_len) || 1024;
      this.recForm.target_ttft_ms = Number(this.sizingForm.target_ttft_ms) || 150;
      this.recForm.target_tpot_ms = Number(this.sizingForm.target_tpot_ms) || 10;
      this.recForm.target_qps = Number(this.sizingForm.target_qps) || 0;
      this.recForm.prefix_cache_hit_ratio = Number(this.sizingForm.prefix_cache_hit_ratio) || 0;
      this.recForm.fast_mode = !!this.sizingForm.fast_mode;
      const targetCardId = rec.mode === 'aggregation' ? rec.card_id : (rec.decode_card_id || rec.prefill_card_id || rec.card_id);
      const card = (this.hardwareList || []).find(h => h.id === targetCardId);
      if (card) {
        this.recForm.card_id = card.id;
        this.recForm.chip_model = card.chip_model;
      }
      const total = Math.max(1, Number(rec.total_devices) || 8);
      const perNode = total >= 8 && total % 8 === 0 ? 8 : total;
      this.recForm.node_count = Math.max(1, Math.ceil(total / perNode));
      this.recForm.cards_per_node = perNode;
      this.recForm.total_npus = this.recForm.node_count * perNode;
      this.activeView = 'recommend';
      this.$nextTick(() => {
        this.runRecommend();
      });
      this.showToast(`已将「${rec.tag}」选型带入配方寻优`);
    },

    openHardwareCreate() {
      this.activeView = 'hardware';
      this.hwCreateToken += 1;
    },

    deployFormLabel(b) {
      const form = (b && b.deploy_hardware_config && b.deploy_hardware_config.deploy_form) || 'node';
      if (form === 'card') return '单卡交付';
      if (form === 'superpod') return '超节点';
      return '标准节点';
    },

    cardInterconnectLabel(card) {
      if (!card) return 'PCIe';
      const proto = card.interconnect_protocol || 'PCIe';
      const bw = Number(card.interconnect_bandwidth_gbs) || 0;
      return bw > 0 ? `${proto} ${bw}GB/s` : proto;
    },

    onRecCardChange() {
      const card = (this.hardwareList || []).find(h => h.id === this.recForm.card_id) ||
        (this.hardwareList || []).find(h => h.chip_model === this.recForm.chip_model);
      if (card) {
        this.recForm.card_id = card.id;
        this.recForm.chip_model = card.chip_model;
        this.recForm.interconnect_type = this.cardInterconnectLabel(card);
        const ff = String(card.form_factor || '');
        if (ff.includes('PCIe')) {
          this.recForm.deploy_form = 'card';
        } else if (ff.includes('超节点')) {
          this.recForm.deploy_form = 'superpod';
        } else {
          this.recForm.deploy_form = 'node';
        }
      }
    },

    onRecScaleChange() {
      const nodes = Math.max(1, Number(this.recForm.node_count) || 1);
      const cpn = Math.max(1, Number(this.recForm.cards_per_node) || 1);
      this.recForm.node_count = nodes;
      this.recForm.cards_per_node = cpn;
      this.recForm.total_npus = nodes * cpn;
    },

    onRecDeployFormChange() {
      const form = this.recForm.deploy_form;
      if (form === 'card') {
        this.recForm.node_count = 1;
        this.recForm.total_npus = Math.min(this.recForm.total_npus || 2, 4);
        this.recForm.interconnect_type = 'PCIe';
        this.recForm.inter_node_network = '无';
      } else if (form === 'superpod') {
        this.recForm.node_count = Math.max(this.recForm.node_count || 2, 2);
        this.recForm.total_npus = Math.max(this.recForm.total_npus || 64, 16);
        this.recForm.interconnect_type = 'UB / HCCS 全互联';
        this.recForm.inter_node_network = 'UB SuperPoD';
      } else {
        this.recForm.interconnect_type = 'HCCS / PCIe';
        this.recForm.inter_node_network = 'RoCE v2 400G';
      }
    },

    jumpRecommendByChip(chipModel, cardId) {
      if (chipModel) {
        this.recForm.chip_model = chipModel;
        const hw = (this.hardwareList || []).find(h => (cardId && h.id === cardId) || h.chip_model === chipModel);
        if (hw) {
          this.recForm.card_id = hw.id;
          this.recForm.interconnect_type = this.cardInterconnectLabel(hw);
        }
      }
      this.activeView = 'recommend';
      this.runRecommend();
    },

    async loadBaselines() {
      const p = new URLSearchParams();
      Object.entries(this.blFilter).forEach(([k, v]) => { if (v) p.set(k, v); });
      this.baselines = await this.apiFetch('/api/v1/baselines?' + p.toString());
    },

    resetBaselineFilters() {
      this.blFilter = { keyword: '', model_id: '', chip_model: '', maturity: '', publish_status: '', reuse_scope: '', customer_name: '' };
      this.blSortBy = 'updated';
      this.loadBaselines();
    },

    applyPreset(key) {
      if (key === 'dsv41_950pr') {
        Object.assign(this.recForm, {
          model_query: 'DeepSeek-V4.1-Flash', chip_model: 'Ascend 950PR',
          node_count: 2, cards_per_node: 8, total_npus: 16, input_len: 16384, output_len: 1024,
          concurrency: 64, target_ttft_ms: 150, target_tpot_ms: 10, engine_name: '', deploy_mode: '', quantization: ''
        });
      } else if (key === 'dsv41_910c') {
        Object.assign(this.recForm, {
          model_query: 'DeepSeek-V4.1-Flash', chip_model: 'Ascend 910C',
          node_count: 2, cards_per_node: 16, total_npus: 32, input_len: 16384, output_len: 1024,
          concurrency: 128, target_ttft_ms: 250, target_tpot_ms: 15, engine_name: 'vLLM', deploy_mode: 'PD-Disaggregated', quantization: 'W4A8'
        });
      } else if (key === 'qwen3_950pr') {
        Object.assign(this.recForm, {
          model_query: 'Qwen3-235B-A22B', chip_model: 'Ascend 950PR',
          node_count: 1, cards_per_node: 8, total_npus: 8, input_len: 16384, output_len: 1024,
          concurrency: 32, target_ttft_ms: 130, target_tpot_ms: 10, engine_name: '', deploy_mode: '', quantization: ''
        });
      } else if (key === 'qwen32_910b') {
        Object.assign(this.recForm, {
          model_query: 'Qwen3-32B', chip_model: 'Ascend 910B2',
          node_count: 1, cards_per_node: 4, total_npus: 4, input_len: 4096, output_len: 1024,
          concurrency: 64, target_ttft_ms: 100, target_tpot_ms: 10, engine_name: 'MindIE', deploy_mode: '', quantization: ''
        });
      }
      this.onRecCardChange();
      this.runRecommend();
    },

    async fetchMSModelingHealth() {
      try {
        this.msmodelingStatus = await this.apiFetch('/api/v1/health');
        if (!this.msmodelingStatus.msmodeling_available || this.msmodelingStatus.msmodeling_mode === 'mock') {
          this.recForm.fast_mode = true;
        }
      } catch (e) {
        this.msmodelingStatus = { msmodeling_available: false, msmodeling_mode: 'unavailable', msmodeling_error: e.message };
        this.recForm.fast_mode = true;
      }
    },

    simJobStatusLabel(status) {
      if (status === 'pending') return '排队中';
      if (status === 'running') return '仿真寻优中';
      if (status === 'succeeded') return '已完成';
      if (status === 'cancelled') return '已取消';
      return '失败';
    },

    simModeLabel(mode) {
      if (mode === 'pd_ratio') return 'PD分离配比';
      if (mode === 'disagg_prefill') return 'Prefill单阶段';
      if (mode === 'disagg_decode') return 'Decode单阶段';
      return 'PD混部';
    },

    simBackendLabel(backendMode) {
      if (backendMode === 'mock') return 'msModeling 快速模拟';
      if (backendMode === 'http') return 'msModeling HTTP';
      if (backendMode === 'cli') return 'msModeling CLI';
      return 'msModeling';
    },

    formatSimInputParams(params, coreOnly = false) {
      if (!params || typeof params !== 'object') return [];
      const internalKeys = new Set([
        'dump-original-results',
        'jobs',
        'log-level',
        'performance-model'
      ]);
      const extraInternalWhenCore = new Set([
        'speculative-method',
        'num-speculative-tokens'
      ]);
      const order = [
        'model-id',
        'device',
        'num-devices',
        'input-length',
        'output-length',
        'ttft-limits',
        'tpot-limits',
        'target-qps',
        'prefix-cache-hit-rate',
        'quantize-linear-action',
        'quantize-attention-action',
        'enable-optimize-prefill-decode-ratio',
        'prefill-devices-per-instance',
        'decode-devices-per-instance',
        'prefill-only',
        'decode-only',
        'enable-kv-cache-offload',
        'enable-decode-kv-offload',
        'enable-prefill-kv-offload',
        'compile',
        'speculative-method',
        'num-speculative-tokens'
      ];
      const meta = {
        'model-id': { label: '仿真模型' },
        'device': { label: '设备画像' },
        'num-devices': { label: '总卡数', fmt: v => `${v} 卡` },
        'input-length': { label: '输入长度', fmt: v => `${v} tokens` },
        'output-length': { label: '输出长度', fmt: v => `${v} tokens` },
        'ttft-limits': { label: 'TTFT 上限', fmt: v => `${v} ms` },
        'tpot-limits': { label: 'TPOT 上限', fmt: v => `${v} ms` },
        'target-qps': { label: '目标 QPS', fmt: v => `${v} req/s` },
        'prefix-cache-hit-rate': { label: '前缀缓存命中率', fmt: v => {
          const n = Number(v);
          if (!Number.isFinite(n) || n <= 0) return '0%';
          return `${(n <= 1 ? n * 100 : n).toFixed(0)}%`;
        }},
        'quantize-linear-action': { label: '线性层量化' },
        'quantize-attention-action': { label: 'Attention 量化' },
        'enable-optimize-prefill-decode-ratio': { label: 'PD 分离配比寻优', fmt: v => v ? '启用' : '关闭' },
        'prefill-devices-per-instance': { label: '单 P 实例卡数', fmt: v => `${v} 卡` },
        'decode-devices-per-instance': { label: '单 D 实例卡数', fmt: v => `${v} 卡` },
        'prefill-only': { label: '单阶段寻优', fmt: v => v ? '仅 Prefill' : '' },
        'decode-only': { label: '单阶段寻优', fmt: v => v ? '仅 Decode' : '' },
        'enable-kv-cache-offload': { label: 'KV Cache Offload', fmt: v => v ? '启用' : '' },
        'enable-decode-kv-offload': { label: 'Decode KV Offload', fmt: v => v ? '启用' : '' },
        'enable-prefill-kv-offload': { label: 'Prefill KV Offload', fmt: v => v ? '启用' : '' },
        'compile': { label: '图编译加速', fmt: v => v ? '启用' : '' },
        'speculative-method': { label: '投机解码算法' },
        'num-speculative-tokens': { label: '投机解码步数', fmt: v => `${v} tokens` }
      };

      const isEmptyVal = v => v === null || v === undefined || v === '' || (Array.isArray(v) && v.length === 0);
      const items = [];
      const seen = new Set();

      const pushKey = k => {
        if (seen.has(k) || !Object.prototype.hasOwnProperty.call(params, k)) return;
        if (internalKeys.has(k)) return;
        if (coreOnly && extraInternalWhenCore.has(k)) return;
        seen.add(k);
        const raw = params[k];
        if (isEmptyVal(raw)) return;
        const m = meta[k];
        let value = '';
        if (m && m.fmt) {
          value = m.fmt(raw);
        } else if (typeof raw === 'boolean') {
          value = raw ? '启用' : '关闭';
        } else if (typeof raw === 'object') {
          value = JSON.stringify(raw);
        } else {
          value = String(raw);
        }
        if (value === '') return;
        items.push({
          key: k,
          label: m ? m.label : k,
          value
        });
      };

      order.forEach(pushKey);
      if (!coreOnly) {
        Object.keys(params).sort().forEach(pushKey);
      }
      return items;
    },

    formatSimOutputMetrics(sim) {
      if (!sim || typeof sim !== 'object') return [];
      const items = [];
      if (sim.mode) items.push({ key: 'mode', label: '寻优模式', value: this.simModeLabel(sim.mode) });
      if (sim.p_instances > 0 || sim.d_instances > 0) {
        items.push({ key: 'ratio', label: '最优配比', value: `${sim.p_instances || 0}P${sim.d_instances || 0}D` });
      }
      if (sim.prefill_tp > 0 || sim.prefill_dp > 0) {
        items.push({ key: 'p_par', label: 'Prefill 并行', value: `TP${sim.prefill_tp || 1} / DP${sim.prefill_dp || 1}` + (sim.prefill_concurrency > 0 ? ` · C=${sim.prefill_concurrency}` : '') });
      }
      if (sim.decode_tp > 0 || sim.decode_dp > 0) {
        items.push({ key: 'd_par', label: 'Decode 并行', value: `TP${sim.decode_tp || 1} / DP${sim.decode_dp || 1}` + (sim.decode_concurrency > 0 ? ` · C=${sim.decode_concurrency}` : '') });
      }
      if (!sim.prefill_tp && !sim.decode_tp && (sim.tp > 0 || sim.dp > 0 || sim.pp > 0)) {
        const parts = [`TP${sim.tp || 1}`, `DP${sim.dp || 1}`];
        if (sim.pp > 1) parts.push(`PP${sim.pp}`);
        if (sim.concurrency > 0) parts.push(`C=${sim.concurrency}`);
        items.push({ key: 'c_par', label: '最优并行', value: parts.join(' / ') });
      }
      if (sim.ttft_ms > 0) items.push({ key: 'ttft', label: '预测 TTFT', value: `${Number(sim.ttft_ms).toFixed(1)} ms` });
      if (sim.tpot_ms > 0) items.push({ key: 'tpot', label: '预测 TPOT', value: `${Number(sim.tpot_ms).toFixed(1)} ms` });
      if (sim.total_throughput_tps > 0) items.push({ key: 'tps', label: '预测总吞吐', value: `${Number(sim.total_throughput_tps).toFixed(0)} tok/s` });
      if (sim.balanced_qps > 0) items.push({ key: 'qps', label: '均衡 QPS', value: `${Number(sim.balanced_qps).toFixed(2)} req/s` });
      if (sim.recommended_total_devices > 0) items.push({ key: 'rec_dev', label: '推荐总卡数', value: `${sim.recommended_total_devices} 卡` });
      const extras = this.formatSimExtraMetrics(sim) || [];
      extras.forEach((ex, i) => {
        if (ex && ex.label && ex.value && ex.label !== '映射模型' && ex.label !== '设备画像与卡数') {
          items.push({ key: 'ext-' + i, label: ex.label, value: ex.value });
        }
      });
      return items;
    },
    simOutputBrief(sim) {
      if (!sim || typeof sim !== 'object') return '';
      const parts = [];
      if (sim.ttft_ms > 0) parts.push(`TTFT ${Number(sim.ttft_ms).toFixed(1)}ms`);
      if (sim.tpot_ms > 0) parts.push(`TPOT ${Number(sim.tpot_ms).toFixed(1)}ms`);
      if (sim.total_throughput_tps > 0) parts.push(`${Number(sim.total_throughput_tps).toFixed(0)} tok/s`);
      return parts.join(' · ');
    },
    formatSimExtraMetrics(sim) {
      if (!sim || typeof sim !== 'object') return [];
      const items = [];
      if (sim.model_id) items.push({ label: '映射模型', value: sim.model_id, mono: true });
      if (sim.device) {
        const devText = sim.num_devices > 0 ? `${sim.device} · ${sim.num_devices} 卡` : sim.device;
        items.push({ label: '设备画像与卡数', value: devText, mono: true });
      }
      const memParts = [];
      if (sim.weight_memory_gb > 0) memParts.push(`权重 ${Number(sim.weight_memory_gb).toFixed(1)}G`);
      if (sim.kv_cache_memory_gb > 0) memParts.push(`KV ${Number(sim.kv_cache_memory_gb).toFixed(1)}G`);
      if (sim.activation_memory_gb > 0) memParts.push(`激活 ${Number(sim.activation_memory_gb).toFixed(1)}G`);
      if (sim.memory_available_gb > 0) memParts.push(`可用 ${Number(sim.memory_available_gb).toFixed(1)}G`);
      if (memParts.length > 0) {
        items.push({ label: '显存分解', value: memParts.join(' / '), mono: true, wide: true });
      }
      if (sim.per_card_output_tps > 0) {
        items.push({ label: '单卡输出吞吐', value: `${Number(sim.per_card_output_tps).toFixed(1)} tok/s`, mono: true });
      }
      if (sim.mode === 'pd_ratio') {
        if (sim.prefill_qps > 0) items.push({ label: 'Prefill 侧 QPS', value: `${Number(sim.prefill_qps).toFixed(2)} req/s`, mono: true });
        if (sim.decode_qps > 0) items.push({ label: 'Decode 侧 QPS', value: `${Number(sim.decode_qps).toFixed(2)} req/s`, mono: true });
      }
      if (sim.recommended_total_devices > 0) {
        let capText = `建议 ${sim.recommended_total_devices} 卡`;
        if (sim.target_qps > 0) capText += `（目标 ${Number(sim.target_qps).toFixed(2)} req/s）`;
        items.push({ label: '容量规划建议', value: capText, mono: true, highlight: true });
      }
      return items;
    },

    activeRecipeMappingNotice() {
      const sim = this.activeRecipe && this.activeRecipe.simulation;
      if (!sim) return '';
      const parts = [];
      const mn = String(sim.model_mapping_note || '').trim();
      const dn = String(sim.device_mapping_note || '').trim();
      if (mn) parts.push(mn);
      if (dn && dn !== mn) parts.push(dn);
      return parts.join('；');
    },

    formatSimResultSummary(sim) {
      if (!sim || typeof sim !== 'object') return [];
      const items = [];
      if (sim.model_id) items.push({ label: '映射模型', value: sim.model_id, mono: true });
      if (sim.device) {
        const devText = sim.num_devices > 0 ? `${sim.device} · ${sim.num_devices} 卡` : sim.device;
        items.push({ label: '设备画像与卡数', value: devText, mono: true });
      }
      if (sim.mode === 'pd_ratio') {
        const pInst = sim.p_instances || 0;
        const dInst = sim.d_instances || 0;
        let ratioText = '';
        if (pInst > 0 && dInst > 0) {
          ratioText = `P:D = ${pInst}:${dInst}`;
          if (sim.pd_ratio > 0) ratioText += `（比值 ${Number(sim.pd_ratio).toFixed(2)}）`;
        } else if (sim.pd_ratio > 0) {
          ratioText = `比值 ${Number(sim.pd_ratio).toFixed(2)}`;
        }
        if (ratioText) items.push({ label: 'PD 配比', value: ratioText, mono: true, highlight: true });
        if (sim.prefill_parallel || sim.prefill_concurrency > 0 || sim.prefill_batch_size > 0) {
          const pParts = [];
          if (sim.prefill_parallel) pParts.push(sim.prefill_parallel);
          if (sim.prefill_concurrency > 0) pParts.push(`并发 ${sim.prefill_concurrency}`);
          if (sim.prefill_batch_size > 0) pParts.push(`Batch ${sim.prefill_batch_size}`);
          items.push({ label: 'Prefill 并行策略', value: pParts.join(' · '), mono: true });
        }
        if (sim.decode_parallel || sim.decode_concurrency > 0 || sim.decode_batch_size > 0) {
          const dParts = [];
          if (sim.decode_parallel) dParts.push(sim.decode_parallel);
          if (sim.decode_concurrency > 0) dParts.push(`并发 ${sim.decode_concurrency}`);
          if (sim.decode_batch_size > 0) dParts.push(`Batch ${sim.decode_batch_size}`);
          items.push({ label: 'Decode 并行策略', value: dParts.join(' · '), mono: true });
        }
      } else {
        if (sim.parallel) {
          items.push({ label: '最优并行策略', value: sim.parallel, mono: true, highlight: true });
        }
        if (sim.concurrency > 0 || sim.batch_size > 0) {
          const cbParts = [];
          if (sim.concurrency > 0) cbParts.push(`并发 ${sim.concurrency}`);
          if (sim.batch_size > 0) cbParts.push(`Batch ${sim.batch_size}`);
          items.push({ label: '最优并发 / Batch', value: cbParts.join(' · '), mono: true });
        }
      }
      if (sim.ttft_ms > 0) items.push({ label: 'TTFT 均值', value: `${Number(sim.ttft_ms).toFixed(1)} ms`, mono: true });
      if (sim.tpot_ms > 0) items.push({ label: 'TPOT 均值', value: `${Number(sim.tpot_ms).toFixed(2)} ms`, mono: true });
      if (sim.throughput_tps > 0) items.push({ label: '总吞吐', value: `${Number(sim.throughput_tps).toFixed(0)} tok/s`, mono: true });
      const qpsVal = sim.balanced_qps > 0 ? sim.balanced_qps : sim.qps;
      if (qpsVal > 0) items.push({ label: '均衡 QPS', value: `${Number(qpsVal).toFixed(2)} req/s`, mono: true });
      if (sim.per_card_output_tps > 0) items.push({ label: '单卡输出吞吐', value: `${Number(sim.per_card_output_tps).toFixed(1)} tok/s`, mono: true });

      const memParts = [];
      if (sim.weight_memory_gb > 0) memParts.push(`权重 ${Number(sim.weight_memory_gb).toFixed(1)}G`);
      if (sim.kv_cache_memory_gb > 0) memParts.push(`KV ${Number(sim.kv_cache_memory_gb).toFixed(1)}G`);
      if (sim.activation_memory_gb > 0) memParts.push(`激活 ${Number(sim.activation_memory_gb).toFixed(1)}G`);
      if (sim.memory_available_gb > 0) memParts.push(`可用 ${Number(sim.memory_available_gb).toFixed(1)}G`);
      if (memParts.length > 0) {
        items.push({ label: '显存分解', value: memParts.join(' / '), mono: true, wide: true });
      }
      if (sim.recommended_total_devices > 0) {
        let capText = `建议 ${sim.recommended_total_devices} 卡`;
        if (sim.target_qps > 0) capText += `（目标 ${Number(sim.target_qps).toFixed(2)} req/s）`;
        items.push({ label: '容量规划建议', value: capText, mono: true, highlight: true });
      }
      return items;
    },

    stopSimPolling() {
      if (this.simPollTimer) {
        clearInterval(this.simPollTimer);
        this.simPollTimer = null;
      }
    },

    async cancelSimJob() {
      if (!this.simJob || !this.simJob.job_id) return;
      this.stopSimPolling();
      try {
        const res = await this.apiFetch('/api/v1/recommend/simulate/jobs/' + encodeURIComponent(this.simJob.job_id) + '/cancel', {
          method: 'POST'
        });
        this.simJob = res;
        this.simJobExpanded = false;
        this.showToast('已请求取消仿真任务');
      } catch (e) {
        this.showToast('取消失败: ' + e.message);
      } finally {
        this.recLoading = false;
      }
    },

    clusterParamsSummary() {
      const f = this.recForm || {};
      const parts = [];
      if (f.prefill_host_ip) parts.push((this.activeRecipe && this.activeRecipe.pd_artifacts ? 'P=' : 'IP=') + f.prefill_host_ip);
      if (this.activeRecipe && this.activeRecipe.pd_artifacts && f.decode_host_ip) parts.push('D=' + f.decode_host_ip);
      if (f.nic_name) parts.push('网卡 ' + f.nic_name);
      if (this.isActiveRecipePDDisagg) {
        if (f.prefill_visible_devices) parts.push('P卡 ' + f.prefill_visible_devices);
        if (f.decode_visible_devices) parts.push('D卡 ' + f.decode_visible_devices);
      } else if (f.visible_devices) {
        parts.push('卡 ' + f.visible_devices);
      }
      if (f.service_port) parts.push('端口 ' + f.service_port);
      return parts.join(' · ');
    },

    applyCompletedRecipe(cand, recipe, useSim) {
      if (recipe && recipe.deploy_context) {
        if (!this.recForm.prefill_visible_devices && recipe.deploy_context.prefill_visible_devices) {
          this.recForm.prefill_visible_devices = recipe.deploy_context.prefill_visible_devices;
        }
        if (!this.recForm.decode_visible_devices && recipe.deploy_context.decode_visible_devices) {
          this.recForm.decode_visible_devices = recipe.deploy_context.decode_visible_devices;
        }
      }
      this.applySceneParamsToRecipe(recipe);
      this.showClusterParams = !!(recipe && recipe.reuse_scope === 'customer_specific');
      this.recipeWorkbenchTab = 'deploy';
      this.simDiffExpanded = false;
      const normalized = {
        ...recipe,
        from_simulation: !!recipe.from_simulation,
        sim_note: recipe.sim_note || '',
        sim_diffs: recipe.sim_diffs || [],
        simulation: recipe.simulation || null
      };
      this.activeRecipe = normalized;
      if (useSim) {
        this.simAppliedRecipe = normalized;
        this.useSimRecommendations = true;
      }
      if (useSim && recipe.simulation) {
        cand.sim_result = {
          ttft_p90_ms: recipe.expected_ttft_ms,
          tpot_p90_ms: recipe.expected_tpot_ms,
          total_throughput_tps: recipe.expected_throughput_tps,
          summary_note: recipe.sim_note,
          config_diffs: recipe.sim_diffs || []
        };
      }
      if (recipe.sections && recipe.sections.length) {
        this.activeRecipeTab = recipe.sections[0].key;
      }
      const validKeys = this.activeRecipeRoleTabs.map(t => t.key);
      if (!validKeys.includes(this.recipeRoleTab)) {
        this.recipeRoleTab = this.isActiveRecipePDDisagg ? 'prefill' : 'colocated';
      }
      this.recipeViewTab = 'scripts';
      this.$nextTick(() => {
        const el = document.getElementById('rec-recipe-workbench');
        if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
      });
    },

    buildRecPayload(extra = {}) {
      const nodes = Math.max(1, Number(this.recForm.node_count) || 1);
      const cardsPerNode = Math.max(1, Number(this.recForm.cards_per_node) || 1);
      const totalCards = nodes * cardsPerNode;
      const card = this.selectedRecCard;
      const bt = this.recForm.business_type || 'text_gen';
      const wp = this.recForm.workload_profile || {};
      const st = this.recForm.sla_targets || {};
      let workload_profile = undefined;
      let sla_targets = undefined;
      if (bt === 'image_gen') {
        workload_profile = {
          resolution: (wp.resolution || '1024x1024').trim(),
          steps: Math.max(1, Number(wp.steps) || 28),
          batch_images: Math.max(1, Number(wp.batch_images) || 1)
        };
        sla_targets = {
          e2e_latency_s: Math.max(0, Number(st.e2e_latency_s) || 0),
          images_per_min: Math.max(0, Number(st.images_per_min) || 0)
        };
      } else if (bt === 'audio_interactive') {
        workload_profile = {
          input_audio_sec: Math.max(0, Number(wp.input_audio_sec) || 0),
          output_audio_sec: Math.max(0, Number(wp.output_audio_sec) || 0)
        };
        sla_targets = {
          ttfa_ms: Math.max(0, Number(st.ttfa_ms) || 0),
          rtf: Math.max(0, Number(st.rtf) || 0),
          qps: Math.max(0, Number(st.qps) || 0)
        };
      } else if (bt === 'video_gen') {
        workload_profile = {
          resolution: (wp.resolution || '720P').trim(),
          video_duration_s: Math.max(0, Number(wp.video_duration_s) || 0),
          steps: Math.max(1, Number(wp.steps) || 50)
        };
        sla_targets = {
          e2e_latency_s: Math.max(0, Number(st.e2e_latency_s) || 0),
          videos_per_min: Math.max(0, Number(st.videos_per_min) || 0)
        };
      }
      return {
        ...this.recForm,
        business_type: bt,
        workload_profile,
        sla_targets,
        card_id: card ? card.id : (this.recForm.card_id || 0),
        node_count: nodes,
        total_npus: totalCards,
        ...(() => {
          const rawPc = String(this.recForm.prefix_cache_hit_ratio === undefined || this.recForm.prefix_cache_hit_ratio === null ? '' : this.recForm.prefix_cache_hit_ratio).trim();
          const hasPc = rawPc !== '' && Number.isFinite(Number(rawPc));
          return {
            prefix_cache_hit_ratio: hasPc ? Math.max(0, Math.min(0.99, Number(rawPc))) : 0,
            prefix_cache_hit_ratio_set: hasPc
          };
        })(),
        target_qps: Math.max(0, Number(this.recForm.target_qps) || 0),
        sim_mode: (this.recForm.sim_mode || '').trim(),
        fast_mode: !!this.recForm.fast_mode,
        enable_decode_kv_offload: !!this.recForm.enable_decode_kv_offload,
        compile_enabled: !!this.recForm.compile_enabled,
        include_unpublished: !!this.recForm.include_unpublished,
        general_only: !!this.recForm.general_only,
        target_image_uri: (this.recForm.target_image_uri || '').trim(),
        target_weight_uri: (this.recForm.target_weight_uri || '').trim(),
        deploy_hardware_config: {
          deploy_form: this.recForm.deploy_form || 'node',
          nodes,
          cards_per_node: cardsPerNode,
          total_cards: totalCards,
          interconnect_type: this.recForm.interconnect_type || (card ? this.cardInterconnectLabel(card) : ''),
          inter_node_network: this.recForm.inter_node_network || '',
          host_ddr_gb: Number(this.recForm.host_ddr_gb) || 0
        },
        ...extra
      };
    },

    isTargetModelSimSupported(modelName) {
      const target = String(modelName || '').trim().toLowerCase();
      if (!target) return false;
      let regModels = (this.registrySnapshot && this.registrySnapshot.models) || [];
      if (!regModels.length && window.ModelRegistryStore) {
        const db = window.ModelRegistryStore.load();
        regModels = (db && db.models) || [];
        if (db) this.registrySnapshot = db;
      }
      const match = regModels.find(m =>
        (m.name && m.name.toLowerCase() === target) ||
        (m.hfModelId && m.hfModelId.toLowerCase() === target) ||
        (m.id && String(m.id).toLowerCase() === target)
      );
      return !!(match && match.simulationSupported);
    },

    recStageLabel(status) {
      if (status === 'running') return '进行中';
      if (status === 'done') return '已完成';
      if (status === 'skipped') return '已跳过';
      if (status === 'blocked') return '已阻断';
      return '待执行';
    },

    evaluateCandidateSimEligibility(cand, l1, card, modelName) {
      if ((Number(cand.total_score) || 0) >= 100) {
        return { eligible: false, reason: '已完全匹配 (100分)，无需仿真寻优' };
      }
      if (l1 && l1.overall_status === 'BLOCKED') {
        return { eligible: false, reason: '存在 L1 硬约束阻断（显存/精度/仿真适配未通过）' };
      }
      const cardSimReady = !!(card && card.has_operator_profile);
      const modelSimReady = this.isTargetModelSimSupported(modelName);
      if (!cardSimReady || !modelSimReady) {
        const miss = [];
        if (!modelSimReady) miss.push('模型未标记支持仿真');
        if (!cardSimReady) miss.push('设备未完成仿真适配');
        return { eligible: false, reason: miss.join('、') };
      }
      const gaps = cand.gaps || [];
      const hasHardBlockGap = gaps.some(g => ['l1_hbm', 'precision', 'operator_profile'].includes(g.dimension));
      if (hasHardBlockGap) {
        return { eligible: false, reason: '存在不可通过仿真消除的硬约束差异' };
      }
      const hasSimulatableGap = gaps.some(g => ['hardware', 'scale', 'workload', 'sla'].includes(g.dimension)) || cand.sla_feasibility !== 'LIKELY_PASS';
      if (!hasSimulatableGap) {
        return { eligible: false, reason: '不匹配部分暂不支持通过仿真寻优获取' };
      }
      return { eligible: true, reason: '不匹配部分支持仿真寻优' };
    },

    buildSimulatedResult(cand, l1, card) {
      const b = cand.baseline || {};
      const simHw = (card && card.sim_hardware_name) || (card && card.chip_model) || this.recForm.chip_model;
      const targetChip = (card && card.chip_model) || this.recForm.chip_model;
      const targetCardName = (card && card.card_name) || targetChip;
      const nodes = Math.max(1, Number(this.recForm.node_count) || 1);
      const cardsPerNode = Math.max(1, Number(this.recForm.cards_per_node) || 1);
      const totalCards = nodes * cardsPerNode;
      const theoTpot = Number(l1 && l1.theoretical_tpot_ms) || 1;
      const reqTtft = Number(this.recForm.target_ttft_ms) || 150;
      const reqTpot = Number(this.recForm.target_tpot_ms) || 10;
      const baseTtft = Number(b.ttft_p90_ms) || reqTtft;
      const baseTpot = Number(b.tpot_p90_ms) || reqTpot;
      const simTtft = Math.round(Math.min(reqTtft * 0.92, baseTtft > 0 ? Math.min(baseTtft, reqTtft * 0.92) : reqTtft * 0.92));
      const simTpot = Math.round(Math.max(theoTpot * 1.15, Math.min(reqTpot * 0.93, baseTpot > 0 ? Math.min(baseTpot, reqTpot * 0.93) : reqTpot * 0.93)) * 10) / 10;
      const scaleFactor = (b.total_npus > 0) ? totalCards / b.total_npus : 1;
      const simTps = Math.round((b.total_throughput_tps || 2000) * Math.max(0.8, scaleFactor) * 1.08);

      const diffs = [];
      if (targetChip && b.chip_model && targetChip.toUpperCase() !== b.chip_model.toUpperCase()) {
        diffs.push({
          item: '设备型号',
          baseline_val: b.card_name || b.chip_model,
          sim_val: `${targetCardName} (${simHw})`,
          reason: '按目标设备算力与显存参数重新执行仿真寻优'
        });
      }
      if (nodes !== (b.node_count || 1) || totalCards !== (b.total_npus || totalCards)) {
        diffs.push({
          item: '部署规模',
          baseline_val: `${b.node_count || 1}节点 × ${b.npus_per_node || 8}卡（共 ${b.total_npus || totalCards} 卡）`,
          sim_val: `${nodes}节点 × ${cardsPerNode}卡（共 ${totalCards} 卡）`,
          reason: '对齐目标资源配额并重新平衡卡间并行切分'
        });
      }
      const scaleOrWlChanged = totalCards !== b.total_npus || (Number(this.recForm.input_len) || 0) !== (b.input_len_avg || 0) || (Number(this.recForm.concurrency) || 0) !== (b.concurrency || 0) || (targetChip !== b.chip_model);
      if (scaleOrWlChanged) {
        const isPD = String(b.deploy_mode || '').toLowerCase().includes('pd');
        const pDp = Math.max(1, Math.min(cardsPerNode, Number(this.recForm.concurrency) >= 64 ? cardsPerNode : Math.max(1, Math.floor(cardsPerNode / 2))));
        const simTopo = isPD
          ? `${Math.max(1, Math.floor(nodes / 2))}P${Math.max(1, nodes - Math.floor(nodes / 2))}D (P: DP${pDp}/TP1 + D: DP${cardsPerNode}/TP1) · max_num_seqs=${Math.max(32, Number(this.recForm.concurrency) || 64)}`
          : `PD混合 (DP${Math.max(1, Math.floor(totalCards / 4))}/TP${Math.min(4, totalCards)}) · max_model_len=${Math.max(4096, (Number(this.recForm.input_len) || 0) + (Number(this.recForm.output_len) || 0))}`;
        diffs.push({
          item: '并行与批调度策略',
          baseline_val: b.topology_summary || `${b.deploy_mode} (默认切分)`,
          sim_val: simTopo,
          reason: '根据目标输入长度、并发度与卡数搜索更低时延组合'
        });
      }
      const targetPrec = (l1 && l1.effective_quant) || b.quantization || 'FP8';
      const needsAccel = (b.ttft_p90_ms > reqTtft || b.tpot_p90_ms > reqTpot || targetChip !== b.chip_model);
      if (needsAccel) {
        const basePrec = `${b.quantization || '-'} / KV:${b.kv_cache_dtype || '-'}`;
        const accels = ['ACLGraph (FULL_DECODE_ONLY)', 'Chunked Prefill (8192)'];
        if (baseTtft > reqTtft) accels.push('Prefix Cache');
        if (baseTpot > reqTpot) accels.push('DSpark 投机解码');
        diffs.push({
          item: '精度与加速特性',
          baseline_val: basePrec,
          sim_val: `${targetPrec} / ${accels.join(' + ')}`,
          reason: '满足目标 SLA 约束并压降 Prefill/Decode 时延瓶颈'
        });
      }
      if (simTtft !== b.ttft_p90_ms || simTpot !== b.tpot_p90_ms || simTps !== b.total_throughput_tps) {
        diffs.push({
          item: '预期 SLA 与吞吐',
          baseline_val: `TTFT ${b.ttft_p90_ms}ms · TPOT ${b.tpot_p90_ms}ms · ${b.total_throughput_tps} tok/s`,
          sim_val: `TTFT ${simTtft}ms · TPOT ${simTpot}ms · ${simTps} tok/s`,
          reason: '仿真预估指标（需现场压测验收确认）'
        });
      }

      return {
        sim_hw: simHw,
        node_count: nodes,
        npus_per_node: cardsPerNode,
        total_npus: totalCards,
        ttft_p90_ms: simTtft,
        tpot_p90_ms: simTpot,
        total_throughput_tps: simTps,
        throughput_per_npu_tps: Math.round(simTps / Math.max(1, totalCards)),
        config_diffs: diffs,
        summary_note: `已基于仿真平台硬件「${simHw}」与目标规模 (${nodes}×${cardsPerNode}卡) 寻优：预计 TTFT ${simTtft}ms · TPOT ${simTpot}ms · 总吞吐 ${simTps} tok/s`
      };
    },

    candidateDimMatches(c) {
      if (!c) return [];
      const bd = c.breakdown || {};
      const gaps = c.gaps || [];
      const hasGap = (dims) => gaps.some(g => dims.includes(g.dimension));

      const hwOk = !hasGap(['hardware', 'scale']) && (Number(bd.hardware_score) || 0) >= 20 && (Number(bd.scale_score) || 0) >= 15;
      const wlOk = !hasGap(['workload']) && (Number(bd.workload_score) || 0) >= 14.5;
      const slaOk = c.sla_feasibility === 'LIKELY_PASS' && !hasGap(['sla']);
      const slaStatus = slaOk ? 'ok' : (c.sla_feasibility === 'AT_RISK' ? 'crit' : 'warn');
      const prefEng = (this.recForm && this.recForm.engine_name || '').trim().toLowerCase();
      const baseEng = ((c.baseline && c.baseline.engine_name) || '').trim().toLowerCase();
      const engOk = !hasGap(['engine']) && (!prefEng || prefEng === baseEng);

      return [
        { key: 'hw', label: '硬件资源', status: hwOk ? 'ok' : 'warn' },
        { key: 'wl', label: '负载', status: wlOk ? 'ok' : 'warn' },
        { key: 'sla', label: 'SLA', status: slaStatus },
        { key: 'eng', label: '推理框架', status: engOk ? 'ok' : 'warn' }
      ];
    },

    openGapInspectModal(cand) {
      this.gapInspectCandidate = cand;
    },

    candidateGapSummary(c) {
      const dims = this.candidateDimMatches(c);
      const crits = dims.filter(d => d.status === 'crit').map(d => d.label);
      const warns = dims.filter(d => d.status === 'warn').map(d => d.label);
      const parts = [];
      if (crits.length) parts.push(`存在缺口：${crits.join('、')}`);
      if (warns.length) parts.push(`存在差异：${warns.join('、')}`);
      return parts.length ? parts.join('；') : '存在模型或偏好配置差异';
    },

    async onToggleSimRecommendations() {
      if (!this.selectedCandidate) return;
      if (this.useSimRecommendations) {
        if (this.simAppliedRecipe) {
          this.selectedRecipeMode = 'sim';
          this.activeRecipe = this.simAppliedRecipe;
          if (this.activeRecipe.sections && this.activeRecipe.sections.length) {
            this.activeRecipeTab = this.activeRecipe.sections[0].key;
          }
          const validKeys = this.activeRecipeRoleTabs.map(t => t.key);
          if (!validKeys.includes(this.recipeRoleTab)) {
            this.recipeRoleTab = this.isActiveRecipePDDisagg ? 'prefill' : 'colocated';
          }
          this.showToast('已切回仿真寻优建议配方');
        }
        return;
      }
      if (this.baseFallbackRecipe) {
        this.selectedRecipeMode = 'direct';
        this.activeRecipe = this.baseFallbackRecipe;
        if (this.activeRecipe.sections && this.activeRecipe.sections.length) {
          this.activeRecipeTab = this.activeRecipe.sections[0].key;
        }
        const validKeys = this.activeRecipeRoleTabs.map(t => t.key);
        if (!validKeys.includes(this.recipeRoleTab)) {
          this.recipeRoleTab = this.isActiveRecipePDDisagg ? 'prefill' : 'colocated';
        }
        this.showToast('已切换回基线原始配置');
        return;
      }
      this.recLoading = true;
      try {
        const baseRec = await this.apiFetch('/api/v1/recommend/recipe', {
          method: 'POST',
          body: JSON.stringify(this.buildRecPayload({ baseline_id: this.selectedCandidate.baseline.id, use_simulation: false }))
        });
        this.applySceneParamsToRecipe(baseRec);
        this.baseFallbackRecipe = {
          ...baseRec,
          from_simulation: false,
          sim_note: '',
          sim_diffs: [],
          simulation: null
        };
        this.selectedRecipeMode = 'direct';
        this.activeRecipe = this.baseFallbackRecipe;
        if (this.activeRecipe.sections && this.activeRecipe.sections.length) {
          this.activeRecipeTab = this.activeRecipe.sections[0].key;
        }
        const validKeys = this.activeRecipeRoleTabs.map(t => t.key);
        if (!validKeys.includes(this.recipeRoleTab)) {
          this.recipeRoleTab = this.isActiveRecipePDDisagg ? 'prefill' : 'colocated';
        }
        this.showToast('已取消采纳仿真建议，切换为基线原始配置');
      } catch (e) {
        this.useSimRecommendations = true;
        this.showToast('获取基线原始配置失败: ' + e.message);
      } finally {
        this.recLoading = false;
      }
    },

    async runRecommend() {
      this.recLoading = true;
      this.activeRecipe = null;
      this.simAppliedRecipe = null;
      this.baseFallbackRecipe = null;
      this.useSimRecommendations = true;
      this.selectedCandidate = null;
      this.selectedRecipeMode = '';
      this.selectedRecCompareIds = [];
      this.gapInspectCandidate = null;
      this.recResult = null;
      this.recipeViewTab = 'scripts';
      this.recProgress = {
        visible: true,
        running: true,
        hasError: false,
        steps: [
          { key: 'l1', title: '1. L1 硬约束预检', status: 'running', detail: '正在校验显存下界、精度兼容与仿真适配状态...' },
          { key: 'baseline', title: '2. 基线库多维匹配', status: 'pending', detail: '等待预检完成...' },
          { key: 'simulation', title: '3. 模型仿真寻优评估', status: 'pending', detail: '待检查非 100 分候选基线的仿真可寻优性...' }
        ]
      };
      const setStep = (idx, status, detail) => {
        this.recProgress.steps[idx].status = status;
        this.recProgress.steps[idx].detail = detail;
      };
      try {
        const res = await this.apiFetch('/api/v1/recommend', {
          method: 'POST',
          body: JSON.stringify(this.buildRecPayload())
        });
        const l1 = res.l1_precheck || {};
        const l1Blocked = l1.overall_status === 'BLOCKED';
        setStep(
          0,
          l1Blocked ? 'blocked' : 'done',
          l1Blocked
            ? '存在硬约束拦截（请展开下方 L1 预检详情查看）'
            : `显存利用率 ${l1.hbm_utilization_pct || 0}% · 精度 ${l1.effective_quant || '自动'} · ${l1.operator_profile_check && l1.operator_profile_check.status === 'PASS' ? '仿真已适配' : '仿真未适配'}`
        );

        const card = this.selectedRecCard;
        const modelName = res.normalized_model || this.recForm.model_query;
        const cands = (res.candidates || []).slice(0, 3).map(c => {
          const elig = this.evaluateCandidateSimEligibility(c, l1, card, modelName);
          return {
            ...c,
            cand_key: 'bl-' + c.baseline.id,
            sim_optimizable: elig.eligible,
            sim_reason: elig.reason,
            sim_result: null
          };
        });
        res.candidates = cands;
        setStep(1, 'done', `已检索 ${res.total_evaluated || 0} 条基线，返回 Top-${cands.length} 候选方案`);

        // Stage 3: mark eligible candidates; real throughput-optimizer runs when generating a simulation recipe
        const eligibleCands = cands.filter(c => c.sim_optimizable);
        if (l1Blocked) {
          setStep(2, 'skipped', 'L1 硬约束预检未通过，已跳过仿真寻优');
        } else if (eligibleCands.length === 0) {
          setStep(2, 'skipped', '无需要或支持仿真寻优的非 100 分基线（均已 100 分匹配或不支持仿真）');
        } else {
          setStep(2, 'done', `已识别 ${eligibleCands.length} 个可仿真基线；点击「基于仿真生成配方」时将调用 msModeling throughput-optimizer`);
        }

        this.recResult = res;
        this.l1Expanded = !!(res.l1_precheck && res.l1_precheck.overall_status !== 'PASS');
        if (!res.candidates.length) {
          this.showToast('未匹配到符合条件的基线，请尝试放宽条件或勾选“包含未发布基线”');
        } else {
          this.showToast(`寻优完成，共给出 ${res.candidates.length} 个候选基线`);
        }
      } catch (e) {
        this.recProgress.hasError = true;
        setStep(0, 'blocked', '寻优请求失败: ' + e.message);
        this.showToast('寻优请求失败: ' + e.message);
      } finally {
        this.recLoading = false;
        this.recProgress.running = false;
      }
    },

    applySceneParamsToRecipe(recipe) {
      if (!recipe || !Array.isArray(recipe.sections)) return;
      const visDev = String(this.recForm.visible_devices || '').trim();
      const prefillVis = String(this.recForm.prefill_visible_devices || visDev).trim();
      const decodeVis = String(this.recForm.decode_visible_devices || visDev).trim();
      const shmSize = String(this.recForm.shm_size || '').trim();
      const svcPort = Number(this.recForm.service_port) || 0;
      const proxyPort = Number(this.recForm.proxy_port) || 0;
      const dpRpcPort = Number(this.recForm.dp_rpc_port) || 0;
      const metaIP = String(this.recForm.meta_service_ip || this.recForm.prefill_host_ip || '').trim();
      const nvmeDev = String(this.recForm.dedicated_nvme_device || '').trim();
      const isPD = String(recipe.deploy_mode || '').toLowerCase().includes('pd-disagg') || String(recipe.deploy_mode || '').toLowerCase().includes('pd-memcache') || String(recipe.deploy_mode || '').toLowerCase().includes('pd分离');
      recipe.sections.forEach(sec => {
        if (!sec || typeof sec.content !== 'string') return;
        let txt = sec.content;
        const secBlob = `${sec.key || ''} ${sec.filename || ''}`.toLowerCase();
        const effVis = isPD ? (secBlob.includes('prefill') ? prefillVis : (secBlob.includes('decode') ? decodeVis : visDev)) : visDev;
        if (effVis) {
          txt = txt.replace(/(ASCEND_VISIBLE_DEVICES=)[\x22\x27]?([^\s\\\x22\x27]+)[\x22\x27]?/g, `$1${effVis}`);
          txt = txt.replace(/(ASCEND_RT_VISIBLE_DEVICES=)[\x22\x27]?([^$\s\\\x22\x27]+)[\x22\x27]?/g, `$1\x22${effVis}\x22`);
        }
        if (shmSize) {
          if (/--shm-size=/.test(txt)) {
            txt = txt.replace(/--shm-size=[^\s\\\x22\x27]+/g, `--shm-size=${shmSize}`);
          } else if (String(sec.filename || '').toLowerCase().includes('cluster_env') && !txt.includes('export SHM_SIZE=')) {
            txt = txt.replace(/\n*$/, '') + `\nexport SHM_SIZE=\x22${shmSize}\x22  # docker run --shm-size=\${SHM_SIZE}\n`;
          }
        }
        if (svcPort > 0) {
          txt = txt.replace(/(--vllm-start-port\s+)\d+/g, `$1${svcPort}`);
          if (!String(sec.key || '').includes('proxy')) {
            txt = txt.replace(/(--port\s+)(?:8000|7100)\b/g, `$1${svcPort}`);
          }
        }
        if (dpRpcPort > 0) {
          txt = txt.replace(/(--data-parallel-rpc-port\s+)\d+/g, `$1${dpRpcPort}`);
        }
        if (proxyPort > 0) {
          txt = txt.replace(/(--port\s+)1999\b/g, `$1${proxyPort}`);
          txt = txt.replace(/:1999\b/g, `:${proxyPort}`);
        }
        if (metaIP) {
          txt = txt.replace(/(ock\.mmc\.meta_service_url\s*=\s*tcp:\/\/)([^:\s]+)(:\d+)/g, `$1${metaIP}$3`);
          txt = txt.replace(/(ock\.mmc\.(?:meta_service|local_service)\.config_store_url\s*=\s*tcp:\/\/)([^:\s]+)(:\d+)/g, `$1${metaIP}$3`);
          txt = txt.replace(/<META_SERVICE_IP>/g, metaIP);
        }
        if (nvmeDev) {
          txt = txt.replace(/(ubsio\.disk\.path\s*=\s*)([^\s]+)/g, `$1${nvmeDev}`);
          txt = txt.replace(/<DEDICATED_NVME_DEVICE>/g, nvmeDev);
        }
        sec.content = txt;
      });
    },

    toYAMLText(val, indent = 0) {
      const pad = '  '.repeat(indent);
      if (val === null || val === undefined) return 'null';
      if (typeof val === 'boolean' || typeof val === 'number') return String(val);
      if (typeof val === 'string') {
        if (val.includes('\n')) {
          const lines = val.replace(/\r\n/g, '\n').split('\n');
          return '|\n' + lines.map(l => '  '.repeat(indent + 1) + l).join('\n');
        }
        if (val === '' || /[:#\[\]{}&*!|>'"%@`\s]|^(?:true|false|null|yes|no|on|off|~|\d)/i.test(val)) {
          return JSON.stringify(val);
        }
        return val;
      }
      if (Array.isArray(val)) {
        if (!val.length) return '[]';
        return val.map(item => {
          if (item && typeof item === 'object' && !Array.isArray(item)) {
            const entries = Object.entries(item).filter(([, v]) => v !== undefined);
            if (!entries.length) return pad + '- {}';
            return entries.map(([k, v], i) => {
              const prefix = i === 0 ? pad + '- ' : pad + '  ';
              if (v && typeof v === 'object' && (!Array.isArray(v) || v.length)) {
                return `${prefix}${k}:\n${this.toYAMLText(v, indent + 2)}`;
              }
              return `${prefix}${k}: ${this.toYAMLText(v, indent + 1)}`;
            }).join('\n');
          }
          if (Array.isArray(item) && item.length) {
            return `${pad}-\n${this.toYAMLText(item, indent + 1)}`;
          }
          return `${pad}- ${this.toYAMLText(item, indent + 1)}`;
        }).join('\n');
      }
      if (typeof val === 'object') {
        const entries = Object.entries(val).filter(([, v]) => v !== undefined && v !== null);
        if (!entries.length) return '{}';
        return entries.map(([k, v]) => {
          if (v && typeof v === 'object') {
            if (Array.isArray(v) && !v.length) return `${pad}${k}: []`;
            if (!Array.isArray(v) && !Object.keys(v).length) return `${pad}${k}: {}`;
            return `${pad}${k}:\n${this.toYAMLText(v, indent + 1)}`;
          }
          return `${pad}${k}: ${this.toYAMLText(v, indent)}`;
        }).join('\n');
      }
      return String(val);
    },

    downloadRecipeYAML() {
      const yamlText = this.activeRecipeYAMLText;
      if (!this.activeRecipe || !yamlText) {
        this.showToast('当前配方暂无 recipe.yaml 内容');
        return;
      }
      const blob = new Blob([yamlText], { type: 'text/yaml;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${this.activeRecipe.recipe_id || 'recipe'}-recipe.yaml`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
      this.showToast('已下载 recipe.yaml');
    },
    async generateRecipeForCandidate(cand, useSim = false) {
      this.stopSimPolling();
      this.simDiffExpanded = false;
      this.recipeDetailView = 'items';
      this.selectedCandidate = cand;
      this.selectedRecipeMode = useSim ? 'sim' : 'direct';
      this.simAppliedRecipe = null;
      this.baseFallbackRecipe = null;
      this.useSimRecommendations = true;
      if (!useSim) {
        this.simJob = null;
        await this.selectCandidate(cand);
        this.recipeViewTab = 'scripts';
        if (this.activeRecipe) {
          this.showToast(`已直接基于基线 ${cand.baseline.code} 生成部署配方`);
        }
        this.$nextTick(() => {
          const el = document.getElementById('rec-recipe-workbench');
          if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
        });
        return;
      }

      // Async msModeling job flow with live progress polling and cancellation
      this.recLoading = true;
      this.activeRecipe = null;
      this.simJobExpanded = true;
      try {
        const job = await this.apiFetch('/api/v1/recommend/simulate/jobs', {
          method: 'POST',
          body: JSON.stringify(this.buildRecPayload({ baseline_id: cand.baseline.id, use_simulation: true }))
        });
        this.simJob = job;
        if (job.status === 'succeeded' && job.recipe) {
          this.simJobExpanded = false;
          this.applyCompletedRecipe(cand, job.recipe, true);
          this.recLoading = false;
          this.showToast(`已基于 ${cand.baseline.code} 的 msModeling 寻优结果生成部署配方`);
          return;
        }
        this.simPollTimer = setInterval(async () => {
          if (!this.simJob || !this.simJob.job_id) {
            this.stopSimPolling();
            return;
          }
          try {
            const st = await this.apiFetch('/api/v1/recommend/simulate/jobs/' + encodeURIComponent(this.simJob.job_id));
            this.simJob = st;
            if (st.status === 'succeeded' && st.recipe) {
              this.stopSimPolling();
              this.recLoading = false;
              this.simJobExpanded = false;
              this.applyCompletedRecipe(cand, st.recipe, true);
              this.showToast(`已基于 ${cand.baseline.code} 的 msModeling 寻优结果生成部署配方`);
            } else if (st.status === 'failed' || st.status === 'cancelled') {
              this.stopSimPolling();
              this.recLoading = false;
              this.simJobExpanded = st.status === 'failed';
              if (st.status === 'failed') {
                this.showToast('仿真寻优失败: ' + (st.error || '请查看下方提示'));
              }
            }
          } catch (pollErr) {
            this.stopSimPolling();
            this.recLoading = false;
            this.simJobExpanded = true;
            this.simJob = { ...(this.simJob || {}), status: 'failed', error: pollErr.message };
          }
        }, this.recForm.fast_mode ? 350 : 1200);
      } catch (e) {
        this.recLoading = false;
        this.simJobExpanded = true;
        this.simJob = { status: 'failed', progress_text: '仿真任务启动失败', error: e.message };
        this.showToast('仿真寻优启动失败: ' + e.message);
      }
    },

    async selectCandidate(cand) {
      this.selectedCandidate = cand;
      this.recLoading = true;
      try {
        const useSim = this.selectedRecipeMode === 'sim';
        const recipe = await this.apiFetch('/api/v1/recommend/recipe', {
          method: 'POST',
          body: JSON.stringify(this.buildRecPayload({ baseline_id: cand.baseline.id, use_simulation: useSim }))
        });
        this.applyCompletedRecipe(cand, recipe, useSim);
      } catch (e) {
        this.activeRecipe = null;
        this.showToast('生成配方失败: ' + e.message);
      } finally {
        this.recLoading = false;
      }
    },

    async downloadRecipeBundle() {
      if (!this.selectedCandidate) return;
      if (this.activeRecipeHasUnreplacedRestricted()) {
        const missing = [];
        const rItems = (this.activeRecipe && this.activeRecipe.restricted_items) || [];
        if (rItems.includes('image') && !(this.recForm.target_image_uri || '').trim()) missing.push('客户定制镜像');
        if (rItems.includes('weight') && !(this.recForm.target_weight_uri || '').trim()) missing.push('客户特制权重');
        const ok = confirm(
          `当前基线为客户定制（${this.activeRecipe.customer_name || '客户私有'}），以下受限项尚未替换为通用制品：\n- ${missing.join('\n- ')}\n\n导出的脚本中将保留待填占位符（{{TARGET_IMAGE_URI}} / {{TARGET_WEIGHT_DIR}}）。是否继续导出部署包？`
        );
        if (!ok) return;
      }
      try {
        const res = await fetch('/api/v1/recommend/bundle', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(this.buildRecPayload({
            baseline_id: this.selectedCandidate.baseline.id,
            use_simulation: this.selectedRecipeMode === 'sim'
          }))
        });
        if (!res.ok) throw new Error('下载失败');
        const blob = await res.blob();
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = (this.activeRecipe ? this.activeRecipe.recipe_id : 'ascend-recipe') + '-bundle.tar.gz';
        document.body.appendChild(a);
        a.click();
        a.remove();
        URL.revokeObjectURL(url);
        this.showToast('部署包 (.tar.gz) 已开始下载');
      } catch (e) {
        this.showToast('下载失败: ' + e.message);
      }
    },

    feasibilityBadge(f) {
      if (f === 'LIKELY_PASS') return 'badge-green';
      if (f === 'NEEDS_TUNING') return 'badge-amber';
      return 'badge-red';
    },
    feasibilityText(f) {
      if (f === 'LIKELY_PASS') return 'SLA 预计达标';
      if (f === 'NEEDS_TUNING') return '需微调达标';
      return 'SLA 存在缺口';
    },

    formatDockerRunScript(raw) {
      const s = String(raw || '').trim();
      if (!s) return '';
      if (s.includes('\n')) return s;
      const tokens = [];
      let cur = '';
      let quote = null;
      for (let i = 0; i < s.length; i++) {
        const ch = s[i];
        if (quote) {
          cur += ch;
          if (ch === quote && s[i - 1] !== '\\') quote = null;
        } else if (ch === '"' || ch === "'") {
          quote = ch;
          cur += ch;
        } else if (/\s/.test(ch)) {
          if (cur) { tokens.push(cur); cur = ''; }
        } else {
          cur += ch;
        }
      }
      if (cur) tokens.push(cur);
      if (tokens.length <= 2) return s;

      const valueFlags = new Set([
        '-v', '--volume', '-e', '--env', '--env-file', '--ulimit',
        '--device', '--name', '--shm-size', '--network', '--net',
        '-p', '--publish', '-w', '--workdir', '--entrypoint',
        '--runtime', '--ipc', '--pid', '--user', '-u',
        '--cap-add', '--security-opt', '--mount', '--gpus'
      ]);
      const lines = [];
      let i = 0;
      if (tokens[0] === 'docker' && tokens[1] === 'run') {
        const head = ['docker', 'run'];
        i = 2;
        while (i < tokens.length && /^-[a-zA-Z]+$/.test(tokens[i]) && !valueFlags.has(tokens[i])) {
          head.push(tokens[i]);
          i++;
        }
        lines.push(head.join(' '));
      }
      while (i < tokens.length) {
        const tok = tokens[i];
        if (tok.startsWith('-')) {
          if (tok.includes('=')) {
            lines.push('  ' + tok);
            i++;
          } else if (valueFlags.has(tok) && i + 1 < tokens.length) {
            lines.push('  ' + tok + ' ' + tokens[i + 1]);
            i += 2;
          } else {
            lines.push('  ' + tok);
            i++;
          }
        } else {
          lines.push('  ' + tokens.slice(i).join(' '));
          break;
        }
      }
      return lines.join(' \\\n');
    },

    async copyText(text) {
      const str = String(text === undefined || text === null ? '' : text);
      if (!str) {
        this.showToast('当前无可复制内容');
        return;
      }
      if (navigator.clipboard && window.isSecureContext) {
        try {
          await navigator.clipboard.writeText(str);
          this.showToast('已复制到剪贴板');
          return;
        } catch {
          // Fall through to execCommand fallback for restricted contexts
        }
      }
      try {
        const ta = document.createElement('textarea');
        ta.value = str;
        ta.setAttribute('readonly', '');
        ta.style.position = 'fixed';
        ta.style.left = '-9999px';
        ta.style.top = '0';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.focus();
        ta.select();
        ta.setSelectionRange(0, str.length);
        const ok = document.execCommand('copy');
        document.body.removeChild(ta);
        if (ok) {
          this.showToast('已复制到剪贴板');
        } else {
          this.showToast('复制失败，请手动全选复制');
        }
      } catch {
        this.showToast('复制失败，请手动全选复制');
      }
    },

    businessTypeLabel(bt) {
      if (bt === 'image_gen') return '图像生成';
      if (bt === 'audio_interactive') return '语音交互';
      if (bt === 'video_gen') return '视频生成';
      return '文本生成';
    },
    onRecBusinessTypeChange() {
      const bt = this.recForm.business_type || 'text_gen';
      if (!this.recForm.workload_profile) this.recForm.workload_profile = {};
      if (!this.recForm.sla_targets) this.recForm.sla_targets = {};
      if (bt === 'image_gen') {
        if (!this.recForm.workload_profile.resolution || this.recForm.workload_profile.resolution === '720P') {
          this.recForm.workload_profile.resolution = '1024x1024';
        }
        if (!this.recForm.workload_profile.steps) this.recForm.workload_profile.steps = 28;
        if (!this.recForm.workload_profile.batch_images) this.recForm.workload_profile.batch_images = 1;
        if (!this.recForm.sla_targets.e2e_latency_s) this.recForm.sla_targets.e2e_latency_s = 5;
        if (!this.recForm.sla_targets.images_per_min) this.recForm.sla_targets.images_per_min = 12;
      } else if (bt === 'audio_interactive') {
        if (!this.recForm.workload_profile.input_audio_sec) this.recForm.workload_profile.input_audio_sec = 10;
        if (!this.recForm.workload_profile.output_audio_sec) this.recForm.workload_profile.output_audio_sec = 15;
        if (!this.recForm.sla_targets.ttfa_ms) this.recForm.sla_targets.ttfa_ms = 300;
        if (!this.recForm.sla_targets.rtf) this.recForm.sla_targets.rtf = 0.5;
        if (this.recForm.sla_targets.qps === undefined) this.recForm.sla_targets.qps = 10;
      } else if (bt === 'video_gen') {
        if (!this.recForm.workload_profile.resolution || this.recForm.workload_profile.resolution === '1024x1024') {
          this.recForm.workload_profile.resolution = '720P';
        }
        if (!this.recForm.workload_profile.video_duration_s) this.recForm.workload_profile.video_duration_s = 5;
        if (!this.recForm.workload_profile.steps) this.recForm.workload_profile.steps = 50;
        if (!this.recForm.sla_targets.e2e_latency_s) this.recForm.sla_targets.e2e_latency_s = 30;
        if (!this.recForm.sla_targets.videos_per_min) this.recForm.sla_targets.videos_per_min = 2;
      }
    },
    onRecModelQueryChange() {
      const q = String(this.recForm.model_query || '').toLowerCase();
      if (!q) return;
      if (q.includes('flux') || q.includes('sdxl') || q.includes('qwen-image') || q.includes('kolors')) {
        this.recForm.business_type = 'image_gen';
        this.onRecBusinessTypeChange();
      } else if (q.includes('omni') || q.includes('cosyvoice') || q.includes('whisper') || q.includes('tts') || q.includes('asr')) {
        this.recForm.business_type = 'audio_interactive';
        this.onRecBusinessTypeChange();
      } else if (q.includes('wan') || q.includes('cogvideo') || q.includes('hunyuanvideo')) {
        this.recForm.business_type = 'video_gen';
        this.onRecBusinessTypeChange();
      }
    },
    formatBaselineWorkload(b) {
      if (!b) return '—';
      const bt = b.business_type || 'text_gen';
      const wp = b.workload_profile || {};
      if (bt === 'image_gen') {
        const parts = [];
        if (wp.resolution) parts.push(wp.resolution);
        if (wp.steps) parts.push(`${wp.steps}步`);
        if (wp.batch_images > 1) parts.push(`Batch ${wp.batch_images}`);
        return parts.join(' · ') || '—';
      }
      if (bt === 'audio_interactive') {
        if (wp.input_audio_sec || wp.output_audio_sec) {
          return `${wp.input_audio_sec || 0}s → ${wp.output_audio_sec || 0}s`;
        }
        return '—';
      }
      if (bt === 'video_gen') {
        const parts = [];
        if (wp.resolution) parts.push(wp.resolution);
        if (wp.video_duration_s) parts.push(`${wp.video_duration_s}s`);
        if (wp.steps) parts.push(`${wp.steps}步`);
        return parts.join(' · ') || '—';
      }
      return `${b.input_len_avg || 0} / ${b.output_len_avg || 0}`;
    },
    formatBaselineSLA(b) {
      if (!b) return [];
      const bt = b.business_type || 'text_gen';
      const st = b.sla_targets || {};
      const sa = b.sla_achieved || {};
      const lines = [];
      if (bt === 'image_gen') {
        if (sa.e2e_latency_s > 0 || st.e2e_latency_s > 0) {
          lines.push({
            label: 'E2E',
            achieved: sa.e2e_latency_s > 0 ? `${sa.e2e_latency_s}s` : '—',
            target: st.e2e_latency_s > 0 ? `≤ ${st.e2e_latency_s}s` : '',
            fail: !!(sa.e2e_latency_s > 0 && st.e2e_latency_s > 0 && sa.e2e_latency_s > st.e2e_latency_s)
          });
        }
        if (sa.images_per_min > 0 || st.images_per_min > 0) {
          lines.push({
            label: '吞吐',
            achieved: sa.images_per_min > 0 ? `${sa.images_per_min} img/min` : '—',
            target: st.images_per_min > 0 ? `≥ ${st.images_per_min} img/min` : '',
            fail: !!(sa.images_per_min > 0 && st.images_per_min > 0 && sa.images_per_min < st.images_per_min)
          });
        }
        return lines;
      }
      if (bt === 'audio_interactive') {
        if (sa.ttfa_ms > 0 || st.ttfa_ms > 0) {
          lines.push({
            label: 'TTFA',
            achieved: sa.ttfa_ms > 0 ? `${sa.ttfa_ms}ms` : '—',
            target: st.ttfa_ms > 0 ? `≤ ${st.ttfa_ms}ms` : '',
            fail: !!(sa.ttfa_ms > 0 && st.ttfa_ms > 0 && sa.ttfa_ms > st.ttfa_ms)
          });
        }
        if (sa.rtf > 0 || st.rtf > 0) {
          lines.push({
            label: 'RTF',
            achieved: sa.rtf > 0 ? `${sa.rtf}` : '—',
            target: st.rtf > 0 ? `≤ ${st.rtf}` : '< 1.0',
            fail: !!(sa.rtf >= 1.0 || (sa.rtf > 0 && st.rtf > 0 && sa.rtf > st.rtf))
          });
        }
        if (sa.qps > 0 || st.qps > 0) {
          lines.push({
            label: 'QPS',
            achieved: sa.qps > 0 ? `${sa.qps}` : '—',
            target: st.qps > 0 ? `≥ ${st.qps}` : '',
            fail: !!(sa.qps > 0 && st.qps > 0 && sa.qps < st.qps)
          });
        }
        return lines;
      }
      if (bt === 'video_gen') {
        if (sa.e2e_latency_s > 0 || st.e2e_latency_s > 0) {
          lines.push({
            label: 'E2E',
            achieved: sa.e2e_latency_s > 0 ? `${sa.e2e_latency_s}s` : '—',
            target: st.e2e_latency_s > 0 ? `≤ ${st.e2e_latency_s}s` : '',
            fail: !!(sa.e2e_latency_s > 0 && st.e2e_latency_s > 0 && sa.e2e_latency_s > st.e2e_latency_s)
          });
        }
        if (sa.videos_per_min > 0 || st.videos_per_min > 0) {
          lines.push({
            label: '吞吐',
            achieved: sa.videos_per_min > 0 ? `${sa.videos_per_min} vid/min` : '—',
            target: st.videos_per_min > 0 ? `≥ ${st.videos_per_min} vid/min` : '',
            fail: !!(sa.videos_per_min > 0 && st.videos_per_min > 0 && sa.videos_per_min < st.videos_per_min)
          });
        }
        return lines;
      }
      if (b.ttft_p90_ms > 0 || b.target_ttft_ms > 0) {
        lines.push({
          label: 'TTFT',
          achieved: b.ttft_p90_ms > 0 ? `${b.ttft_p90_ms}ms` : '—',
          target: b.target_ttft_ms > 0 ? `≤ ${b.target_ttft_ms}ms` : '',
          fail: !!(b.ttft_p90_ms > 0 && b.target_ttft_ms > 0 && b.ttft_p90_ms > b.target_ttft_ms)
        });
      }
      if (b.tpot_p90_ms > 0 || b.target_tpot_ms > 0) {
        lines.push({
          label: 'TPOT',
          achieved: b.tpot_p90_ms > 0 ? `${b.tpot_p90_ms}ms` : '—',
          target: b.target_tpot_ms > 0 ? `≤ ${b.target_tpot_ms}ms` : '',
          fail: !!(b.tpot_p90_ms > 0 && b.target_tpot_ms > 0 && b.tpot_p90_ms > b.target_tpot_ms)
        });
      }
      return lines;
    },
    maturityLabel(m) {
      if (m === 'Verified-Prod') return '商用验证';
      if (m === 'Verified-Lab') return 'POC验证';
      if (m === 'Draft') return '调优中';
      return m || '—';
    },
    deployModeLabel(mode) {
      if (mode === 'PD-Memcache') return 'PD分离 + KV池化';
      if (mode === 'Colocated') return 'PD混合';
      return 'PD分离';
    },
    publishStatusLabel(s) {
      return s === 'published' ? '已发布' : '未发布';
    },
    formatDate(iso) {
      if (!iso) return '—';
      return String(iso).slice(0, 10);
    },
    onNewBlMaturityChange() {
      if (this.newBlForm.maturity === 'Draft') {
        this.newBlForm.publish_status = 'unpublished';
      }
    },
    l1BadgeClass(status) {
      if (status === 'PASS') return 'badge-green';
      if (status === 'WARN') return 'badge-amber';
      return 'badge-red';
    },
    l1StatusLabel(status) {
      if (status === 'PASS') return '预检通过 (PASS)';
      if (status === 'WARN') return '需注意显存余量 (WARN)';
      return '硬约束拦截 (BLOCKED)';
    },
    l1MeterPct(val, total) {
      if (!total || total <= 0 || !val || val <= 0) return 0;
      return Math.min(100, Math.round((val / total) * 1000) / 10);
    },
    async rerenderActiveRecipe() {
      if (!this.selectedCandidate) return;
      await this.selectCandidate(this.selectedCandidate);
      this.showToast('已按最新机房参数与约束重新渲染部署脚本');
    },
    openCompareModal() {
      if (this.selectedRecCompareIds.length < 2) {
        this.showToast('请至少勾选 2 个寻优方案进行横向对比');
        return;
      }
      this.showCompareModal = true;
    },

    async openBaselineDetail(id, tab = 'overview') {
      this.detailTab = tab;
      this.detailStep = tab === 'deliverables' ? 3 : 1;
      this.detailBaseline = await this.apiFetch('/api/v1/baselines/' + id);
      this.detailDeliverableTab = this.isDetailPDDisagg ? 'prefill' : 'colocated';
    },

    async openEditBaselineModal(id) {
      const b = await this.apiFetch('/api/v1/baselines/' + id);
      if (window.ModelRegistryStore) {
        this.registrySnapshot = window.ModelRegistryStore.load();
      }
      const profile = b.profile_json ? (typeof b.profile_json === 'string' ? JSON.parse(b.profile_json || '{}') : b.profile_json) : {};
      const dhc = b.deploy_hardware_config || {
        deploy_form: 'node',
        nodes: b.node_count || 1,
        cards_per_node: b.npus_per_node || 8,
        total_cards: b.total_npus || 8,
        interconnect_type: b.interconnect || 'HCCS',
        inter_node_network: 'RoCE v2 400G',
        host_ddr_gb: b.host_dram_gb || 0
      };
      const pc = b.parallel_config || {};
      const baseTs = this.emptyNewBlForm().topology_spec;
      const hydratedTs = profile.topology_spec
        ? { ...baseTs, ...profile.topology_spec }
        : {
            ...baseTs,
            p_tp: (pc.prefill && pc.prefill.tp) || baseTs.p_tp,
            p_dp: (pc.prefill && pc.prefill.dp) || baseTs.p_dp,
            p_pp: (pc.prefill && pc.prefill.pp) || baseTs.p_pp,
            p_ep: (pc.prefill && pc.prefill.ep) || baseTs.p_ep,
            p_pcp: (pc.prefill && pc.prefill.pcp) || baseTs.p_pcp,
            d_tp: (pc.decode && pc.decode.tp) || baseTs.d_tp,
            d_dp: (pc.decode && pc.decode.dp) || baseTs.d_dp,
            d_pp: (pc.decode && pc.decode.pp) || baseTs.d_pp,
            d_ep: (pc.decode && pc.decode.ep) || baseTs.d_ep,
            c_tp: (pc.colocated && pc.colocated.tp) || baseTs.c_tp,
            c_dp: (pc.colocated && pc.colocated.dp) || baseTs.c_dp,
            c_pp: (pc.colocated && pc.colocated.pp) || baseTs.c_pp,
            c_ep: (pc.colocated && pc.colocated.ep) || baseTs.c_ep
          };
      this.editingBaselineId = b.id;
      const rawEng = String(b.engine_name || 'vLLM').trim();
      const normEng = (rawEng === 'vLLM-Ascend' || rawEng === 'vllm-ascend' || rawEng === 'vllm-omni')
        ? 'vLLM'
        : ((rawEng === 'SGLang-Ascend' || rawEng === 'sglang-ascend') ? 'SGLang' : rawEng);
      this.newBlForm = {
        ...this.emptyNewBlForm(),
        ...b,
        business_type: b.business_type || 'text_gen',
        workload_profile: {
          ...this.emptyNewBlForm().workload_profile,
          ...(b.workload_profile || {})
        },
        sla_targets: {
          ...this.emptyNewBlForm().sla_targets,
          ...(b.sla_targets || {})
        },
        sla_achieved: {
          ...this.emptyNewBlForm().sla_achieved,
          ...(b.sla_achieved || {})
        },
        kv_pool_enabled: b.deploy_mode === 'PD-Memcache' || !!(pc && pc.kv_pool_enabled),
        publish_status: b.publish_status || (b.maturity === 'Draft' ? 'unpublished' : 'published'),
        reuse_scope: b.reuse_scope || 'general',
        customer_name: b.customer_name || '其它',
        engine_name: normEng,
        model_name: b.model_name || '',
        artifact_key: b.model_variant || '',
        deploy_hardware_config: { ...dhc },
        topology_spec: hydratedTs,
        sla_req_custom: Array.isArray(profile.sla_requirements_custom) ? profile.sla_requirements_custom : [],
        sla_res_custom: Array.isArray(profile.sla_results_custom) ? profile.sla_results_custom : [],
        practice: {
          ...this.emptyNewBlForm().practice,
          ...(profile.practice || {}),
          host_requirements: {
            ...this.emptyNewBlForm().practice.host_requirements,
            ...((profile.practice && profile.practice.host_requirements) || {})
          },
          preflight_script_url: (profile.practice && profile.practice.preflight_script_url) || '',
          preflight_script_name: (profile.practice && profile.practice.preflight_script_name) || '',
          verify_attachments: Array.isArray(profile.practice && profile.practice.verify_attachments) ? [...profile.practice.verify_attachments] : [],
          verify_script_url: (profile.practice && profile.practice.verify_script_url) || '',
          manual_attachments: Array.isArray(profile.practice && profile.practice.manual_attachments) ? [...profile.practice.manual_attachments] : [],
          manual_doc_url: (profile.practice && profile.practice.manual_doc_url) || '',
          proxy_interface_docs: Array.isArray(profile.practice && profile.practice.proxy_interface_docs) ? [...profile.practice.proxy_interface_docs] : [],
          proxy_interface_doc_url: (profile.practice && profile.practice.proxy_interface_doc_url) || '',
          role_specs: {
            prefill: this.hydrateRoleSpec('prefill', profile.practice, pc),
            decode: this.hydrateRoleSpec('decode', profile.practice, pc),
            colocated: this.hydrateRoleSpec('colocated', profile.practice, pc)
          }
        }
      };
      const pSaved = profile.practice || {};
      const inferredSame = (!pSaved.prefill_image && !pSaved.decode_image) || (pSaved.prefill_image === pSaved.decode_image && pSaved.prefill_weight_uri === pSaved.decode_weight_uri);
      this.newBlForm.practice.pd_same_artifacts = pSaved.pd_same_artifacts !== undefined ? !!pSaved.pd_same_artifacts : inferredSame;
      ['prefill', 'decode', 'colocated'].forEach(r => {
        const rs = this.roleSpec(r);
        if (!String(this.newBlForm.practice[r + '_node_config'] || '').trim()) {
          if (rs && (rs.engine_args_text || rs.max_model_len || rs.max_num_seqs)) {
            this.newBlForm.practice[r + '_node_config'] = this.renderRoleStartupScriptPreview(r);
          }
        }
        if ((!Array.isArray(rs.config_items) || !rs.config_items.length) && String(this.newBlForm.practice[r + '_node_config'] || '').trim()) {
          this.scriptToConfigItems(r);
          if (rs.config_items.length) {
            rs.view_mode = 'items';
          }
        }
      });
      if ((!Array.isArray(this.newBlForm.practice.deploy_env_items) || !this.newBlForm.practice.deploy_env_items.length) && String(this.newBlForm.practice.deploy_config || '').trim()) {
        this.clusterEnvScriptToItems();
      }
      const legacyDefaults = {
        prefill_docker_args: 'docker run -itd --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:/models:ro {{IMAGE_URI}} bash',
        decode_docker_args: 'docker run -itd --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:/models:ro {{IMAGE_URI}} bash',
        proxy_docker_args: 'docker run -itd --net=host {{IMAGE_URI}} bash',
        memcache_docker_args: 'docker run -itd --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver {{IMAGE_URI}} bash',
        colocated_docker_args: 'docker run -itd --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:/models:ro {{IMAGE_URI}} bash'
      };
      const savedContainerCfgs = (pSaved && pSaved.container_configs && typeof pSaved.container_configs === 'object') ? pSaved.container_configs : {};
      const hydratedContainerCfgs = {};
      ['prefill', 'decode', 'proxy', 'memcache', 'colocated'].forEach(role => {
        const legacyKey = role + '_docker_args';
        const legacyVal = String(this.newBlForm.practice[legacyKey] || '').trim();
        const isLegacyNorm = (s) => String(s || '').replace(/\s+/g, ' ').trim();
        const isLegacyDefault = !legacyVal || isLegacyNorm(legacyVal) === isLegacyNorm(legacyDefaults[legacyKey]);
        if (savedContainerCfgs[role] && typeof savedContainerCfgs[role] === 'object') {
          const src = savedContainerCfgs[role];
          hydratedContainerCfgs[role] = {
            view_mode: src.view_mode === 'script' ? 'script' : 'items',
            custom_override: !!src.custom_override,
            extra_items: Array.isArray(src.extra_items) ? src.extra_items.map(it => ({ key: String((it && it.key) || ''), value: String((it && it.value) || '') })) : [],
            custom_script: String(src.custom_script || '')
          };
        } else if (!isLegacyDefault) {
          const normalized = /^docker\s+run\b/i.test(legacyVal) ? legacyVal : ('docker run -itd ' + legacyVal);
          hydratedContainerCfgs[role] = {
            view_mode: 'script',
            custom_override: true,
            extra_items: [],
            custom_script: normalized
          };
        } else {
          hydratedContainerCfgs[role] = this.defaultContainerConfig();
        }
        this.newBlForm.practice[legacyKey] = hydratedContainerCfgs[role].custom_override ? hydratedContainerCfgs[role].custom_script : '';
      });
      this.newBlForm.practice.container_configs = hydratedContainerCfgs;
      if (pSaved.pd_same_container !== undefined) {
        this.newBlForm.practice.pd_same_container = !!pSaved.pd_same_container;
      } else {
        const pCfg = JSON.stringify({ o: hydratedContainerCfgs.prefill.custom_override, e: hydratedContainerCfgs.prefill.extra_items, s: hydratedContainerCfgs.prefill.custom_script });
        const dCfg = JSON.stringify({ o: hydratedContainerCfgs.decode.custom_override, e: hydratedContainerCfgs.decode.extra_items, s: hydratedContainerCfgs.decode.custom_script });
        this.newBlForm.practice.pd_same_container = pCfg === dCfg;
      }
      this.syncInheritedSlaMetrics();
      if (!this.newBlForm.card_id && this.hardwareList.length) {
        const matchedCard = this.hardwareList.find(h => h.chip_model === b.chip_model);
        if (matchedCard) this.newBlForm.card_id = matchedCard.id;
      }
      this.newBlStep = 1;
      this.newBlDeliverableTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      this.activeContainerTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      this.showAddSlaReq = false;
      this.showAddSlaRes = false;
      this.showPreflightEditor = false;
      this.showNewBaselineModal = true;
    },

    async deleteBaseline(b) {
      if (!confirm(`确认永久删除场景基线「${b.code}」(${b.title})？其关联交付件与验证记录将一并清理。`)) return;
      try {
        await this.apiFetch('/api/v1/baselines/' + b.id, { method: 'DELETE' });
        if (Array.isArray(this.selectedRecCompareIds)) {
          this.selectedRecCompareIds = this.selectedRecCompareIds.filter(id => id !== 'bl-' + b.id);
        }
        if (this.detailBaseline && this.detailBaseline.id === b.id) {
          this.detailBaseline = null;
        }
        this.showToast('已删除场景基线：' + b.code);
        await this.refreshAll();
      } catch (e) {
        this.showToast('删除失败: ' + e.message);
      }
    },

    jumpRecommendForModel(m) {
      this.recForm.model_query = m.name;
      this.activeView = 'recommend';
      this.runRecommend();
    },
    jumpRecommendByName(name) {
      this.recForm.model_query = name;
      this.activeView = 'recommend';
      this.runRecommend();
    },
    openModelRegistry(subPage) {
      this.modelRegistryPage = subPage;
      this.modelRegistryNavToken++;
      this.activeView = 'models';
    },
    switchModelRegistryPage(target) {
      this.modelRegistryPage = target;
      this.modelRegistryNavToken++;
    },

    async loadDeliverablesForSelected() {
      if (!this.selectedDelBaselineID) return;
      this.currentDeliverables = await this.apiFetch('/api/v1/baselines/' + this.selectedDelBaselineID + '/deliverables');
    },

    openAddDeliverableModal(baselineId) {
      if (baselineId) this.selectedDelBaselineID = baselineId;
      this.delForm = { id: 0, category: 'startup_prefill', title: '', filename: '', format: 'bash', description: '', content: '' };
      this.showDelModal = true;
    },
    editDeliverable(d) {
      this.selectedDelBaselineID = d.baseline_id;
      this.delForm = { ...d };
      this.showDelModal = true;
    },
    async submitDeliverable() {
      if (!this.delForm.title.trim() || !this.delForm.filename.trim()) {
        this.showToast('请填写交付件标题与文件名');
        return;
      }
      try {
        if (this.delForm.id) {
          await this.apiFetch('/api/v1/deliverables/' + this.delForm.id, {
            method: 'PUT', body: JSON.stringify(this.delForm)
          });
          this.showToast('交付件已更新');
        } else {
          await this.apiFetch('/api/v1/baselines/' + this.selectedDelBaselineID + '/deliverables', {
            method: 'POST', body: JSON.stringify(this.delForm)
          });
          this.showToast('交付件已新增');
        }
        this.showDelModal = false;
        if (this.detailBaseline && this.detailBaseline.id === this.selectedDelBaselineID) {
          this.detailBaseline = await this.apiFetch('/api/v1/baselines/' + this.detailBaseline.id);
        }
        await this.refreshAll();
      } catch (e) {
        this.showToast('保存失败: ' + e.message);
      }
    },
    async deleteDeliverable(id) {
      if (!confirm('确认删除该交付件？')) return;
      try {
        await this.apiFetch('/api/v1/deliverables/' + id, { method: 'DELETE' });
        this.showToast('交付件已删除');
        if (this.detailBaseline) {
          this.detailBaseline = await this.apiFetch('/api/v1/baselines/' + this.detailBaseline.id);
        }
        await this.refreshAll();
      } catch (e) {
        this.showToast('删除失败: ' + e.message);
      }
    },

    openForkModal(b, validationRun = null) {
      this.forkParent = b;
      this.forkForm = {
        new_code: b.code + '-V2',
        new_title: b.title + ' (二次优化版)',
        new_version: 'v2.2',
        maturity: 'Verified-Prod',
        owner_fde: b.owner_fde || 'Ascend FDE',
        project_source: validationRun ? validationRun.project_name : '',
        optimization_diff: validationRun ? validationRun.notes : '',
        chip_model: validationRun ? validationRun.target_chip : b.chip_model,
        ttft_p90_ms: validationRun ? validationRun.measured_ttft_p90_ms : b.ttft_p90_ms,
        tpot_p90_ms: validationRun ? validationRun.measured_tpot_p90_ms : b.tpot_p90_ms,
        total_throughput_tps: validationRun ? validationRun.measured_throughput_tps : b.total_throughput_tps,
        validation_run_id: validationRun ? validationRun.id : null
      };
      this.showForkModal = true;
    },
    async submitFork() {
      try {
        await this.apiFetch('/api/v1/baselines/' + this.forkParent.id + '/fork', {
          method: 'POST', body: JSON.stringify(this.forkForm)
        });
        this.showForkModal = false;
        this.showToast('已成功派生新一代优化基线并继承交付件！');
        await this.refreshAll();
        this.activeView = 'baselines';
      } catch (e) {
        this.showToast('派生失败: ' + e.message);
      }
    },

    openValidationFromRecipe() {
      if (!this.selectedCandidate) return;
      const b = this.selectedCandidate.baseline;
      this.valForm = {
        baseline_id: b.id,
        project_name: '',
        tester: '',
        target_chip: this.recForm.chip_model || b.chip_model,
        target_nodes: this.recForm.node_count || b.node_count,
        target_npus: this.recForm.total_npus || b.total_npus,
        workload_desc: `${this.recForm.input_len} input + ${this.recForm.output_len} output @ concurrency ${this.recForm.concurrency || b.concurrency}`,
        target_ttft_ms: this.recForm.target_ttft_ms || b.ttft_p90_ms,
        target_tpot_ms: this.recForm.target_tpot_ms || b.tpot_p90_ms,
        measured_ttft_p90_ms: b.ttft_p90_ms,
        measured_tpot_p90_ms: b.tpot_p90_ms,
        measured_throughput_tps: b.total_throughput_tps,
        accuracy_pass: true,
        notes: ''
      };
      this.showValidationModal = true;
    },
    openNewValidationModal() {
      if (this.baselines.length && !this.valForm.baseline_id) {
        this.valForm.baseline_id = this.baselines[0].id;
      }
      this.showValidationModal = true;
    },
    openValidationForBaseline(b) {
      this.valForm = {
        baseline_id: b.id,
        project_name: '',
        tester: '',
        target_chip: b.chip_model,
        target_nodes: b.node_count || 1,
        target_npus: b.total_npus || 8,
        workload_desc: `${b.input_len_avg} input + ${b.output_len_avg} output @ concurrency ${b.concurrency || 32}`,
        target_ttft_ms: b.target_ttft_ms || b.ttft_p90_ms,
        target_tpot_ms: b.target_tpot_ms || b.tpot_p90_ms,
        measured_ttft_p90_ms: b.ttft_p90_ms,
        measured_tpot_p90_ms: b.tpot_p90_ms,
        measured_throughput_tps: b.total_throughput_tps,
        accuracy_pass: true,
        notes: ''
      };
      this.showValidationModal = true;
    },
    async submitValidation() {
      if (!this.valForm.project_name || !this.valForm.project_name.trim()) {
        this.showToast('请填写验证项目名称');
        return;
      }
      try {
        const res = await this.apiFetch('/api/v1/validations', {
          method: 'POST', body: JSON.stringify(this.valForm)
        });
        this.showValidationModal = false;
        this.showToast('验证记录已提交，自动判定结果: ' + res.sla_verdict);
        await this.refreshAll();
        if (this.detailBaseline && this.detailBaseline.id === this.valForm.baseline_id) {
          this.detailBaseline = await this.apiFetch('/api/v1/baselines/' + this.detailBaseline.id);
          this.detailTab = 'validations';
        }
      } catch (e) {
        this.showToast('提交失败: ' + e.message);
      }
    },
    async promoteValidationToBaseline(v) {
      const parent = this.baselines.find(b => b.id === v.baseline_id);
      if (!parent) return;
      this.openForkModal(parent, v);
    },

    defaultRoleSpec(role) {
      return {
        start_mode: 'structured',
        view_mode: 'items',
        config_items: [],
        raw_preamble: '',
        launch_cmd: '',
        shm_size: '${SHM_SIZE}',
        net_mode: 'host',
        mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
        max_model_len: 32768,
        max_num_seqs: 64,
        gpu_memory_utilization: role === 'decode' ? 0.92 : 0.90,
        enable_prefix_cache: role !== 'decode',
        enable_chunked_prefill: role === 'prefill',
        enable_spec_decode: role === 'decode',
        spec_tokens: 5,
        enable_eplb: false,
        engine_args_text: '--trust-remote-code',
        role_env_text: ''
      };
    },
    hydrateRoleSpec(role, practice, pc) {
      const def = this.defaultRoleSpec(role);
      const saved = (practice && practice.role_specs && practice.role_specs[role]) || null;
      const rc = (pc && pc[role]) || {};
      if (saved) {
        return { ...def, ...saved };
      }
      const hasLegacyScript = !!(practice && String(practice[role + '_node_config'] || '').trim());
      return {
        ...def,
        start_mode: hasLegacyScript ? 'script' : 'structured',
        max_model_len: rc.max_model_len || def.max_model_len,
        max_num_seqs: rc.max_num_seqs || def.max_num_seqs,
        gpu_memory_utilization: rc.gpu_memory_utilization || def.gpu_memory_utilization,
        enable_spec_decode: rc.enable_spec_decode !== undefined ? !!rc.enable_spec_decode : def.enable_spec_decode,
        spec_tokens: rc.spec_tokens || def.spec_tokens,
        enable_eplb: !!rc.enable_eplb,
        enable_prefix_cache: (pc && pc.enable_prefix_cache !== undefined) ? !!pc.enable_prefix_cache : def.enable_prefix_cache
      };
    },
    roleSpec(role) {
      if (!this.newBlForm.practice.role_specs) {
        this.newBlForm.practice.role_specs = {
          prefill: this.defaultRoleSpec('prefill'),
          decode: this.defaultRoleSpec('decode'),
          colocated: this.defaultRoleSpec('colocated')
        };
      }
      if (!this.newBlForm.practice.role_specs[role]) {
        this.newBlForm.practice.role_specs[role] = this.defaultRoleSpec(role);
      }
      const rs = this.newBlForm.practice.role_specs[role];
      if (!Array.isArray(rs.config_items)) rs.config_items = [];
      if (!rs.view_mode) rs.view_mode = 'items';
      if (rs.raw_preamble === undefined) rs.raw_preamble = '';
      if (rs.launch_cmd === undefined) rs.launch_cmd = '';
      return rs;
    },
    roleParallelBadge(role) {
      const ts = (this.newBlForm && this.newBlForm.topology_spec) || {};
      if (role === 'prefill') {
        return `TP=${ts.p_tp || 1} · DP=${ts.p_dp || 1} · PP=${ts.p_pp || 1} · EP=${ts.p_ep || 1}${ts.p_pcp > 1 ? ' · PCP=' + ts.p_pcp : ''}`;
      }
      if (role === 'decode') {
        return `TP=${ts.d_tp || 1} · DP=${ts.d_dp || 1} · PP=${ts.d_pp || 1} · EP=${ts.d_ep || 1}`;
      }
      return `TP=${ts.c_tp || 1} · DP=${ts.c_dp || 1} · PP=${ts.c_pp || 1} · EP=${ts.c_ep || 1}`;
    },
    buildRoleDockerCmd(role) {
      const rs = this.roleSpec(role);
      const net = (rs.net_mode || 'host').trim();
      const shm = (rs.shm_size || '${SHM_SIZE}').trim();
      const mounts = String(rs.mounts_text || '').split('\n').map(s => s.trim()).filter(Boolean);
      const parts = ['docker run -itd', `--net=${net}`];
      if (shm) parts.push(`--shm-size=${shm}`);
      mounts.forEach(m => parts.push(`-v ${m}`));
      parts.push('{{IMAGE_URI}} bash');
      return parts.join(' ');
    },
    renderRoleStartupScriptPreview(role) {
      const rs = this.roleSpec(role);
      const ts = (this.newBlForm && this.newBlForm.topology_spec) || {};
      const eng = String(this.newBlForm.engine_name || 'vLLM').toLowerCase();
      const quant = String(this.newBlForm.quantization || '').toLowerCase();
      const tp = role === 'prefill' ? (ts.p_tp || 1) : (role === 'decode' ? (ts.d_tp || 1) : (ts.c_tp || 1));
      const dp = role === 'prefill' ? (ts.p_dp || 1) : (role === 'decode' ? (ts.d_dp || 1) : (ts.c_dp || 1));
      const pp = role === 'prefill' ? (ts.p_pp || 1) : (role === 'decode' ? (ts.d_pp || 1) : (ts.c_pp || 1));
      const ep = role === 'prefill' ? (ts.p_ep || 1) : (role === 'decode' ? (ts.d_ep || 1) : (ts.c_ep || 1));
      const served = (this.newBlForm.model_name || 'model').toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
      const lines = ['#!/usr/bin/env bash', 'set -euo pipefail', ''];
      String(rs.role_env_text || '').split('\n').map(s => s.trim()).filter(Boolean).forEach(line => {
        lines.push(line.startsWith('export ') ? line : `export ${line}`);
      });
      if (String(rs.role_env_text || '').trim()) lines.push('');
      const extraArgs = String(rs.engine_args_text || '').split('\n').map(s => s.trim()).filter(Boolean);
      if (eng.includes('sglang')) {
        const flags = [
          '--model-path /models',
          `--served-model-name "${served}"`,
          '--host 0.0.0.0 --port "${SERVICE_PORT}"',
          `--tp-size ${tp}`
        ];
        if (dp > 1) flags.push(`--dp-size ${dp}`);
        if (ep > 1) flags.push(`--ep-size ${ep}`);
        if (rs.max_model_len) flags.push(`--context-length ${rs.max_model_len}`);
        if (rs.max_num_seqs) flags.push(`--max-running-requests ${rs.max_num_seqs}`);
        if (rs.gpu_memory_utilization) flags.push(`--mem-fraction-static ${rs.gpu_memory_utilization}`);
        if (quant && !quant.includes('bf16') && !quant.includes('fp16')) flags.push(`--quantization "${quant}"`);
        flags.push(rs.enable_prefix_cache ? '--enable-radix-cache' : '--disable-radix-cache');
        extraArgs.forEach(a => flags.push(a));
        lines.push('python3 -m sglang.launch_server \\\n  ' + flags.join(' \\\n  '));
      } else if (eng.includes('mindie')) {
        lines.push('export MINDIE_MODEL_PATH="/models"');
        lines.push(`export MINDIE_MODEL_NAME="${served}"`);
        lines.push(`export MINDIE_TP_SIZE=${tp}`);
        lines.push(`export MINDIE_DP_SIZE=${dp}`);
        lines.push('mindieservice_daemon' + (extraArgs.length ? ' \\\n  ' + extraArgs.join(' \\\n  ') : ''));
      } else {
        const flags = [
          '/models',
          `--served-model-name "${served}"`,
          '--host 0.0.0.0 --port "${SERVICE_PORT}"',
          `--tensor-parallel-size ${tp}`
        ];
        if (dp > 1) flags.push(`--data-parallel-size ${dp} --data-parallel-size-local ${dp}`);
        if (pp > 1) flags.push(`--pipeline-parallel-size ${pp}`);
        if (ep > 1) flags.push('--enable-expert-parallel');
        if (rs.max_model_len) flags.push(`--max-model-len ${rs.max_model_len}`);
        if (rs.max_num_seqs) flags.push(`--max-num-seqs ${rs.max_num_seqs}`);
        if (rs.gpu_memory_utilization) flags.push(`--gpu-memory-utilization ${rs.gpu_memory_utilization}`);
        if (quant && !quant.includes('bf16') && !quant.includes('fp16')) flags.push(`--quantization "${quant}"`);
        if (rs.enable_prefix_cache) flags.push('--enable-prefix-caching');
        if (rs.enable_chunked_prefill) flags.push('--enable-chunked-prefill');
        if (rs.enable_spec_decode && rs.spec_tokens > 0) {
          flags.push(`--speculative-config '{"method":"mtp","num_speculative_tokens":${rs.spec_tokens}}'`);
        }
        extraArgs.forEach(a => flags.push(a));
        lines.push('vllm serve \\\n  ' + flags.join(' \\\n  '));
      }
      return lines.join('\n');
    },
    syncPDSameArtifacts() {
      const p = this.newBlForm && this.newBlForm.practice;
      if (!p) return;
      if (this.isNewBlPDDisagg && p.pd_same_artifacts) {
        p.decode_image = p.prefill_image || '';
        p.decode_weight_mode = p.prefill_weight_mode || 'registry';
        p.decode_weight_uri = p.prefill_weight_uri || '';
        p.decode_custom_weight_label = p.prefill_custom_weight_label || '';
        p.decode_custom_quant = p.prefill_custom_quant || '';
      }
      this.syncQuantizationFromWeights();
    },
    syncQuantizationFromWeights() {
      const p = this.newBlForm && this.newBlForm.practice;
      if (!p) return;
      const resolveRoleQuant = (role) => {
        const mode = p[role + '_weight_mode'] || 'registry';
        const uri = p[role + '_weight_uri'] || '';
        if (mode === 'custom') {
          return String(p[role + '_custom_quant'] || '').trim();
        }
        const art = this.findArtifactByUri(uri);
        if (art && art.quantization) {
          return String(art.quantization).trim();
        }
        return String(p[role + '_custom_quant'] || '').trim();
      };
      if (this.isNewBlPDDisagg) {
        if (p.pd_same_artifacts) {
          const q = resolveRoleQuant('prefill');
          if (q) this.newBlForm.quantization = q;
        } else {
          const pQ = resolveRoleQuant('prefill');
          const dQ = resolveRoleQuant('decode');
          if (pQ && dQ) {
            this.newBlForm.quantization = pQ === dQ ? pQ : `P:${pQ} / D:${dQ}`;
          } else if (pQ || dQ) {
            this.newBlForm.quantization = pQ || dQ;
          }
        }
      } else {
        const cQ = resolveRoleQuant('colocated');
        if (cQ) this.newBlForm.quantization = cQ;
      }
    },
    getEngineConfigCatalog(kindFilter) {
      const eng = String((this.newBlForm && this.newBlForm.engine_name) || 'vLLM').toLowerCase();
      let list = [];
      if (eng.includes('sglang')) {
        list = [
          { key: '--tp-size', kind: 'arg', is_flag: false, defaultVal: '8', desc: '张量并行度 (Tensor Parallel)' },
          { key: '--dp-size', kind: 'arg', is_flag: false, defaultVal: '1', desc: '数据并行度 (Data Parallel)' },
          { key: '--ep-size', kind: 'arg', is_flag: false, defaultVal: '8', desc: '专家并行度 (Expert Parallel)' },
          { key: '--pp-size', kind: 'arg', is_flag: false, defaultVal: '1', desc: '流水线并行度 (Pipeline Parallel)' },
          { key: '--context-length', kind: 'arg', is_flag: false, defaultVal: '32768', desc: '最大上下文长度' },
          { key: '--max-running-requests', kind: 'arg', is_flag: false, defaultVal: '64', desc: '最大并发运行请求数' },
          { key: '--mem-fraction-static', kind: 'arg', is_flag: false, defaultVal: '0.90', desc: '静态显存占比' },
          { key: '--chunked-prefill-size', kind: 'arg', is_flag: false, defaultVal: '8192', desc: '分块 Prefill token 上限' },
          { key: '--enable-radix-cache', kind: 'arg', is_flag: true, defaultVal: '', desc: '启用 Radix 前缀缓存' },
          { key: '--disable-radix-cache', kind: 'arg', is_flag: true, defaultVal: '', desc: '禁用 Radix 前缀缓存' },
          { key: '--quantization', kind: 'arg', is_flag: false, defaultVal: 'w8a8', desc: '模型量化策略' },
          { key: '--kv-cache-dtype', kind: 'arg', is_flag: false, defaultVal: 'auto', desc: 'KV Cache 数据类型' },
          { key: '--speculative-algorithm', kind: 'arg', is_flag: false, defaultVal: 'EAGLE', desc: '投机解码算法' },
          { key: '--trust-remote-code', kind: 'arg', is_flag: true, defaultVal: '', desc: '允许加载模型仓自定义代码' },
          { key: 'HCCL_BUFFSIZE', kind: 'env', is_flag: false, defaultVal: '1024', desc: 'HCCL 通信缓冲区大小 (MB)' },
          { key: 'PYTORCH_NPU_ALLOC_CONF', kind: 'env', is_flag: false, defaultVal: 'expandable_segments:True', desc: 'NPU PyTorch 显存分配策略' }
        ];
      } else if (eng.includes('mindie')) {
        list = [
          { key: 'MINDIE_TP_SIZE', kind: 'env', is_flag: false, defaultVal: '8', desc: 'MindIE 张量并行度' },
          { key: 'MINDIE_DP_SIZE', kind: 'env', is_flag: false, defaultVal: '1', desc: 'MindIE 数据并行度' },
          { key: 'MINDIE_MAX_SEQ_LEN', kind: 'env', is_flag: false, defaultVal: '32768', desc: 'MindIE 最大序列长度' },
          { key: 'MINDIE_MAX_BATCH_SIZE', kind: 'env', is_flag: false, defaultVal: '64', desc: 'MindIE 最大 Batch Size' },
          { key: 'MINDIE_NPU_MEM_SIZE', kind: 'env', is_flag: false, defaultVal: '-1', desc: 'MindIE NPU 显存限制 (GB)' },
          { key: 'HCCL_BUFFSIZE', kind: 'env', is_flag: false, defaultVal: '1024', desc: 'HCCL 通信缓冲区大小 (MB)' },
          { key: '--config', kind: 'arg', is_flag: false, defaultVal: 'config.json', desc: 'MindIE 服务配置文件路径' }
        ];
      } else {
        list = [
          { key: '--tensor-parallel-size', kind: 'arg', is_flag: false, defaultVal: '8', desc: '张量并行度 (Tensor Parallel)' },
          { key: '--data-parallel-size', kind: 'arg', is_flag: false, defaultVal: '1', desc: '数据并行度 (Data Parallel)' },
          { key: '--data-parallel-size-local', kind: 'arg', is_flag: false, defaultVal: '1', desc: '本节点数据并行副本数' },
          { key: '--data-parallel-address', kind: 'arg', is_flag: false, defaultVal: '${HEAD_NODE_IP}', desc: '多节点 DP 主节点 IP' },
          { key: '--data-parallel-rpc-port', kind: 'arg', is_flag: false, defaultVal: '${DP_RPC_PORT}', desc: '多节点 DP RPC 协调端口' },
          { key: '--data-parallel-start-rank', kind: 'arg', is_flag: false, defaultVal: '${DP_START_RANK}', desc: '当前节点起始 DP Rank' },
          { key: '--headless', kind: 'arg', is_flag: true, defaultVal: '', desc: '多节点从节点 Headless 模式' },
          { key: '--pipeline-parallel-size', kind: 'arg', is_flag: false, defaultVal: '1', desc: '流水线并行度 (Pipeline Parallel)' },
          { key: '--enable-expert-parallel', kind: 'arg', is_flag: true, defaultVal: '', desc: '启用专家并行 (EP)' },
          { key: '--pcp-size', kind: 'arg', is_flag: false, defaultVal: '1', desc: 'Prefill 上下文并行度 (PCP)' },
          { key: '--max-model-len', kind: 'arg', is_flag: false, defaultVal: '32768', desc: '模型最大上下文长度' },
          { key: '--max-num-seqs', kind: 'arg', is_flag: false, defaultVal: '64', desc: '单步最大并发序列数' },
          { key: '--max-num-batched-tokens', kind: 'arg', is_flag: false, defaultVal: '16384', desc: '单步最大 batched tokens' },
          { key: '--gpu-memory-utilization', kind: 'arg', is_flag: false, defaultVal: '0.90', desc: 'NPU 显存利用率上限' },
          { key: '--enable-prefix-caching', kind: 'arg', is_flag: true, defaultVal: '', desc: '启用 Prefix Caching' },
          { key: '--enable-chunked-prefill', kind: 'arg', is_flag: true, defaultVal: '', desc: '启用 Chunked Prefill' },
          { key: '--kv-cache-dtype', kind: 'arg', is_flag: false, defaultVal: 'auto', desc: 'KV Cache 数据类型' },
          { key: '--quantization', kind: 'arg', is_flag: false, defaultVal: 'ascend', desc: '模型量化方法' },
          { key: '--enforce-eager', kind: 'arg', is_flag: true, defaultVal: '', desc: '禁用图模式，使用 Eager 执行' },
          { key: '--trust-remote-code', kind: 'arg', is_flag: true, defaultVal: '', desc: '允许加载模型仓自定义代码' },
          { key: '--speculative-config', kind: 'arg', is_flag: false, defaultVal: '{"method":"mtp","num_speculative_tokens":5}', desc: '投机解码 JSON 配置' },
          { key: '--kv-transfer-config', kind: 'arg', is_flag: false, defaultVal: '{"kv_connector":"MooncakeConnector","kv_role":"kv_both"}', desc: 'PD 分离 KV 传输 JSON 配置' },
          { key: '--additional-config', kind: 'arg', is_flag: false, defaultVal: '{}', desc: 'vLLM-Ascend 扩展 JSON 配置' },
          { key: '--reasoning-parser', kind: 'arg', is_flag: false, defaultVal: 'deepseek_r1', desc: '思考链解析器' },
          { key: 'HCCL_BUFFSIZE', kind: 'env', is_flag: false, defaultVal: '1024', desc: 'HCCL 通信缓冲区大小 (MB)' },
          { key: 'PYTORCH_NPU_ALLOC_CONF', kind: 'env', is_flag: false, defaultVal: 'expandable_segments:True', desc: 'NPU PyTorch 显存分配策略' },
          { key: 'VLLM_USE_V1', kind: 'env', is_flag: false, defaultVal: '1', desc: '启用 vLLM V1 引擎架构' },
          { key: 'OMP_NUM_THREADS', kind: 'env', is_flag: false, defaultVal: '10', desc: 'CPU OpenMP 线程数' }
        ];
      }
      if (kindFilter) return list.filter(x => x.kind === kindFilter);
      return list;
    },
    lookupCatalogOption(key) {
      const k = String(key || '').trim();
      if (!k) return null;
      return this.getEngineConfigCatalog().find(x => x.key === k) || null;
    },
    getClusterEnvCatalog() {
      return [
        { key: 'HCCL_IF_IP', defaultVal: '${PREFILL_HOST_IP}', desc: 'HCCL 通信本机 IP' },
        { key: 'HCCL_SOCKET_IFNAME', defaultVal: '${NIC_NAME}', desc: 'HCCL 通信网卡名' },
        { key: 'GLOO_SOCKET_IFNAME', defaultVal: '${NIC_NAME}', desc: 'Gloo 控制面网卡名' },
        { key: 'HCCL_BUFFSIZE', defaultVal: '1600', desc: 'HCCL 通信缓冲区大小 (MB)' },
        { key: 'HCCL_CONNECT_TIMEOUT', defaultVal: '1800', desc: 'HCCL 建链超时时间 (s)' },
        { key: 'HCCL_EXEC_TIMEOUT', defaultVal: '1800', desc: 'HCCL 集合通信执行超时 (s)' },
        { key: 'PYTORCH_NPU_ALLOC_CONF', defaultVal: 'expandable_segments:True', desc: 'PyTorch NPU 显存分配策略' },
        { key: 'VLLM_USE_V1', defaultVal: '1', desc: '启用 vLLM V1 架构' },
        { key: 'MOONCAKE_PROTOCOL', defaultVal: 'rdma', desc: 'Mooncake KV 传输协议' },
        { key: 'MOONCAKE_DEVICE', defaultVal: '${NIC_NAME}', desc: 'Mooncake 传输网卡/设备' }
      ];
    },
    lookupClusterEnvOption(key) {
      const k = String(key || '').trim();
      if (!k) return null;
      return this.getClusterEnvCatalog().find(x => x.key === k) || null;
    },
    ensureClusterEnvState() {
      const p = this.newBlForm && this.newBlForm.practice;
      if (!p) return null;
      if (!Array.isArray(p.deploy_env_items)) p.deploy_env_items = [];
      if (!p.deploy_env_view) p.deploy_env_view = 'items';
      if (p.deploy_env_preamble === undefined) p.deploy_env_preamble = '';
      return p;
    },
    switchClusterEnvView(targetMode) {
      const p = this.ensureClusterEnvState();
      if (!p || p.deploy_env_view === targetMode) return;
      if (targetMode === 'script') {
        this.clusterEnvItemsToScript();
        p.deploy_env_view = 'script';
      } else {
        this.clusterEnvScriptToItems();
        p.deploy_env_view = 'items';
      }
    },
    clusterEnvScriptToItems() {
      const p = this.ensureClusterEnvState();
      if (!p) return;
      const raw = String(p.deploy_config || '');
      const unwrapQuotes = (val) => {
        const s = String(val || '').trim();
        if (s.length >= 2 && ((s.startsWith("'") && s.endsWith("'")) || (s.startsWith('"') && s.endsWith('"')))) {
          return s.slice(1, -1);
        }
        return s;
      };
      if (!raw.trim()) {
        p.deploy_env_items = [];
        p.deploy_env_preamble = '';
        return;
      }
      const items = [];
      const preamble = [];
      raw.replace(/\r\n/g, '\n').split('\n').forEach(line => {
        const t = line.trim();
        if (!t) return;
        const m = t.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=(.*)$/);
        if (m) {
          items.push({ key: m[1].trim(), value: unwrapQuotes(m[2]) });
        } else {
          preamble.push(t);
        }
      });
      p.deploy_env_items = items;
      p.deploy_env_preamble = preamble.join('\n');
    },
    clusterEnvItemsToScript() {
      const p = this.ensureClusterEnvState();
      if (!p) return;
      const items = (Array.isArray(p.deploy_env_items) ? p.deploy_env_items : []).filter(it => it && String(it.key || '').trim());
      const lines = [];
      if (String(p.deploy_env_preamble || '').trim()) {
        lines.push(String(p.deploy_env_preamble).trim());
      }
      const quoteEnv = (v) => {
        const s = String(v === undefined || v === null ? '' : v);
        if (/^[A-Za-z0-9._:/-]+$/.test(s)) return s;
        if (s.includes('"') && !s.includes("'")) return `'${s}'`;
        return `"${s.replace(/"/g, '\\"')}"`;
      };
      items.forEach(it => {
        lines.push(`export ${String(it.key).trim()}=${quoteEnv(it.value)}`);
      });
      p.deploy_config = lines.join('\n');
    },
    addClusterEnvItem() {
      const p = this.ensureClusterEnvState();
      if (!p) return;
      p.deploy_env_items.push({ key: '', value: '' });
    },
    removeClusterEnvItem(idx) {
      const p = this.ensureClusterEnvState();
      if (!p) return;
      p.deploy_env_items.splice(idx, 1);
    },
    onClusterEnvKeyChange(item) {
      const opt = this.lookupClusterEnvOption(item && item.key);
      if (opt && (item.value === '' || item.value === undefined)) {
        item.value = opt.defaultVal || '';
      }
    },
    fillClusterEnvPresets() {
      const p = this.ensureClusterEnvState();
      if (!p) return;
      const items = [
        { key: 'HCCL_IF_IP', value: '${PREFILL_HOST_IP}' },
        { key: 'HCCL_SOCKET_IFNAME', value: '${NIC_NAME}' },
        { key: 'GLOO_SOCKET_IFNAME', value: '${NIC_NAME}' },
        { key: 'HCCL_BUFFSIZE', value: '1600' },
        { key: 'PYTORCH_NPU_ALLOC_CONF', value: 'expandable_segments:True' }
      ];
      if (this.isNewBlMultiNode) {
        items.push({ key: 'HCCL_CONNECT_TIMEOUT', value: '1800' });
      }
      const kvt = String((this.newBlForm && this.newBlForm.practice && this.newBlForm.practice.kv_transfer_backend) || '');
      if (this.isNewBlMemcache || kvt.includes('Mooncake')) {
        items.push(
          { key: 'MOONCAKE_PROTOCOL', value: 'rdma' },
          { key: 'MOONCAKE_DEVICE', value: '${NIC_NAME}' }
        );
      }
      p.deploy_env_items = items;
      this.clusterEnvItemsToScript();
      this.showToast('已填充常用集群环境变量');
    },
    onNewBlProxyModeToggle(checked) {
      if (!this.newBlForm || !this.newBlForm.practice) return;
      this.newBlForm.practice.proxy_mode = checked ? 'custom' : 'bundled';
      if (checked && this.newBlDeliverableTab === 'proxy') {
        this.newBlDeliverableTab = 'prefill';
      }
    },
    onNewBlEngineChange() {
      const eng = String((this.newBlForm && this.newBlForm.engine_name) || 'vLLM').toLowerCase();
      const targetEngine = eng.includes('sglang') ? 'sglang' : (eng.includes('mindie') ? 'mindie' : 'vllm');
      const mapToSGLang = {
        '--tensor-parallel-size': { key: '--tp-size', kind: 'arg' },
        '-tp': { key: '--tp-size', kind: 'arg' },
        'MINDIE_TP_SIZE': { key: '--tp-size', kind: 'arg' },
        '--data-parallel-size': { key: '--dp-size', kind: 'arg' },
        '-dp': { key: '--dp-size', kind: 'arg' },
        'MINDIE_DP_SIZE': { key: '--dp-size', kind: 'arg' },
        '--pipeline-parallel-size': { key: '--pp-size', kind: 'arg' },
        '-pp': { key: '--pp-size', kind: 'arg' },
        '--max-model-len': { key: '--context-length', kind: 'arg' },
        'MINDIE_MAX_SEQ_LEN': { key: '--context-length', kind: 'arg' },
        '--max-num-seqs': { key: '--max-running-requests', kind: 'arg' },
        'MINDIE_MAX_BATCH_SIZE': { key: '--max-running-requests', kind: 'arg' },
        '--gpu-memory-utilization': { key: '--mem-fraction-static', kind: 'arg' },
        '--enable-prefix-caching': { key: '--enable-radix-cache', kind: 'arg', is_flag: true }
      };
      const mapToVLLM = {
        '--tp-size': { key: '--tensor-parallel-size', kind: 'arg' },
        'MINDIE_TP_SIZE': { key: '--tensor-parallel-size', kind: 'arg' },
        '--dp-size': { key: '--data-parallel-size', kind: 'arg' },
        'MINDIE_DP_SIZE': { key: '--data-parallel-size', kind: 'arg' },
        '--pp-size': { key: '--pipeline-parallel-size', kind: 'arg' },
        '--context-length': { key: '--max-model-len', kind: 'arg' },
        'MINDIE_MAX_SEQ_LEN': { key: '--max-model-len', kind: 'arg' },
        '--max-running-requests': { key: '--max-num-seqs', kind: 'arg' },
        'MINDIE_MAX_BATCH_SIZE': { key: '--max-num-seqs', kind: 'arg' },
        '--mem-fraction-static': { key: '--gpu-memory-utilization', kind: 'arg' },
        '--enable-radix-cache': { key: '--enable-prefix-caching', kind: 'arg', is_flag: true }
      };
      const mapToMindIE = {
        '--tensor-parallel-size': { key: 'MINDIE_TP_SIZE', kind: 'env' },
        '--tp-size': { key: 'MINDIE_TP_SIZE', kind: 'env' },
        '-tp': { key: 'MINDIE_TP_SIZE', kind: 'env' },
        '--data-parallel-size': { key: 'MINDIE_DP_SIZE', kind: 'env' },
        '--dp-size': { key: 'MINDIE_DP_SIZE', kind: 'env' },
        '-dp': { key: 'MINDIE_DP_SIZE', kind: 'env' },
        '--max-model-len': { key: 'MINDIE_MAX_SEQ_LEN', kind: 'env' },
        '--context-length': { key: 'MINDIE_MAX_SEQ_LEN', kind: 'env' },
        '--max-num-seqs': { key: 'MINDIE_MAX_BATCH_SIZE', kind: 'env' },
        '--max-running-requests': { key: 'MINDIE_MAX_BATCH_SIZE', kind: 'env' }
      };
      const keyMap = targetEngine === 'sglang' ? mapToSGLang : (targetEngine === 'mindie' ? mapToMindIE : mapToVLLM);
      ['prefill', 'decode', 'colocated'].forEach(r => {
        const rs = this.roleSpec(r);
        const raw = String((this.newBlForm.practice && this.newBlForm.practice[r + '_node_config']) || '').trim();
        if (rs.view_mode === 'script' && raw) {
          this.scriptToConfigItems(r);
        }
        rs.launch_cmd = '';
        if (Array.isArray(rs.config_items) && rs.config_items.length) {
          rs.config_items = rs.config_items.filter(it => {
            if (!it) return false;
            const k = String(it.key || '').trim();
            const v = String(it.value || '').trim();
            if (k === '-m' && (v.includes('sglang.launch_server') || v.includes('vllm.'))) return false;
            if ((targetEngine === 'vllm' || targetEngine === 'mindie') && k === '--model-path' && v === '${WEIGHT_DIR}') return false;
            if (targetEngine === 'mindie' && (
              k === '--served-model-name' ||
              (k === '--host' && v === '0.0.0.0') ||
              (k === '--port' && v === '${SERVICE_PORT}')
            )) return false;
            return true;
          });
          rs.config_items.forEach(it => {
            if (!it) return;
            const k = String(it.key || '').trim();
            const mapped = keyMap[k];
            if (mapped) {
              it.key = mapped.key;
              it.kind = mapped.kind;
              if (mapped.is_flag !== undefined) {
                it.is_flag = !!mapped.is_flag;
                if (it.is_flag) it.value = '';
              }
            }
          });
        }
        if ((Array.isArray(rs.config_items) && rs.config_items.length) || raw) {
          this.configItemsToScript(r);
        }
      });
    },
    switchRoleConfigView(role, targetMode) {
      const rs = this.roleSpec(role);
      if (rs.view_mode === targetMode) return;
      if (targetMode === 'script') {
        this.configItemsToScript(role);
        rs.view_mode = 'script';
      } else {
        this.scriptToConfigItems(role);
        rs.view_mode = 'items';
      }
    },
    isEnvConfigKey(key) {
      const k = String(key || '').trim();
      return !!k && !k.startsWith('-');
    },
    addRoleConfigItem(role) {
      const rs = this.roleSpec(role);
      rs.config_items.push({ key: '', value: '' });
    },
    removeRoleConfigItem(role, idx) {
      const rs = this.roleSpec(role);
      rs.config_items.splice(idx, 1);
      this.syncTopologyFromConfigItems(role);
    },
    onRoleConfigKeyChange(role, item) {
      const opt = this.lookupCatalogOption(item.key);
      if (opt) {
        if (opt.is_flag) {
          item.value = '';
        } else if (item.value === '' || item.value === undefined) {
          item.value = opt.defaultVal || '';
        }
      }
      this.syncTopologyFromConfigItems(role);
    },
    fillRolePresetConfigItems(role) {
      const rs = this.roleSpec(role);
      const eng = String((this.newBlForm && this.newBlForm.engine_name) || 'vLLM').toLowerCase();
      const ts = (this.newBlForm && this.newBlForm.topology_spec) || {};
      const prefix = role === 'prefill' ? 'p_' : (role === 'decode' ? 'd_' : 'c_');
      const tp = String(ts[prefix + 'tp'] || (eng.includes('sglang') ? 8 : 1));
      const dp = String(ts[prefix + 'dp'] || (eng.includes('sglang') ? 1 : 8));
      const pp = Number(ts[prefix + 'pp']) || 1;
      const pcp = role === 'prefill' ? (Number(ts.p_pcp) || 1) : 1;
      if (eng.includes('sglang')) {
        rs.config_items = [
          { kind: 'arg', key: '--tp-size', value: tp, is_flag: false },
          { kind: 'arg', key: '--dp-size', value: dp, is_flag: false },
          { kind: 'arg', key: '--context-length', value: '32768', is_flag: false },
          { kind: 'arg', key: '--max-running-requests', value: '64', is_flag: false },
          { kind: 'arg', key: '--mem-fraction-static', value: role === 'decode' ? '0.92' : '0.90', is_flag: false },
          { kind: 'arg', key: role === 'decode' ? '--disable-radix-cache' : '--enable-radix-cache', value: '', is_flag: true },
          { kind: 'arg', key: '--trust-remote-code', value: '', is_flag: true }
        ];
      } else if (eng.includes('mindie')) {
        rs.config_items = [
          { kind: 'env', key: 'MINDIE_TP_SIZE', value: tp, is_flag: false },
          { kind: 'env', key: 'MINDIE_DP_SIZE', value: dp, is_flag: false },
          { kind: 'env', key: 'MINDIE_MAX_SEQ_LEN', value: '32768', is_flag: false },
          { kind: 'env', key: 'MINDIE_MAX_BATCH_SIZE', value: '64', is_flag: false },
          { kind: 'env', key: 'HCCL_BUFFSIZE', value: '1024', is_flag: false }
        ];
      } else {
        const items = [
          { kind: 'arg', key: '--tensor-parallel-size', value: tp, is_flag: false },
          { kind: 'arg', key: '--data-parallel-size', value: dp, is_flag: false }
        ];
        if (pp > 1) items.push({ kind: 'arg', key: '--pipeline-parallel-size', value: String(pp), is_flag: false });
        if (pcp > 1) items.push({ kind: 'arg', key: '--pcp-size', value: String(pcp), is_flag: false });
        items.push(
          { kind: 'arg', key: '--max-model-len', value: '32768', is_flag: false },
          { kind: 'arg', key: '--max-num-seqs', value: '64', is_flag: false },
          { kind: 'arg', key: '--gpu-memory-utilization', value: role === 'decode' ? '0.92' : '0.90', is_flag: false }
        );
        if (role !== 'decode') items.push({ kind: 'arg', key: '--enable-prefix-caching', value: '', is_flag: true });
        if (role === 'prefill') items.push({ kind: 'arg', key: '--enable-chunked-prefill', value: '', is_flag: true });
        items.push({ kind: 'arg', key: '--trust-remote-code', value: '', is_flag: true });
        rs.config_items = items;
      }
      rs.launch_cmd = '';
      this.syncTopologyFromConfigItems(role);
      this.configItemsToScript(role);
      this.showToast('已填充常用配置项');
    },
    scriptToConfigItems(role) {
      const rs = this.roleSpec(role);
      const raw = String((this.newBlForm.practice && this.newBlForm.practice[role + '_node_config']) || '');
      const unwrapQuotes = (val) => {
        const s = String(val || '').trim();
        if (s.length >= 2 && ((s.startsWith("'") && s.endsWith("'")) || (s.startsWith('"') && s.endsWith('"')))) {
          return s.slice(1, -1);
        }
        return s;
      };
      if (!raw.trim()) {
        rs.config_items = [];
        rs.raw_preamble = '';
        rs.launch_cmd = '';
        return;
      }
      const logicalLines = raw.replace(/\r\n/g, '\n').replace(/\\\n\s*/g, ' ').split('\n');
      const items = [];
      const preamble = [];
      let launchCmd = '';
      const tokenize = (line) => line.match(/(?:[^\s'"]+|'[^']*'|"[^"]*")+/g) || [];
      let foundLaunch = false;
      logicalLines.forEach(line => {
        const t = line.trim();
        if (!t) return;
        if (t.startsWith('#!/usr/bin/env bash') || t.startsWith('#!/bin/bash') || t === 'set -euo pipefail') {
          return;
        }
        if (/^export\s+[A-Za-z_][A-Za-z0-9_]*=/.test(t)) {
          const rest = t.replace(/^export\s+/, '');
          const eq = rest.indexOf('=');
          items.push({
            kind: 'env',
            key: rest.slice(0, eq).trim(),
            value: unwrapQuotes(rest.slice(eq + 1)),
            is_flag: false
          });
          return;
        }
        const isLaunchLine = !foundLaunch && !t.startsWith('#') && (
          /^vllm\s+serve\b/.test(t) ||
          /sglang\.launch_server\b/.test(t) ||
          /^mindieservice_daemon\b/.test(t) ||
          /^python3?\s+.*--[a-zA-Z]/.test(t)
        );
        if (isLaunchLine) {
          foundLaunch = true;
          const tokens = tokenize(t);
          let startScan = 1;
          if (/^python3?$/.test(tokens[0] || '') && tokens[1] === '-m' && tokens[2]) {
            startScan = 3;
          } else if (tokens[0] === 'vllm' && tokens[1] === 'serve') {
            startScan = (tokens[2] && !tokens[2].startsWith('-')) ? 3 : 2;
          }
          const firstFlagIdx = tokens.findIndex((tok, idx) => idx >= startScan && tok.startsWith('-'));
          if (firstFlagIdx === -1) {
            launchCmd = tokens.join(' ');
            return;
          }
          launchCmd = tokens.slice(0, firstFlagIdx).join(' ');
          for (let i = firstFlagIdx; i < tokens.length; i++) {
            const tok = tokens[i];
            if (tok.startsWith('--') && tok.includes('=')) {
              const eq = tok.indexOf('=');
              items.push({
                kind: 'arg',
                key: tok.slice(0, eq),
                value: unwrapQuotes(tok.slice(eq + 1)),
                is_flag: false
              });
            } else if (tok.startsWith('-')) {
              const next = tokens[i + 1];
              if (next !== undefined && !next.startsWith('-')) {
                items.push({
                  kind: 'arg',
                  key: tok,
                  value: unwrapQuotes(next),
                  is_flag: false
                });
                i++;
              } else {
                items.push({
                  kind: 'arg',
                  key: tok,
                  value: '',
                  is_flag: true
                });
              }
            } else {
              launchCmd = (launchCmd + ' ' + tok).trim();
            }
          }
          return;
        }
        preamble.push(t);
      });
      const defaultServed = (this.newBlForm.model_name || 'model').toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
      rs.config_items = items.filter(it => {
        const k = String(it.key || '').trim();
        const v = String(it.value === undefined || it.value === null ? '' : it.value).trim();
        if (k === '--model-path' && (v === '/models' || v === '${WEIGHT_DIR}')) return false;
        if (k === '--host' && v === '0.0.0.0') return false;
        if (k === '--port' && v === '${SERVICE_PORT}') return false;
        if (k === '--served-model-name' && (v === defaultServed || v === 'model')) return false;
        return true;
      });
      rs.raw_preamble = preamble.join('\n');
      rs.launch_cmd = launchCmd;
      this.syncTopologyFromConfigItems(role);
    },
    configItemsToScript(role) {
      const rs = this.roleSpec(role);
      const eng = String((this.newBlForm && this.newBlForm.engine_name) || 'vLLM').toLowerCase();
      const served = (this.newBlForm.model_name || 'model').toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
      const items = (Array.isArray(rs.config_items) ? rs.config_items : []).filter(it => it && String(it.key || '').trim());
      const envItems = items.filter(it => this.isEnvConfigKey(it.key));
      const argItems = items.filter(it => !this.isEnvConfigKey(it.key));
      const lines = ['#!/usr/bin/env bash', 'set -euo pipefail'];
      if (String(rs.raw_preamble || '').trim()) {
        lines.push('', String(rs.raw_preamble).trim());
      }
      const quoteEnv = (v) => {
        const s = String(v === undefined || v === null ? '' : v);
        if (/^[A-Za-z0-9._:/-]+$/.test(s)) return s;
        if (s.includes('"') && !s.includes("'")) return `'${s}'`;
        return `"${s.replace(/"/g, '\\"')}"`;
      };
      const quoteArg = (v) => {
        const s = String(v === undefined || v === null ? '' : v);
        if (!s) return '""';
        if (/^[A-Za-z0-9._:/=-]+$/.test(s)) return s;
        if (s.includes('{') || s.includes('"') || s.includes('$')) {
          const st = s.trim();
          if (s.includes('$') && !st.startsWith('{') && !st.startsWith('[')) return `"${s}"`;
          return `'${s.replace(/'/g, "'\\''")}'`;
        }
        if (/\s/.test(s)) return `"${s}"`;
        return s;
      };
      if (envItems.length) {
        lines.push('');
        envItems.forEach(it => {
          lines.push(`export ${String(it.key).trim()}=${quoteEnv(it.value)}`);
        });
      }
      lines.push('');
      let cmd = String(rs.launch_cmd || '').trim();
      const cmdLower = cmd.toLowerCase();
      if (cmd && (
        (eng.includes('sglang') && (cmdLower.startsWith('vllm serve') || cmdLower.startsWith('mindieservice_daemon'))) ||
        (eng.includes('mindie') && (cmdLower.startsWith('vllm serve') || cmdLower.includes('sglang.launch_server'))) ||
        (!eng.includes('sglang') && !eng.includes('mindie') && (cmdLower.includes('sglang.launch_server') || cmdLower.startsWith('mindieservice_daemon')))
      )) {
        cmd = '';
      }
      const argKeySet = new Set(argItems.map(it => String(it.key).trim()));
      const autoFlags = [];
      if (!cmd) {
        if (eng.includes('sglang')) {
          cmd = 'python3 -m sglang.launch_server';
        } else if (eng.includes('mindie')) {
          cmd = 'mindieservice_daemon';
        } else {
          cmd = 'vllm serve /models';
        }
      }
      if (eng.includes('sglang')) {
        if (!argKeySet.has('--model-path') && !cmd.includes('--model-path')) autoFlags.push('--model-path /models');
        if (!argKeySet.has('--served-model-name') && !cmd.includes('--served-model-name')) autoFlags.push(`--served-model-name "${served}"`);
        if (!argKeySet.has('--host') && !cmd.includes('--host')) autoFlags.push('--host 0.0.0.0');
        if (!argKeySet.has('--port') && !cmd.includes('--port')) autoFlags.push('--port "${SERVICE_PORT}"');
      } else if (!eng.includes('mindie')) {
        if (!argKeySet.has('--served-model-name') && !cmd.includes('--served-model-name')) autoFlags.push(`--served-model-name "${served}"`);
        if (!argKeySet.has('--host') && !cmd.includes('--host')) autoFlags.push('--host 0.0.0.0');
        if (!argKeySet.has('--port') && !cmd.includes('--port')) autoFlags.push('--port "${SERVICE_PORT}"');
      }
      const renderedArgs = [
        ...autoFlags,
        ...argItems.map(it => {
          const k = String(it.key).trim();
          const valStr = String(it.value === undefined || it.value === null ? '' : it.value).trim();
          if (!valStr) return k;
          return `${k} ${quoteArg(it.value)}`;
        })
      ];
      if (!renderedArgs.length) {
        lines.push(cmd);
      } else {
        lines.push(cmd + ' \\\n  ' + renderedArgs.join(' \\\n  '));
      }
      this.newBlForm.practice[role + '_node_config'] = lines.join('\n');
      this.syncTopologyFromConfigItems(role);
    },
    syncTopologyFromConfigItems(role) {
      const rs = this.roleSpec(role);
      const ts = this.newBlForm && this.newBlForm.topology_spec;
      if (!ts) return;
      const items = (Array.isArray(rs.config_items) ? rs.config_items : []).filter(it => it && String(it.key || '').trim());
      const prefix = role === 'prefill' ? 'p_' : (role === 'decode' ? 'd_' : 'c_');
      const toPosInt = (v) => {
        const n = Number(v);
        return Number.isFinite(n) && n >= 1 ? Math.floor(n) : 0;
      };
      let sawEnableEP = false;
      let sawExplicitEP = false;
      items.forEach(it => {
        const k = String(it.key).trim();
        const v = String(it.value === undefined || it.value === null ? '' : it.value).trim();
        if (['--tensor-parallel-size', '--tp-size', '-tp', 'MINDIE_TP_SIZE'].includes(k)) {
          const n = toPosInt(v); if (n) ts[prefix + 'tp'] = n;
        } else if (['--data-parallel-size', '--dp-size', '-dp', 'MINDIE_DP_SIZE'].includes(k)) {
          const n = toPosInt(v); if (n) ts[prefix + 'dp'] = n;
        } else if (['--pipeline-parallel-size', '--pp-size', '-pp'].includes(k)) {
          const n = toPosInt(v); if (n) ts[prefix + 'pp'] = n;
        } else if (role === 'prefill' && ['--pcp-size', '--prefill-context-parallel-size'].includes(k)) {
          const n = toPosInt(v); if (n) ts.p_pcp = n;
        } else if (['--ep-size', '--expert-parallel-size'].includes(k)) {
          const n = toPosInt(v); if (n) { ts[prefix + 'ep'] = n; sawExplicitEP = true; }
        } else if (k === '--enable-expert-parallel') {
          sawEnableEP = true;
        } else if (k === '--max-model-len' || k === '--context-length' || k === 'MINDIE_MAX_SEQ_LEN') {
          const n = toPosInt(v); if (n) rs.max_model_len = n;
        } else if (k === '--max-num-seqs' || k === '--max-running-requests' || k === 'MINDIE_MAX_BATCH_SIZE') {
          const n = toPosInt(v); if (n) rs.max_num_seqs = n;
        } else if (k === '--gpu-memory-utilization' || k === '--mem-fraction-static') {
          const f = Number(v); if (Number.isFinite(f) && f > 0 && f <= 1) rs.gpu_memory_utilization = f;
        } else if (k === '--enable-prefix-caching' || k === '--enable-radix-cache') {
          rs.enable_prefix_cache = true;
        } else if (k === '--disable-radix-cache') {
          rs.enable_prefix_cache = false;
        } else if (k === '--enable-chunked-prefill') {
          rs.enable_chunked_prefill = true;
        } else if (k === '--speculative-config') {
          rs.enable_spec_decode = true;
          const nt = v.match(/"num_speculative_tokens"\s*:\s*(\d+)/);
          if (nt) rs.spec_tokens = Number(nt[1]);
        }
      });
      if (sawEnableEP && !sawExplicitEP) {
        ts[prefix + 'ep'] = Math.max(1, (Number(ts[prefix + 'tp']) || 1) * (Number(ts[prefix + 'dp']) || 1));
      }
    },
    syncParallelFromScript(role) {
      const p = this.newBlForm && this.newBlForm.practice;
      const ts = this.newBlForm && this.newBlForm.topology_spec;
      if (!p || !ts) return;
      const raw = String(p[role + '_node_config'] || '');
      if (!raw.trim()) return;
      const cleaned = raw.replace(/\\\r?\n/g, ' ');
      const prefix = role === 'prefill' ? 'p_' : (role === 'decode' ? 'd_' : 'c_');
      const parseIntFlag = (re) => {
        const m = cleaned.match(re);
        if (!m) return 0;
        const v = Number(m[1]);
        return Number.isFinite(v) && v >= 1 ? Math.floor(v) : 0;
      };
      const tp = parseIntFlag(/(?:--tensor-parallel-size|--tp-size|(?:^|\s)-tp|MINDIE_TP_SIZE)[=:\s]+(\d+)/);
      if (tp) ts[prefix + 'tp'] = tp;
      const dp = parseIntFlag(/(?:--data-parallel-size|--dp-size|(?:^|\s)-dp|MINDIE_DP_SIZE)[=:\s]+(\d+)/);
      if (dp) ts[prefix + 'dp'] = dp;
      const pp = parseIntFlag(/(?:--pipeline-parallel-size|--pp-size|(?:^|\s)-pp)[=:\s]+(\d+)/);
      if (pp) ts[prefix + 'pp'] = pp;
      if (role === 'prefill') {
        const pcp = parseIntFlag(/(?:--pcp-size|--prefill-context-parallel-size)[=:\s]+(\d+)/);
        if (pcp) ts.p_pcp = pcp;
      }
      const ep = parseIntFlag(/(?:--ep-size|--expert-parallel-size)[=:\s]+(\d+)/);
      if (ep) {
        ts[prefix + 'ep'] = ep;
      } else if (/--enable-expert-parallel\b/.test(cleaned)) {
        ts[prefix + 'ep'] = Math.max(1, (Number(ts[prefix + 'tp']) || 1) * (Number(ts[prefix + 'dp']) || 1));
      }
    },
    parseScriptIntoRoleSpec(role, silent = false) {
      const raw = String(this.newBlForm.practice[role + '_node_config'] || '');
      if (!raw.trim()) {
        if (!silent) this.showToast('脚本内容为空，请先粘贴启动脚本');
        return;
      }
      const rs = this.roleSpec(role);
      const envLines = [];
      const cleaned = raw.replace(/\\\r?\n/g, ' ');
      const lines = cleaned.split('\n');
      const argLines = [];
      const skipSemantic = new Set([
        '--tensor-parallel-size', '-tp', '--data-parallel-size', '-dp', '--data-parallel-size-local',
        '--pipeline-parallel-size', '-pp', '--enable-expert-parallel', '--served-model-name', '--host', '--port'
      ]);
      lines.forEach(l => {
        const t = l.trim();
        if (!t || t.startsWith('#') || t.startsWith('set ') || t.startsWith('source ')) return;
        if (t.startsWith('export ')) {
          envLines.push(t.replace(/^export\s+/, ''));
          return;
        }
        const mml = t.match(/--max-model-len\s+(\d+)/);
        if (mml) rs.max_model_len = Number(mml[1]);
        const mns = t.match(/--max-num-seqs\s+(\d+)/);
        if (mns) rs.max_num_seqs = Number(mns[1]);
        const gmu = t.match(/--gpu-memory-utilization\s+([\d.]+)/);
        if (gmu) rs.gpu_memory_utilization = Number(gmu[1]);
        if (/--enable-prefix-caching\b/.test(t)) rs.enable_prefix_cache = true;
        if (/--enable-chunked-prefill\b/.test(t)) rs.enable_chunked_prefill = true;
        const specM = t.match(/--speculative-config\s+'([^']+)'/);
        if (specM) {
          rs.enable_spec_decode = true;
          const nt = specM[1].match(/"num_speculative_tokens"\s*:\s*(\d+)/);
          if (nt) rs.spec_tokens = Number(nt[1]);
        }
        const tokens = t.match(/(?:[^\s'"]+|'[^']*'|"[^"]*")+/g) || [];
        let startIdx = 0;
        if (tokens[0] === 'vllm' && tokens[1] === 'serve') startIdx = 3;
        else if (tokens[0] === 'python3' && t.includes('sglang.launch_server')) startIdx = 3;
        for (let i = startIdx; i < tokens.length; i++) {
          const tok = tokens[i];
          if (skipSemantic.has(tok)) {
            if (tok !== '--enable-expert-parallel' && i + 1 < tokens.length && !tokens[i + 1].startsWith('-')) i++;
            continue;
          }
          if (['--max-model-len', '--max-num-seqs', '--gpu-memory-utilization', '--speculative-config'].includes(tok)) {
            if (i + 1 < tokens.length) i++;
            continue;
          }
          if (['--enable-prefix-caching', '--enable-chunked-prefill'].includes(tok)) continue;
          if (tok.startsWith('--') && i + 1 < tokens.length && !tokens[i + 1].startsWith('-')) {
            argLines.push(`${tok} ${tokens[i + 1]}`);
            i++;
          } else if (tok.startsWith('-')) {
            argLines.push(tok);
          }
        }
      });
      if (envLines.length) rs.role_env_text = envLines.join('\n');
      if (argLines.length) rs.engine_args_text = argLines.join('\n');
      if (!silent) {
        rs.start_mode = 'structured';
        this.showToast('已解析脚本至结构化配置（并行参数沿用第 2 步）');
      }
    },
    emptyNewBlForm() {
      return {
        code: '', title: '', model_id: 0, model_name: '', artifact_key: '', model_variant: '', weight_uri: '',
        business_type: 'text_gen',
        workload_profile: {
          resolution: '1024x1024', steps: 28, batch_images: 1,
          input_audio_sec: 10, output_audio_sec: 15, video_duration_s: 5
        },
        sla_targets: {
          e2e_latency_s: 0, images_per_min: 0, videos_per_min: 0,
          ttfa_ms: 0, rtf: 0, qps: 0
        },
        sla_achieved: {
          e2e_latency_s: 0, images_per_min: 0, videos_per_min: 0,
          ttfa_ms: 0, rtf: 0, qps: 0
        },
        version: 'v1.0', maturity: 'Verified-Lab', publish_status: 'published',
        reuse_scope: 'general', customer_name: '其它',
        card_id: 0, chip_model: '', node_form_factor: '', node_count: 1, npus_per_node: 8, total_npus: 8,
        deploy_hardware_config: {
          deploy_form: 'node',
          nodes: 1,
          cards_per_node: 8,
          total_cards: 8,
          interconnect_type: 'HCCS / UB',
          inter_node_network: 'RoCE v2 400G',
          host_ddr_gb: 1024
        },
        engine_name: 'vLLM', engine_version: '', cann_version: '',
        deploy_mode: 'PD-Disaggregated', kv_pool_enabled: false, topology_summary: '', quantization: 'FP8', kv_cache_dtype: 'fp8',
        topology_spec: {
          p_instances: 1, d_instances: 1,
          p_nodes_per_instance: 1, d_nodes_per_instance: 1,
          p_tp: 1, p_dp: 8, p_pp: 1, p_ep: 1, p_pcp: 1,
          d_tp: 1, d_dp: 8, d_pp: 1, d_ep: 1,
          c_tp: 8, c_dp: 1, c_pp: 1, c_ep: 1
        },
        input_len_avg: 4096, output_len_avg: 1024, concurrency: 32, qps: 0, prefix_cache_hit_ratio: 0,
        target_ttft_ms: 150, target_tpot_ms: 10,
        ttft_p90_ms: 0, tpot_p90_ms: 0, total_throughput_tps: 0,
        image_uri: '', owner_fde: '', summary: '',
        sla_req_custom: [], sla_res_custom: [],
        practice: {
          pd_same_artifacts: true,
          proxy_mode: 'custom',
          kv_transfer_backend: 'Mooncake (RDMA)',
          multi_node_launcher: 'dp_rpc',
          weight_distribution: 'shared_fs',
          proxy_orchestration_api: '',
          proxy_interface_doc_url: '',
          proxy_interface_docs: [],
          restricted_items: [],
          replacement_guide: '',
          prefill_weight_mode: 'registry',
          decode_weight_mode: 'registry',
          colocated_weight_mode: 'registry',
          prefill_custom_weight_label: '',
          decode_custom_weight_label: '',
          colocated_custom_weight_label: '',
          prefill_custom_quant: '',
          decode_custom_quant: '',
          colocated_custom_quant: '',
          prefill_image: '', decode_image: '', proxy_image: '', colocated_image: '', memcache_image: '',
          prefill_weight_uri: '', decode_weight_uri: '', colocated_weight_uri: '',
          pd_same_container: true,
          container_configs: {
            prefill: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            decode: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            proxy: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            memcache: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' },
            colocated: { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' }
          },
          prefill_docker_args: '',
          decode_docker_args: '',
          proxy_docker_args: '',
          memcache_docker_args: '',
          colocated_docker_args: '',
          deploy_config: '', prefill_node_config: '', decode_node_config: '', proxy_node_config: '', colocated_node_config: '', memcache_node_config: '',
          deploy_env_view: 'items', deploy_env_items: [], deploy_env_preamble: '',
          role_specs: {
            prefill: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.90,
              enable_prefix_cache: true,
              enable_chunked_prefill: true,
              enable_spec_decode: false,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            },
            decode: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.92,
              enable_prefix_cache: false,
              enable_chunked_prefill: false,
              enable_spec_decode: true,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            },
            colocated: {
              start_mode: 'structured',
              shm_size: '${SHM_SIZE}',
              net_mode: 'host',
              mounts_text: '/usr/local/Ascend/driver:/usr/local/Ascend/driver\n${WEIGHT_DIR}:/models:ro',
              max_model_len: 32768,
              max_num_seqs: 64,
              gpu_memory_utilization: 0.90,
              enable_prefix_cache: true,
              enable_chunked_prefill: false,
              enable_spec_decode: false,
              spec_tokens: 5,
              enable_eplb: false,
              engine_args_text: '--trust-remote-code',
              role_env_text: ''
            }
          },
          preflight_script: '',
          preflight_script_url: '',
          preflight_script_name: '',
          risk_notes: '',
          host_requirements: {
            npu_driver_hdk: '',
            npu_driver_hdk_uri: ''
          },
          verify_attachments: [],
          verify_script_url: '',
          manual_attachments: [],
          manual_doc_url: '',
          verify_script: '',
          extra_files: [],
          external_repo_url: ''
        }
      };
    },
    openNewBaselineModal() {
      this.editingBaselineId = 0;
      if (window.ModelRegistryStore) {
        this.registrySnapshot = window.ModelRegistryStore.load();
      }
      this.newBlForm = this.emptyNewBlForm();
      if (this.baselineModelOptions.length) {
        this.newBlForm.model_name = this.baselineModelOptions[0].name;
        this.onNewBlModelChange();
      }
      if (this.hardwareList && this.hardwareList.length) {
        this.newBlForm.card_id = this.hardwareList[0].id;
        this.onNewBlHardwareChange();
      }
      this.newBlStep = 1;
      this.newBlDeliverableTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      this.activeContainerTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      this.showAddSlaReq = false;
      this.showAddSlaRes = false;
      this.showPreflightEditor = false;
      this.showNewBaselineModal = true;
    },
    selectNewBlDeployMode(mode) {
      if (mode === 'Colocated') {
        this.newBlForm.deploy_mode = 'Colocated';
        this.newBlForm.kv_pool_enabled = false;
      } else {
        const multiNode = (Number(this.newBlForm.node_count) || 1) > 1;
        if (!multiNode) {
          this.newBlForm.kv_pool_enabled = false;
        }
        this.newBlForm.deploy_mode = (multiNode && this.newBlForm.kv_pool_enabled) ? 'PD-Memcache' : 'PD-Disaggregated';
      }
      const validKeys = this.newBlDeliverableTabs.map(t => t.key);
      if (!validKeys.includes(this.newBlDeliverableTab)) {
        this.newBlDeliverableTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      }
    },
    onNewBlKvPoolChange() {
      if (this.isNewBlPDDisagg) {
        this.newBlForm.deploy_mode = this.newBlForm.kv_pool_enabled ? 'PD-Memcache' : 'PD-Disaggregated';
      }
      const validKeys = this.newBlDeliverableTabs.map(t => t.key);
      if (!validKeys.includes(this.newBlDeliverableTab)) {
        this.newBlDeliverableTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
      }
    },
    quickFillWeightUri(field, uri) {
      if (!uri) return;
      this.newBlForm.practice[field] = uri;
      this.showToast('已引用模型档案库权重链接');
    },
    varToken(name) {
      return '{{' + name + '}}';
    },
    insertPracticeVar(field, varToken) {
      const cur = this.newBlForm.practice[field] || '';
      const sep = cur && !cur.endsWith('\n') && !cur.endsWith(' ') ? ' ' : '';
      this.newBlForm.practice[field] = cur + sep + varToken;
    },
    fillPracticeTemplate(field) {
      const cur = this.newBlForm.practice[field] || '';
      if (cur.trim() && !confirm('当前输入框已有内容，确认用昇腾标准模板覆盖吗？')) return;
      const templates = {
        prefill_node_config: this.renderRoleStartupScriptPreview('prefill'),
        decode_node_config: this.renderRoleStartupScriptPreview('decode'),
        colocated_node_config: this.renderRoleStartupScriptPreview('colocated'),
        proxy_node_config: [
          '#!/usr/bin/env bash',
          'set -euo pipefail',
          '# Proxy 路由节点启动脚本（IP 与端口从 config/cluster.env 读取）',
          'PROXY_HOST="${PROXY_HOST_IP:-0.0.0.0}"',
          'PROXY_PORT="${PROXY_PORT:-8000}"',
          'PREFILL_URL="http://${PREFILL_HOST_IP:-127.0.0.1}:${PREFILL_PORT:-8100}"',
          'DECODE_URL="http://${DECODE_HOST_IP:-127.0.0.1}:${DECODE_PORT:-8200}"',
          '',
          'python3 -m vllm_ascend.proxy \\',
          '  --host "${PROXY_HOST}" \\',
          '  --port "${PROXY_PORT}" \\',
          '  --prefiller-hosts "${PREFILL_URL}" \\',
          '  --decoder-hosts "${DECODE_URL}"'
        ].join('\n'),
        memcache_node_config: [
          '#!/usr/bin/env bash',
          'set -euo pipefail',
          '# KV Pool (Memcache / Mooncake) 服务启动脚本',
          'BIND_IP="${META_SERVICE_IP:-${PREFILL_HOST_IP:-0.0.0.0}}"',
          'NIC="${NIC_NAME:-eth0}"',
          'PORT="${KV_POOL_PORT:-50051}"',
          '',
          'mooncake_master \\',
          '  --host "${BIND_IP}" \\',
          '  --port "${PORT}" \\',
          '  --device_name "${NIC}"'
        ].join('\n'),
        deploy_config: [
          '# 集群全局环境变量（将被 source 后注入各服务容器）',
          'export HCCL_IF_IP="${PREFILL_HOST_IP}"',
          'export HCCL_SOCKET_IFNAME="${NIC_NAME}"',
          'export GLOO_SOCKET_IFNAME="${NIC_NAME}"',
          'export HCCL_BUFFSIZE=1600',
          'export PYTORCH_NPU_ALLOC_CONF="expandable_segments:True"'
        ].join('\n'),
        preflight_script: [
          '#!/usr/bin/env bash',
          'set -euo pipefail',
          'MIN_HDK_VERSION="${MIN_HDK_VERSION:-25.1.rc3}"',
          '',
          `echo "=== [1/${this.isNewBlMultiNode ? 6 : 5}] Ascend HDK 驱动 / 固件 / 卡数检查 (要求 >= ${'${MIN_HDK_VERSION}'}) ==="`,
          'if ! command -v npu-smi >/dev/null 2>&1; then',
          '  echo "[ERROR] 未检测到 npu-smi，请先在宿主机安装 Ascend HDK (>= ${MIN_HDK_VERSION})。" >&2',
          '  exit 1',
          'fi',
          'HDK_VER="$(npu-smi info | grep -oE "Version:[[:space:]]*[0-9A-Za-z._-]+" | head -n1 | awk \'{print $2}\' || true)"',
          'echo "检测到 npu-smi 版本: ${HDK_VER:-未知}"',
          'if [ -z "${HDK_VER}" ] || [ "$(printf \'%s\\n%s\\n\' "${MIN_HDK_VERSION}" "${HDK_VER}" | sort -V | head -n1)" != "${MIN_HDK_VERSION}" ]; then',
          '  echo "[WARN] 当前 HDK (${HDK_VER:-未知}) 可能低于基线要求 (${MIN_HDK_VERSION})，请升级 NPU 驱动与固件后重试。" >&2',
          'fi',
          'npu-smi info',
          '',
          `echo "=== [2/${this.isNewBlMultiNode ? 6 : 5}] Host OS 与内核版本检查 ==="`,
          'cat /etc/os-release | grep -E "^(NAME|VERSION)=" || true',
          'uname -r',
          '',
          `echo "=== [3/${this.isNewBlMultiNode ? 6 : 5}] Host DDR 容量与锁页内存 (ulimit -l) 检查 ==="`,
          'free -g',
          'ulimit -l',
          '',
          `echo "=== [4/${this.isNewBlMultiNode ? 6 : 5}] 互联网卡 MTU 检查 ==="`,
          'NIC="${NIC_NAME:-{{NIC_NAME}}}"',
          'ip link show "$NIC" | grep -E "mtu|state" || echo "请确认网卡名: $NIC"',
          '',
          `echo "=== [5/${this.isNewBlMultiNode ? 6 : 5}] 权重盘空间与独立 NVMe 检查 ==="`,
          'df -h',
          'lsblk -d -o NAME,SIZE,MODEL,MOUNTPOINT',
          ...(this.isNewBlMultiNode ? [
            '',
            'echo "=== [6/6] 跨节点网络、SSH 互信与时钟同步检查 ==="',
            'command -v chronyc >/dev/null && chronyc tracking | head -n 5 || timedatectl status | grep -E "synchronized|NTP" || true',
            'command -v ibv_devinfo >/dev/null && ibv_devinfo -l || command -v hccn_tool >/dev/null && echo "hccn_tool 已就绪" || true',
            'for peer in "${PREFILL_HOST_IP:-}" "${DECODE_HOST_IP:-}"; do',
            '  [ -n "$peer" ] && ping -c 2 -W 1 "$peer" >/dev/null && echo "连通 OK: $peer" || ([ -n "$peer" ] && echo "连通失败: $peer")',
            'done'
          ] : [])
        ].join('\n'),
        verify_script: this.isNewBlPDDisagg && this.newBlForm.practice.proxy_mode === 'custom'
          ? [
              '#!/usr/bin/env bash',
              'set -euo pipefail',
              '# 客户自定义 Proxy 模式：内嵌轻量 Proxy Demo 编排 P / D',
              'PREFILL_URL="http://{{PREFILL_HOST_IP}}:8100"',
              'DECODE_URL="http://{{DECODE_HOST_IP}}:8200"',
              'TARGET_TTFT_MS="{{TARGET_TTFT_MS}}"',
              'TARGET_TPOT_MS="{{TARGET_TPOT_MS}}"',
              'echo "[VERIFY] Proxy Demo -> P=${PREFILL_URL} D=${DECODE_URL}"',
              'echo "[VERIFY] Target SLA: TTFT <= ${TARGET_TTFT_MS}ms, TPOT <= ${TARGET_TPOT_MS}ms"',
              '# TODO: 在此补充压测与 SLA 判定命令'
            ].join('\n')
          : [
              '#!/usr/bin/env bash',
              'set -euo pipefail',
              'ENDPOINT="http://{{PROXY_HOST_IP}}:8000/v1/chat/completions"',
              'TARGET_TTFT_MS="{{TARGET_TTFT_MS}}"',
              'TARGET_TPOT_MS="{{TARGET_TPOT_MS}}"',
              'echo "[VERIFY] Endpoint=${ENDPOINT}"',
              'echo "[VERIFY] Target SLA: TTFT <= ${TARGET_TTFT_MS}ms, TPOT <= ${TARGET_TPOT_MS}ms"',
              '# TODO: 在此补充压测命令（如 vllm bench serve / aisbench）'
            ].join('\n')
      };
      if (field === 'prefill_node_config' || field === 'decode_node_config' || field === 'colocated_node_config') {
        const r = field.replace('_node_config', '');
        this.roleSpec(r).launch_cmd = '';
      }
      this.newBlForm.practice[field] = templates[field] || '';
      if (field === 'preflight_script') {
        this.newBlForm.practice.preflight_script_name = '00_preflight.sh';
        this.showPreflightEditor = true;
      } else if (field === 'prefill_node_config' || field === 'decode_node_config' || field === 'colocated_node_config') {
        this.scriptToConfigItems(field.replace('_node_config', ''));
      } else if (field === 'deploy_config') {
        this.clusterEnvScriptToItems();
      }
      this.showToast('已填充标准模板，可按需修改或导入本地文件');
    },
    getTextByteLength(text) {
      if (!text) return 0;
      if (typeof TextEncoder !== 'undefined') return new TextEncoder().encode(String(text)).length;
      return String(text).length;
    },
    defaultContainerConfig() {
      return { view_mode: 'items', custom_override: false, extra_items: [], custom_script: '' };
    },
    containerCfg(role) {
      const p = (this.newBlForm && this.newBlForm.practice) || null;
      if (!p) return this.defaultContainerConfig();
      if (!p.container_configs || typeof p.container_configs !== 'object') {
        p.container_configs = {};
      }
      if (!p.container_configs[role]) {
        p.container_configs[role] = this.defaultContainerConfig();
      }
      if (!Array.isArray(p.container_configs[role].extra_items)) {
        p.container_configs[role].extra_items = [];
      }
      return p.container_configs[role];
    },
    addContainerConfigItem(role) {
      this.containerCfg(role).extra_items.push({ key: '', value: '' });
    },
    removeContainerConfigItem(role, idx) {
      this.containerCfg(role).extra_items.splice(idx, 1);
    },
    renderDockerRunFromConfig(role, cfgObj, legacyScript) {
      const cfg = cfgObj || this.containerCfg(role);
      const custom = String((cfg && cfg.custom_script) || '').trim();
      if (cfg && cfg.custom_override && custom) {
        return custom;
      }
      if (!cfg && String(legacyScript || '').trim()) {
        return String(legacyScript).trim();
      }
      const isProxy = role === 'proxy';
      const isMemcache = role === 'memcache' || role === 'kv_pool';
      const singleValFlags = ['--net', '--network', '--shm-size', '--ipc', '--pid', '--name', '--restart', '--entrypoint'];
      const canon = [
        { flag: '--name', token: '--name "${CONTAINER_NAME}"' },
        { flag: '--net', token: '--net=host' }
      ];
      if (!isProxy) {
        canon.push({ flag: '--shm-size', token: '--shm-size="${SHM_SIZE}"' });
        canon.push({ flag: '--ulimit-memlock', token: '--ulimit memlock=-1:-1' });
      }
      canon.push({ flag: '--env-file', token: '--env-file "${BUNDLE_ROOT}/config/cluster.env"' });
      if (!isProxy) {
        canon.push({ flag: '--driver-mount', token: '-v /usr/local/Ascend/driver:/usr/local/Ascend/driver' });
      }
      if (!isProxy && !isMemcache) {
        canon.push({ flag: '--weight-mount', token: '-v "${WEIGHT_DIR}:/models:ro"' });
      }
      canon.push({ flag: '--bundle-mount', token: '-v "${BUNDLE_ROOT}:/opt/ascend-bundle:ro"' });

      const extras = [];
      const items = (cfg && Array.isArray(cfg.extra_items)) ? cfg.extra_items : [];
      items.forEach(it => {
        const rawKey = String((it && it.key) || '').trim();
        const rawVal = String((it && it.value) || '').trim();
        if (!rawKey) return;
        const normKey = rawKey === '--network' ? '--net' : rawKey;
        if (singleValFlags.includes(rawKey)) {
          const idx = canon.findIndex(c => c.flag === normKey);
          const tok = rawVal ? (rawKey === '--shm-size' || rawKey === '--net' || rawKey === '--network' ? `${rawKey}=${rawVal}` : `${rawKey} ${rawVal}`) : rawKey;
          if (idx >= 0) {
            canon[idx].token = tok;
          } else {
            extras.push(tok);
          }
        } else {
          extras.push(rawVal ? `${rawKey} ${rawVal}` : rawKey);
        }
      });

      const lines = ['docker run -itd'];
      canon.forEach(c => lines.push('  ' + c.token));
      extras.forEach(t => lines.push('  ' + t));
      lines.push('  "${IMAGE_URI}" bash');
      return lines.join(' \\\n');
    },
    enableCustomDockerScript(role) {
      const cfg = this.containerCfg(role);
      if (!String(cfg.custom_script || '').trim()) {
        cfg.custom_script = this.renderDockerRunFromConfig(role, { ...cfg, custom_override: false });
      }
      cfg.custom_override = true;
      cfg.view_mode = 'script';
    },
    resetDockerToConvention(role) {
      const cfg = this.containerCfg(role);
      cfg.custom_override = false;
      cfg.custom_script = '';
    },
    getDetailDockerCfg(role) {
      const p = this.detailPractice || {};
      const key = role === 'kv_pool' ? 'memcache' : role;
      const cfgs = p.container_configs && typeof p.container_configs === 'object' ? p.container_configs : {};
      if (key === 'decode' && p.pd_same_container !== false && cfgs.prefill) {
        return cfgs.prefill;
      }
      return cfgs[key] || null;
    },
    getDetailDockerRun(role) {
      const p = this.detailPractice || {};
      const legacyKey = role === 'kv_pool' ? 'kv_pool_docker_args' : role + '_docker_args';
      const legacy = p[legacyKey] || (role === 'kv_pool' ? p.memcache_docker_args : '');
      const cfg = this.getDetailDockerCfg(role);
      return this.renderDockerRunFromConfig(role, cfg, legacy);
    },
    getDetailDockerModeLabel(role) {
      const p = this.detailPractice || {};
      const legacyKey = role === 'kv_pool' ? 'kv_pool_docker_args' : role + '_docker_args';
      const legacy = String(p[legacyKey] || (role === 'kv_pool' ? p.memcache_docker_args : '') || '').trim();
      const cfg = this.getDetailDockerCfg(role);
      if (cfg && cfg.custom_override && String(cfg.custom_script || '').trim()) return '自定义脚本';
      if (!cfg && legacy) return '自定义脚本';
      const count = cfg && Array.isArray(cfg.extra_items) ? cfg.extra_items.filter(it => it && String(it.key || '').trim()).length : 0;
      if (count > 0) return `标准约定 + ${count} 项自定义`;
      return '昇腾标准约定';
    },
    clearPreflightScript() {
      this.newBlForm.practice.preflight_script = '';
      this.newBlForm.practice.preflight_script_name = '';
      this.showPreflightEditor = false;
    },
    downloadPreflightScript() {
      const content = String((this.newBlForm.practice && this.newBlForm.practice.preflight_script) || '');
      if (!content) return;
      const filename = (this.newBlForm.practice && this.newBlForm.practice.preflight_script_name) || '00_preflight.sh';
      const blob = new Blob([content], { type: 'text/x-shellscript;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
    },
    triggerLocalFileImport(field) {
      this.pendingFileImportField = field;
      const el = this.$refs.delivFileInput;
      if (el) {
        el.value = '';
        el.click();
      }
    },
    handleLocalFileImport(event) {
      const file = event && event.target && event.target.files ? event.target.files[0] : null;
      const field = this.pendingFileImportField;
      if (!file || !field) return;
      if (file.size > 512 * 1024) {
        this.showToast('文件超过 512KB，建议放入外部归档仓并填写链接');
        return;
      }
      const reader = new FileReader();
      reader.onload = () => {
        this.newBlForm.practice[field] = String(reader.result || '');
        if (field === 'preflight_script') {
          this.newBlForm.practice.preflight_script_name = file.name;
        } else if (field === 'prefill_node_config' || field === 'decode_node_config' || field === 'colocated_node_config') {
          const r = field.replace('_node_config', '');
          this.syncParallelFromScript(r);
          this.scriptToConfigItems(r);
        } else if (field === 'deploy_config') {
          this.clusterEnvScriptToItems();
        }
        this.showToast(`已导入本地文件：${file.name}`);
      };
      reader.onerror = () => {
        this.showToast('读取本地文件失败');
      };
      reader.readAsText(file, 'utf-8');
    },
    goNewBlStep(step) {
      if (step === 2) {
        this.syncInheritedSlaMetrics();
      }
      this.newBlStep = step;
    },
    syncInheritedSlaMetrics() {
      const reqs = Array.isArray(this.newBlForm.sla_req_custom) ? this.newBlForm.sla_req_custom : [];
      if (!Array.isArray(this.newBlForm.sla_res_custom)) {
        this.newBlForm.sla_res_custom = [];
      }
      const resList = this.newBlForm.sla_res_custom;
      reqs.forEach(m => {
        const name = (m && m.name ? String(m.name) : '').trim();
        if (!name) return;
        const existing = resList.find(r => (r.name || '').trim() === name);
        if (existing) {
          existing.unit = m.unit || existing.unit || '';
          existing.target_ref = m.target || '';
          existing.inherited = true;
        } else {
          resList.push({
            name,
            measured: '',
            unit: m.unit || '',
            target_ref: m.target || '',
            inherited: true
          });
        }
      });
    },
    addNewBlSlaReqMetric() {
      this.newSlaReqDraft = { name: '', unit: '' };
      this.showAddSlaReq = true;
    },
    confirmAddSlaReqMetric() {
      const name = (this.newSlaReqDraft.name || '').trim();
      if (!name) {
        this.showToast('请输入自定义指标名称');
        return;
      }
      this.newBlForm.sla_req_custom.push({
        name,
        target: '',
        unit: (this.newSlaReqDraft.unit || '').trim()
      });
      this.syncInheritedSlaMetrics();
      this.showAddSlaReq = false;
      this.newSlaReqDraft = { name: '', unit: '' };
    },
    removeNewBlSlaReqMetric(idx) {
      const removed = this.newBlForm.sla_req_custom[idx];
      const removedName = removed && removed.name ? String(removed.name).trim() : '';
      this.newBlForm.sla_req_custom.splice(idx, 1);
      if (removedName && Array.isArray(this.newBlForm.sla_res_custom)) {
        const resIdx = this.newBlForm.sla_res_custom.findIndex(
          r => (r.name || '').trim() === removedName && r.inherited
        );
        if (resIdx >= 0) this.newBlForm.sla_res_custom.splice(resIdx, 1);
      }
    },
    addNewBlSlaResMetric() {
      this.newSlaResDraft = { name: '', unit: '' };
      this.showAddSlaRes = true;
    },
    confirmAddSlaResMetric() {
      const name = (this.newSlaResDraft.name || '').trim();
      if (!name) {
        this.showToast('请输入自定义指标名称');
        return;
      }
      this.newBlForm.sla_res_custom.push({
        name,
        measured: '',
        unit: (this.newSlaResDraft.unit || '').trim()
      });
      this.showAddSlaRes = false;
      this.newSlaResDraft = { name: '', unit: '' };
    },
    removeNewBlSlaResMetric(idx) {
      const item = this.newBlForm.sla_res_custom[idx];
      if (item && item.inherited) return;
      this.newBlForm.sla_res_custom.splice(idx, 1);
    },
    addExtraFile(role) {
      if (!Array.isArray(this.newBlForm.practice.extra_files)) {
        this.newBlForm.practice.extra_files = [];
      }
      const defaults = {
        prefill: 'launch_online_dp.py',
        decode: 'run_decode_worker.sh',
        proxy: 'proxy_routes.yaml',
        kv_pool: 'mmc-local.conf',
        colocated: 'extra_config.yaml'
      };
      this.newBlForm.practice.extra_files.push({
        role,
        filename: defaults[role] || 'extra.conf',
        content: ''
      });
    },
    removeExtraFile(idx) {
      if (Array.isArray(this.newBlForm.practice.extra_files)) {
        this.newBlForm.practice.extra_files.splice(idx, 1);
      }
    },
    extraFilesForRole(role) {
      const list = (this.newBlForm.practice && this.newBlForm.practice.extra_files) || [];
      return list.map((f, idx) => ({ f, idx })).filter(x => x.f && x.f.role === role);
    },
    pushExtraFileDeliverables(pushItem) {
      const roleCat = {
        prefill: 'startup_prefill',
        decode: 'startup_decode',
        proxy: 'proxy_router',
        kv_pool: 'kv_pool',
        colocated: 'startup_colocated'
      };
      const extras = (this.newBlForm.practice && this.newBlForm.practice.extra_files) || [];
      extras.forEach((f, idx) => {
        if (!f || !String(f.filename || '').trim() || !String(f.content || '').trim()) return;
        const fn = String(f.filename).trim();
        const ext = fn.split('.').pop().toLowerCase();
        const fmt = ext === 'py' ? 'python' : (ext === 'sh' ? 'bash' : (ext === 'yaml' || ext === 'yml' ? 'yaml' : (ext === 'ini' || ext === 'conf' ? 'ini' : 'text')));
        pushItem(roleCat[f.role] || 'env', `附加文件: ${fn}`, fn, fmt, f.content, 85 + idx);
      });
    },
    buildNewBlDeliverables() {
      const p = this.newBlForm.practice || {};
      const items = [];
      const pushItem = (category, title, filename, format, content, sortOrder) => {
        if (!content || !String(content).trim()) return;
        items.push({
          category, title, filename, format,
          content: String(content).trim(),
          description: title,
          sort_order: sortOrder
        });
      };
      if (p.external_repo_url) {
        pushItem('runbook', '外部配置归档仓链接', 'external_repo.txt', 'text', p.external_repo_url, 5);
      }
      if (this.isNewBlPDDisagg) {
        const proxyMode = p.proxy_mode === 'custom' ? 'custom' : 'bundled';
        pushItem('startup_prefill', 'Prefill 容器镜像地址', 'prefill_image.txt', 'text', p.prefill_image, 10);
        pushItem('startup_decode', 'Decode 容器镜像地址', 'decode_image.txt', 'text', p.decode_image, 20);
        if (proxyMode === 'bundled') {
          pushItem('proxy_router', 'Proxy 容器镜像地址', 'proxy_image.txt', 'text', p.proxy_image, 30);
        }
        if (this.isNewBlMemcache) {
          pushItem('kv_pool', 'KV池化 (Memcache) 镜像地址', 'memcache_image.txt', 'text', p.memcache_image, 35);
        }
        pushItem('startup_prefill', 'Prefill 模型权重制品', 'prefill_weight.txt', 'text', p.prefill_weight_uri, 40);
        pushItem('startup_decode', 'Decode 模型权重制品', 'decode_weight.txt', 'text', p.decode_weight_uri, 50);
        pushItem('env', '全局部署配置', 'deploy_config.yaml', 'yaml', p.deploy_config, 60);
        const roleStartupContent = (r) => {
          const rs = (p.role_specs && p.role_specs[r]) || null;
          if (rs && rs.start_mode === 'structured') {
            return this.renderRoleStartupScriptPreview(r);
          }
          return p[r + '_node_config'];
        };
        pushItem('startup_prefill', 'Prefill 服务启动配置', 'prefill.sh', 'bash', roleStartupContent('prefill'), 70);
        pushItem('startup_decode', 'Decode 服务启动配置', 'decode.sh', 'bash', roleStartupContent('decode'), 80);
        if (proxyMode === 'bundled') {
          pushItem('proxy_router', 'Proxy 服务启动配置', 'proxy.sh', 'bash', p.proxy_node_config, 90);
        }
        if (this.isNewBlMemcache) {
          pushItem('kv_pool', 'KV池化 (Memcache) 启动配置', 'kv_pool.sh', 'bash', p.memcache_node_config, 95);
        }
        pushItem('sla_benchmark', proxyMode === 'custom' ? '验证脚本（含 Proxy Demo 编排 P/D）' : '验收压测脚本', 'verify_sla.sh', 'bash', p.verify_script, 100);
        this.pushExtraFileDeliverables(pushItem);
      } else {
        pushItem('startup_colocated', '服务镜像地址', 'colocated_image.txt', 'text', p.colocated_image, 10);
        if (this.isNewBlMemcache) {
          pushItem('kv_pool', 'KV池化 (Memcache) 镜像地址', 'memcache_image.txt', 'text', p.memcache_image, 15);
        }
        pushItem('startup_colocated', '模型权重制品', 'colocated_weight.txt', 'text', p.colocated_weight_uri, 20);
        pushItem('env', '部署配置', 'deploy_config.yaml', 'yaml', p.deploy_config, 30);
        const rsCol = (p.role_specs && p.role_specs.colocated) || null;
        const colContent = (rsCol && rsCol.start_mode === 'structured') ? this.renderRoleStartupScriptPreview('colocated') : p.colocated_node_config;
        pushItem('startup_colocated', '服务节点配置', 'colocated.sh', 'bash', colContent, 40);
        if (this.isNewBlMemcache) {
          pushItem('kv_pool', 'KV池化 (Memcache) 启动配置', 'kv_pool.sh', 'bash', p.memcache_node_config, 50);
        }
        pushItem('sla_benchmark', '验收压测脚本', 'verify_sla.sh', 'bash', p.verify_script, 100);
        this.pushExtraFileDeliverables(pushItem);
      }
      return items;
    },
    onNewBlHardwareChange() {
      const card = (this.hardwareList || []).find(h => h.id === this.newBlForm.card_id);
      if (!card) {
        this.newBlForm.chip_model = '';
        this.newBlForm.node_form_factor = '';
        return;
      }
      this.newBlForm.chip_model = card.chip_model || '';
      this.newBlForm.node_form_factor = card.card_name || card.chip_model || '';
      if (card.interconnect_protocol) {
        this.newBlForm.deploy_hardware_config.interconnect_type = this.cardInterconnectLabel(card);
      }
      this.syncNewBlCards();
    },
    onNewBlDeployFormChange() {
      const cfg = this.newBlForm.deploy_hardware_config;
      if (cfg.deploy_form === 'card') {
        cfg.nodes = 1;
        cfg.cards_per_node = Math.min(cfg.cards_per_node || 2, 4);
        cfg.interconnect_type = 'PCIe';
        cfg.inter_node_network = '';
      } else if (cfg.deploy_form === 'superpod') {
        cfg.nodes = Math.max(cfg.nodes || 1, 1);
        cfg.cards_per_node = Math.max(cfg.cards_per_node || 64, 16);
        cfg.interconnect_type = 'UB / HCCS 全互联';
        cfg.inter_node_network = 'UB 跨超节点 / RoCE 400G';
      } else {
        cfg.nodes = Math.max(cfg.nodes || 1, 1);
        cfg.cards_per_node = 8;
        cfg.interconnect_type = 'HCCS';
        cfg.inter_node_network = 'RoCE v2 400G';
      }
      this.syncNewBlCards();
    },
    syncNewBlCards() {
      const cfg = this.newBlForm.deploy_hardware_config;
      const nodes = cfg.deploy_form === 'card' ? 1 : Math.max(1, Number(cfg.nodes) || 1);
      const perNode = Math.max(1, Number(cfg.cards_per_node) || 1);
      cfg.nodes = nodes;
      cfg.total_cards = cfg.deploy_form === 'superpod' ? perNode * nodes : nodes * perNode;
      this.newBlForm.node_count = nodes;
      if (nodes <= 1) {
        this.newBlForm.kv_pool_enabled = false;
        if (this.newBlForm.deploy_mode === 'PD-Memcache') {
          this.newBlForm.deploy_mode = 'PD-Disaggregated';
        }
        if (this.newBlDeliverableTab === 'kv_pool') {
          this.newBlDeliverableTab = this.isNewBlPDDisagg ? 'prefill' : 'colocated';
        }
      } else if (!this.isNewBlPDDisagg) {
        this.newBlForm.deploy_mode = this.newBlForm.kv_pool_enabled ? 'PD-Memcache' : 'PD-Disaggregated';
        this.newBlDeliverableTab = 'prefill';
      }
      this.newBlForm.npus_per_node = perNode;
      this.newBlForm.total_npus = cfg.total_cards;
      this.newBlForm.interconnect = cfg.interconnect_type + (cfg.inter_node_network ? ' / ' + cfg.inter_node_network : '');
      this.newBlForm.host_dram_gb = Number(cfg.host_ddr_gb) || 0;
    },
    weightDistributionLabel(val) {
      return val === 'local_sync' ? '各节点本地盘同步' : '共享存储挂载 (NFS/Lustre/SFS)';
    },
    multiNodeLauncherLabel(val) {
      if (val === 'ray') return 'Ray Cluster';
      if (val === 'ssh_script') return 'SSH 分布式脚本';
      return 'vLLM DP-RPC (Headless)';
    },
    hasHostRequirements(hr) {
      if (!hr || typeof hr !== 'object') return false;
      return !!(
        (hr.npu_driver_hdk && String(hr.npu_driver_hdk).trim()) ||
        (hr.npu_driver_hdk_uri && String(hr.npu_driver_hdk_uri).trim())
      );
    },
    formatBytes(n) {
      const num = Number(n) || 0;
      if (num < 1024) return `${num} B`;
      if (num < 1024 * 1024) return `${(num / 1024).toFixed(1)} KB`;
      return `${(num / (1024 * 1024)).toFixed(2)} MB`;
    },
    readAttachmentFile(file, category) {
      return new Promise((resolve, reject) => {
        if (file.size > 5 * 1024 * 1024) {
          reject(new Error(`文件「${file.name}」超过 5MB 上限`));
          return;
        }
        const lower = file.name.toLowerCase();
        const isBinary = /\.(zip|tar|gz|tgz|pdf|doc|docx|xlsx|xls|bin|png|jpg|jpeg)$/.test(lower);
        const reader = new FileReader();
        reader.onerror = () => reject(new Error(`读取文件「${file.name}」失败`));
        reader.onload = () => {
          if (isBinary) {
            const res = String(reader.result || '');
            const idx = res.indexOf(',');
            const b64 = idx >= 0 ? res.slice(idx + 1) : res;
            resolve({ filename: file.name, category, size_bytes: file.size, encoding: 'base64', content: b64, uploaded_at: new Date().toISOString().slice(0, 10) });
          } else {
            resolve({ filename: file.name, category, size_bytes: file.size, encoding: 'text', content: String(reader.result || ''), uploaded_at: new Date().toISOString().slice(0, 10) });
          }
        };
        if (isBinary) reader.readAsDataURL(file);
        else reader.readAsText(file, 'utf-8');
      });
    },
    triggerVerifyUpload() {
      if (this.$refs.verifyFileInput) {
        this.$refs.verifyFileInput.value = '';
        this.$refs.verifyFileInput.click();
      }
    },
    async handleVerifyFileUpload(evt) {
      const files = Array.from((evt.target && evt.target.files) || []);
      if (!files.length) return;
      if (!Array.isArray(this.newBlForm.practice.verify_attachments)) this.newBlForm.practice.verify_attachments = [];
      let added = 0;
      for (const f of files) {
        try {
          const item = await this.readAttachmentFile(f, this.verifyUploadCategory || '性能压测');
          this.newBlForm.practice.verify_attachments.push(item);
          added++;
        } catch (err) {
          this.showToast(err.message);
        }
      }
      if (added > 0) this.showToast(`已上传 ${added} 个测试附件`);
    },
    removeVerifyAttachment(idx) {
      this.newBlForm.practice.verify_attachments.splice(idx, 1);
    },
    triggerManualUpload() {
      if (this.$refs.manualFileInput) {
        this.$refs.manualFileInput.value = '';
        this.$refs.manualFileInput.click();
      }
    },
    async handleManualFileUpload(evt) {
      const files = Array.from((evt.target && evt.target.files) || []);
      if (!files.length) return;
      if (!Array.isArray(this.newBlForm.practice.manual_attachments)) this.newBlForm.practice.manual_attachments = [];
      let added = 0;
      for (const f of files) {
        try {
          const item = await this.readAttachmentFile(f, '手册');
          this.newBlForm.practice.manual_attachments.push(item);
          added++;
        } catch (err) {
          this.showToast(err.message);
        }
      }
      if (added > 0) this.showToast(`已上传 ${added} 份指导手册附件`);
    },
    removeManualAttachment(idx) {
      this.newBlForm.practice.manual_attachments.splice(idx, 1);
    },
    triggerProxyDocUpload() {
      if (this.$refs.proxyDocFileInput) {
        this.$refs.proxyDocFileInput.value = '';
        this.$refs.proxyDocFileInput.click();
      }
    },
    async handleProxyDocUpload(evt) {
      const files = Array.from((evt.target && evt.target.files) || []);
      if (!files.length) return;
      if (!Array.isArray(this.newBlForm.practice.proxy_interface_docs)) this.newBlForm.practice.proxy_interface_docs = [];
      let added = 0;
      for (const f of files) {
        try {
          const item = await this.readAttachmentFile(f, '接口文档');
          this.newBlForm.practice.proxy_interface_docs.push(item);
          added++;
        } catch (err) {
          this.showToast(err.message);
        }
      }
      if (added > 0) this.showToast(`已上传 ${added} 份接口说明文档`);
    },
    removeProxyDocAttachment(idx) {
      this.newBlForm.practice.proxy_interface_docs.splice(idx, 1);
    },
    downloadAttachment(att) {
      if (!att) return;
      let blob;
      if (att.encoding === 'base64') {
        const bin = atob(att.content || '');
        const bytes = new Uint8Array(bin.length);
        for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
        blob = new Blob([bytes], { type: 'application/octet-stream' });
      } else {
        blob = new Blob([att.content || ''], { type: 'text/plain;charset=utf-8' });
      }
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = att.filename || 'attachment';
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    },
    reuseScopeLabel(scope) {
      return scope === 'customer_specific' ? '客户定制' : '通用可复用';
    },
    restrictedItemLabel(item) {
      if (item === 'image') return '客户定制镜像';
      if (item === 'weight') return '客户特制权重';
      return item;
    },
    toggleRestrictedItem(item) {
      const p = this.newBlForm.practice;
      if (!Array.isArray(p.restricted_items)) p.restricted_items = [];
      const idx = p.restricted_items.indexOf(item);
      if (idx >= 0) p.restricted_items.splice(idx, 1);
      else p.restricted_items.push(item);
    },
    activeRecipeHasUnreplacedRestricted() {
      if (!this.activeRecipe || this.activeRecipe.reuse_scope !== 'customer_specific') return false;
      const rItems = this.activeRecipe.restricted_items || [];
      if (rItems.includes('image') && !(this.recForm.target_image_uri || '').trim()) return true;
      if (rItems.includes('weight') && !(this.recForm.target_weight_uri || '').trim()) return true;
      return false;
    },
    activeRecipePublicArtifacts() {
      if (!this.activeRecipe || !this.activeRecipe.model_name) return [];
      const target = String(this.activeRecipe.model_name).trim().toLowerCase();
      const rm = (this.registrySnapshot.models || []).find(m => String(m.name || '').trim().toLowerCase() === target);
      if (!rm) return [];
      return (this.registrySnapshot.artifacts || []).filter(a => a.modelId === rm.id);
    },
    onSelectReplacementWeight(evt) {
      const val = evt.target.value;
      if (val) {
        this.recForm.target_weight_uri = val;
      }
    },
    artifactOptionValue(a) {
      if (!a) return '';
      return a.weight_uri || a.model_variant || a.key || '';
    },
    findArtifactByUri(uri) {
      if (!uri) return null;
      return this.selectedBaselineModelArtifacts.find(
        a => a.weight_uri === uri || a.model_variant === uri || a.key === uri
      ) || null;
    },
    onNewBlModelChange() {
      const opt = this.baselineModelOptions.find(o => o.name === this.newBlForm.model_name);
      this.newBlForm.model_id = (opt && opt.backendModel) ? opt.backendModel.id : 0;
      const arts = this.selectedBaselineModelArtifacts;
      const p = this.newBlForm.practice || {};
      if (arts.length > 0) {
        this.newBlForm.artifact_key = arts[0].key;
        ['prefill_weight_uri', 'decode_weight_uri', 'colocated_weight_uri'].forEach(field => {
          if (p[field] && !this.findArtifactByUri(p[field])) {
            p[field] = '';
          }
        });
        this.onNewBlArtifactChange();
      } else {
        this.newBlForm.artifact_key = '';
        this.newBlForm.model_variant = '';
        this.newBlForm.weight_uri = '';
        if (!this.editingBaselineId) {
          p.prefill_weight_uri = '';
          p.decode_weight_uri = '';
          p.colocated_weight_uri = '';
        }
      }
    },
    onNewBlArtifactChange() {
      const art = this.selectedBaselineModelArtifacts.find(a => a.key === this.newBlForm.artifact_key);
      if (art) {
        this.newBlForm.model_variant = art.model_variant;
        this.newBlForm.quantization = art.quantization;
        const val = this.artifactOptionValue(art);
        if (val) {
          this.newBlForm.weight_uri = val;
        }
      }
    },
    async submitNewBaseline() {
      if (!this.newBlForm.code.trim()) {
        this.newBlStep = 1;
        this.showToast('请输入场景名');
        return;
      }
      if (!this.newBlForm.model_name) {
        this.newBlStep = 1;
        this.showToast('请选择使用模型');
        return;
      }
      if (!this.newBlForm.card_id || !this.newBlForm.chip_model) {
        this.newBlStep = 1;
        this.showToast('请选择设备型号（需先在设备档案库创建档案）');
        return;
      }
      this.syncNewBlCards();
      if (!this.newBlForm.model_variant) {
        this.newBlForm.model_variant = this.newBlForm.model_name;
      }
      if ((this.newBlForm.business_type || 'text_gen') === 'text_gen' && (!this.newBlForm.input_len_avg || !this.newBlForm.output_len_avg)) {
        this.newBlStep = 1;
        this.showToast('请填写负载特征中的输入/输出序列长度');
        return;
      }
      this.newBlForm.target_ttft_ms = Number(this.newBlForm.target_ttft_ms) || 0;
      this.newBlForm.target_tpot_ms = Number(this.newBlForm.target_tpot_ms) || 0;
      if (!this.newBlForm.node_count || !this.newBlForm.total_npus) {
        this.newBlStep = 1;
        this.showToast('请填写硬件资源中的节点数与卡数');
        return;
      }
      if (this.newBlForm.maturity === 'Draft' && this.newBlForm.publish_status === 'published') {
        this.goNewBlStep(1);
        this.showToast('调优中的基线不允许设为已发布状态');
        return;
      }
      if (!this.newBlForm.engine_name) {
        this.goNewBlStep(2);
        this.showToast('请选择推理框架');
        return;
      }
      this.newBlForm.ttft_p90_ms = Number(this.newBlForm.ttft_p90_ms) || 0;
      this.newBlForm.tpot_p90_ms = Number(this.newBlForm.tpot_p90_ms) || 0;
      this.syncInheritedSlaMetrics();
      try {
        // Ensure selected Model Registry model exists in backend SQLite models table
        if (!this.newBlForm.model_id) {
          const opt = this.baselineModelOptions.find(o => o.name === this.newBlForm.model_name);
          const rm = opt ? opt.registryModel : null;
          const fam = rm ? (this.registrySnapshot.families || []).find(f => f.id === rm.familyId) : null;
          const slug = this.newBlForm.model_name.toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
          const createdModel = await this.apiFetch('/api/v1/models', {
            method: 'POST',
            body: JSON.stringify({
              code: slug,
              name: this.newBlForm.model_name,
              family: fam ? fam.name : (rm ? rm.vendor : 'Custom'),
              vendor: rm ? (rm.vendor || '') : '',
              task_type: (rm && rm.taskType && rm.taskType[0]) ? rm.taskType[0] : 'LLM',
              arch_type: (rm && rm.architectureType && rm.architectureType[0]) ? rm.architectureType[0] : 'MoE',
              modalities: (rm && Array.isArray(rm.modalities) && rm.modalities.length) ? rm.modalities : ['Text'],
              simulation_supported: !!(rm && rm.simulationSupported),
              architecture_notes: rm ? (rm.description || '') : ''
            })
          });
          this.newBlForm.model_id = createdModel.id;
        }
        this.newBlForm.npus_per_node = Math.max(1, Math.floor(this.newBlForm.total_npus / Math.max(1, this.newBlForm.node_count)));
        this.newBlForm.ttft_avg_ms = +(this.newBlForm.ttft_p90_ms * 0.8).toFixed(1);
        this.newBlForm.tpot_avg_ms = +(this.newBlForm.tpot_p90_ms * 0.85).toFixed(1);
        this.newBlForm.throughput_per_npu_tps = +(this.newBlForm.total_throughput_tps / Math.max(1, this.newBlForm.total_npus)).toFixed(1);
        this.syncPDSameArtifacts();
        this.syncQuantizationFromWeights();
        const practice = this.newBlForm.practice || {};
        if (!practice.container_configs || typeof practice.container_configs !== 'object') {
          practice.container_configs = {};
        }
        if (this.isNewBlPDDisagg && practice.pd_same_container !== false) {
          const pCfg = this.containerCfg('prefill');
          practice.container_configs.decode = {
            view_mode: pCfg.view_mode,
            custom_override: !!pCfg.custom_override,
            extra_items: (pCfg.extra_items || []).map(it => ({ key: String((it && it.key) || ''), value: String((it && it.value) || '') })),
            custom_script: String(pCfg.custom_script || '')
          };
        }
        ['prefill', 'decode', 'proxy', 'memcache', 'colocated'].forEach(r => {
          const cfg = this.containerCfg(r);
          cfg.extra_items = (cfg.extra_items || []).filter(it => it && String(it.key || '').trim());
          practice[r + '_docker_args'] = cfg.custom_override ? String(cfg.custom_script || '').trim() : '';
        });
        if ((this.isNewBlPDDisagg || this.isNewBlMemcache) && practice.deploy_env_view !== 'script' && Array.isArray(practice.deploy_env_items) && practice.deploy_env_items.some(it => it && String(it.key || '').trim())) {
          this.clusterEnvItemsToScript();
        }
        const activeRoles = this.isNewBlPDDisagg ? ['prefill', 'decode'] : ['colocated'];
        activeRoles.forEach(r => {
          const rs = this.roleSpec(r);
          if (rs.view_mode !== 'script' && Array.isArray(rs.config_items) && rs.config_items.some(it => it && String(it.key || '').trim())) {
            this.configItemsToScript(r);
            rs.start_mode = 'script';
          } else if (String(practice[r + '_node_config'] || '').trim()) {
            this.syncParallelFromScript(r);
            this.parseScriptIntoRoleSpec(r, true);
            rs.start_mode = 'script';
          }
        });
        this.newBlForm.image_uri = this.isNewBlPDDisagg
          ? (practice.prefill_image || practice.decode_image || '')
          : (practice.colocated_image || '');
        this.newBlForm.weight_uri = this.isNewBlPDDisagg
          ? (practice.prefill_weight_uri || practice.decode_weight_uri || this.newBlForm.weight_uri || '')
          : (practice.colocated_weight_uri || this.newBlForm.weight_uri || '');
        const quantUpper = String(this.newBlForm.quantization || '').toUpperCase();
        if (quantUpper.includes('C8')) {
          this.newBlForm.kv_cache_dtype = 'int8';
        } else if (quantUpper.includes('FP8')) {
          this.newBlForm.kv_cache_dtype = 'fp8';
        } else if (quantUpper === 'FP16') {
          this.newBlForm.kv_cache_dtype = 'fp16';
        } else {
          this.newBlForm.kv_cache_dtype = 'bf16';
        }
        this.newBlForm.topology_summary = this.computedTopologySummary;
        const ts = this.newBlForm.topology_spec || {};
        const rsP = this.roleSpec('prefill');
        const rsD = this.roleSpec('decode');
        const rsC = this.roleSpec('colocated');
        const parallelConfig = this.isNewBlPDDisagg
          ? {
              prefill: {
                nodes: Math.max(1, Number(ts.p_instances) || 1) * (this.isNewBlMultiNode ? Math.max(1, Number(ts.p_nodes_per_instance) || 1) : 1),
                npus: Math.max(1, (Number(ts.p_tp) || 1) * (Number(ts.p_dp) || 1) * (Number(ts.p_pp) || 1) * (Number(ts.p_pcp) || 1)),
                tp: Math.max(1, Number(ts.p_tp) || 1),
                dp: Math.max(1, Number(ts.p_dp) || 1),
                pcp: Math.max(1, Number(ts.p_pcp) || 1),
                pp: Math.max(1, Number(ts.p_pp) || 1),
                ep: Math.max(1, Number(ts.p_ep) || 1),
                max_model_len: Number(rsP.max_model_len) || 0,
                max_num_seqs: Number(rsP.max_num_seqs) || 0,
                gpu_memory_utilization: Number(rsP.gpu_memory_utilization) || 0,
                enable_eplb: !!rsP.enable_eplb,
                enable_spec_decode: !!rsP.enable_spec_decode,
                spec_tokens: Number(rsP.spec_tokens) || 0
              },
              decode: {
                nodes: Math.max(1, Number(ts.d_instances) || 1) * (this.isNewBlMultiNode ? Math.max(1, Number(ts.d_nodes_per_instance) || 1) : 1),
                npus: Math.max(1, (Number(ts.d_tp) || 1) * (Number(ts.d_dp) || 1) * (Number(ts.d_pp) || 1)),
                tp: Math.max(1, Number(ts.d_tp) || 1),
                dp: Math.max(1, Number(ts.d_dp) || 1),
                pp: Math.max(1, Number(ts.d_pp) || 1),
                ep: Math.max(1, Number(ts.d_ep) || 1),
                max_model_len: Number(rsD.max_model_len) || 0,
                max_num_seqs: Number(rsD.max_num_seqs) || 0,
                gpu_memory_utilization: Number(rsD.gpu_memory_utilization) || 0,
                enable_eplb: !!rsD.enable_eplb,
                enable_spec_decode: !!rsD.enable_spec_decode,
                spec_tokens: Number(rsD.spec_tokens) || 0
              },
              kv_pool_enabled: this.isNewBlMemcache,
              enable_prefix_cache: !!rsP.enable_prefix_cache
            }
          : {
              colocated: {
                nodes: this.newBlForm.node_count || 1,
                npus: this.newBlForm.total_npus || 8,
                tp: Math.max(1, Number(ts.c_tp) || 1),
                dp: Math.max(1, Number(ts.c_dp) || 1),
                pp: Math.max(1, Number(ts.c_pp) || 1),
                ep: Math.max(1, Number(ts.c_ep) || 1),
                max_model_len: Number(rsC.max_model_len) || 0,
                max_num_seqs: Number(rsC.max_num_seqs) || 0,
                gpu_memory_utilization: Number(rsC.gpu_memory_utilization) || 0,
                enable_eplb: !!rsC.enable_eplb,
                enable_spec_decode: !!rsC.enable_spec_decode,
                spec_tokens: Number(rsC.spec_tokens) || 0
              },
              kv_pool_enabled: this.isNewBlMemcache,
              enable_prefix_cache: !!rsC.enable_prefix_cache
            };
        this.newBlForm.summary = this.newBlForm.title || this.newBlForm.summary || '';
        const bt = this.newBlForm.business_type || 'text_gen';
        const wp = this.newBlForm.workload_profile || {};
        const st = this.newBlForm.sla_targets || {};
        const sa = this.newBlForm.sla_achieved || {};
        const payload = {
          ...this.newBlForm,
          business_type: bt,
          workload_profile: bt === 'text_gen' ? null : {
            resolution: wp.resolution || '',
            steps: Number(wp.steps) || 0,
            batch_images: Number(wp.batch_images) || 0,
            input_audio_sec: Number(wp.input_audio_sec) || 0,
            output_audio_sec: Number(wp.output_audio_sec) || 0,
            video_duration_s: Number(wp.video_duration_s) || 0
          },
          sla_targets: bt === 'text_gen' ? null : {
            e2e_latency_s: Number(st.e2e_latency_s) || 0,
            images_per_min: Number(st.images_per_min) || 0,
            videos_per_min: Number(st.videos_per_min) || 0,
            ttfa_ms: Number(st.ttfa_ms) || 0,
            rtf: Number(st.rtf) || 0,
            qps: Number(st.qps) || 0
          },
          sla_achieved: bt === 'text_gen' ? null : {
            e2e_latency_s: Number(sa.e2e_latency_s) || 0,
            images_per_min: Number(sa.images_per_min) || 0,
            videos_per_min: Number(sa.videos_per_min) || 0,
            ttfa_ms: Number(sa.ttfa_ms) || 0,
            rtf: Number(sa.rtf) || 0,
            qps: Number(sa.qps) || 0
          },
          card_id: this.newBlForm.card_id || null,
          deploy_hardware_config: this.newBlForm.deploy_hardware_config,
          parallel_config: parallelConfig,
          profile_json: {
            card_id: this.newBlForm.card_id,
            deploy_hardware_config: this.newBlForm.deploy_hardware_config,
            topology_spec: ts,
            sla_requirements_custom: this.newBlForm.sla_req_custom || [],
            sla_results_custom: this.newBlForm.sla_res_custom || [],
            practice
          },
          deliverables: this.buildNewBlDeliverables()
        };
        if (this.editingBaselineId) {
          await this.apiFetch('/api/v1/baselines/' + this.editingBaselineId, {
            method: 'PUT', body: JSON.stringify(payload)
          });
          this.showNewBaselineModal = false;
          this.editingBaselineId = 0;
          this.showToast('场景基线已更新');
        } else {
          await this.apiFetch('/api/v1/baselines', {
            method: 'POST', body: JSON.stringify(payload)
          });
          this.showNewBaselineModal = false;
          this.showToast('新场景基线已入库');
        }
        await this.refreshAll();
      } catch (e) {
        this.showToast('入库失败: ' + e.message);
      }
    },

    openCreateModelModal() {
      this.modelForm = {
        id: 0, code: '', name: '', family: 'DeepSeek', task_type: 'LLM', arch_type: 'MoE',
        total_params_b: 500, active_params_b: 16, prefill_active_params_b: 8,
        attention_type: 'MLA', max_context_len: 131072, kv_bytes_per_token: 0,
        has_vision_tower: false, has_engram_memory: false, engram_size_gb: 0,
        spec_decode_method: '', tokenizer_mode: 'auto', reasoning_parser: '', tool_call_parser: '',
        architecture_notes: '', variants: [], baseline_count: 0
      };
      this.showModelModal = true;
    },
    openEditModelModal(m) {
      this.modelForm = JSON.parse(JSON.stringify(m));
      this.showModelModal = true;
    },
    async submitModelForm() {
      if (!this.modelForm.name || !this.modelForm.family) {
        this.showToast('请填写模型名称与模型家族');
        return;
      }
      if (this.modelForm.id && (this.modelForm.baseline_count || 0) > 0) {
        const ok = confirm(`注意：模型「${this.modelForm.name}」当前已被 ${this.modelForm.baseline_count} 条场景基线引用。\n\n更新模型基础档案将同步影响关联基线的展示与寻优推荐结果，确认继续更新吗？`);
        if (!ok) return;
      }
      try {
        if (this.modelForm.id) {
          await this.apiFetch('/api/v1/models/' + this.modelForm.id, {
            method: 'PUT', body: JSON.stringify(this.modelForm)
          });
          this.showToast('模型档案已更新');
        } else {
          await this.apiFetch('/api/v1/models', {
            method: 'POST', body: JSON.stringify(this.modelForm)
          });
          this.showToast('模型档案入库成功');
        }
        this.showModelModal = false;
        await this.refreshAll();
      } catch (e) {
        this.showToast('保存失败: ' + e.message);
      }
    },
    async deleteModel(m) {
      if ((m.baseline_count || 0) > 0) {
        this.showToast(`模型「${m.name}」已被 ${m.baseline_count} 条场景基线引用，不允许删除`);
        return;
      }
      if (!confirm(`确认永久删除模型档案「${m.name}」(${m.code})？`)) return;
      try {
        await this.apiFetch('/api/v1/models/' + m.id, { method: 'DELETE' });
        this.showToast('模型档案已删除');
        await this.refreshAll();
      } catch (e) {
        this.showToast('删除被拒绝: ' + e.message);
      }
    },

    resetModelFilter() {
      this.modelFilter = { keyword: '', family: '', arch_type: '', task_type: '' };
    },
    openModelVariantsModal(m) {
      this.selectedModelDetail = JSON.parse(JSON.stringify(m));
      this.editingVariantIdx = null;
    },
    closeModelVariantsModal() {
      this.selectedModelDetail = null;
      this.editingVariantIdx = null;
    },
    startAddVariant() {
      this.editingVariantIdx = -1;
      this.variantForm = {
        name: '', param_spec: '', checkpoint: '', quant_format: 'FP8',
        archive_url: '', internal_mirror_url: '', checksum: '',
        disk_gb: 0, min_vram_gb: 0, recommended_chips_str: 'Ascend 950PR, Ascend 950DT', notes: ''
      };
    },
    startEditVariant(idx, v) {
      this.editingVariantIdx = idx;
      this.variantForm = {
        ...v,
        recommended_chips_str: (v.recommended_chips || []).join(', ')
      };
    },
    async saveVariantToModel() {
      if (!this.variantForm.name || !this.variantForm.quant_format) {
        this.showToast('请填写版本名称与量化格式');
        return;
      }
      const chips = (this.variantForm.recommended_chips_str || '')
        .split(/[,，]/).map(s => s.trim()).filter(Boolean);
      const item = {
        name: this.variantForm.name,
        param_spec: this.variantForm.param_spec || '',
        checkpoint: this.variantForm.checkpoint || '',
        quant_format: this.variantForm.quant_format,
        archive_url: this.variantForm.archive_url || '',
        internal_mirror_url: this.variantForm.internal_mirror_url || '',
        checksum: this.variantForm.checksum || '',
        disk_gb: Number(this.variantForm.disk_gb) || 0,
        min_vram_gb: Number(this.variantForm.min_vram_gb) || 0,
        recommended_chips: chips,
        notes: this.variantForm.notes || ''
      };
      if ((this.selectedModelDetail.baseline_count || 0) > 0) {
        const ok = confirm(`该模型已被 ${this.selectedModelDetail.baseline_count} 条场景基线引用，确认更新其权重归档清单吗？`);
        if (!ok) return;
      }
      const variants = [...(this.selectedModelDetail.variants || [])];
      if (this.editingVariantIdx === -1) {
        variants.push(item);
      } else {
        variants[this.editingVariantIdx] = item;
      }
      const payload = { ...this.selectedModelDetail, variants };
      try {
        const updated = await this.apiFetch('/api/v1/models/' + this.selectedModelDetail.id, {
          method: 'PUT', body: JSON.stringify(payload)
        });
        this.selectedModelDetail = updated;
        this.editingVariantIdx = null;
        this.showToast('权重归档版本已保存');
        await this.refreshAll();
      } catch (e) {
        this.showToast('保存失败: ' + e.message);
      }
    },
    async removeVariantFromModel(idx) {
      const refHint = (this.selectedModelDetail.baseline_count || 0) > 0
        ? `\n⚠️ 注意：该模型已被 ${this.selectedModelDetail.baseline_count} 条场景基线引用！`
        : '';
      if (!confirm('确认删除该权重归档版本？' + refHint)) return;
      const variants = [...(this.selectedModelDetail.variants || [])];
      variants.splice(idx, 1);
      const payload = { ...this.selectedModelDetail, variants };
      try {
        const updated = await this.apiFetch('/api/v1/models/' + this.selectedModelDetail.id, {
          method: 'PUT', body: JSON.stringify(payload)
        });
        this.selectedModelDetail = updated;
        this.showToast('已删除权重归档版本');
        await this.refreshAll();
      } catch (e) {
        this.showToast('删除失败: ' + e.message);
      }
    }
  }
});

app.component('model-registry-module', window.ModelRegistryComponent);
app.component('hardware-registry-module', window.HardwareRegistryComponent);
app.mount('#app');
