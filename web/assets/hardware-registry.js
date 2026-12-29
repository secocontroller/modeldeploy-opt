// Enterprise Ascend Device Profile Registry Component (Backed by Go + SQLite REST API /api/v1/cards)
window.HardwareRegistryComponent = {
  name: 'HardwareRegistryComponent',
  props: {
    hardwareList: { type: Array, default: () => [] },
    baselines: { type: Array, default: () => [] },
    openCreateToken: { type: Number, default: 0 }
  },
  emits: ['notify', 'reload', 'recommend-chip', 'open-baseline'],
  data() {
    return {
      filter: {
        keyword: '',
        chipModel: '',
        formFactor: '',
        operatorProfile: ''
      },
      archGenerationOptions: [
        'A5',
        'A3',
        'A2'
      ],
      formFactorOptions: ['标准模组', 'PCIe标卡', '超节点模组'],
      interconnectProtocolOptions: ['UB', 'HCCS', '仅PCIe'],
      hostInterfaceOptions: [
        'PCIe Gen5 x16 (64GB/s)',
        'PCIe Gen4 x16 (32GB/s)',
        'PCIe Gen3 x16 (16GB/s)',
        'UB 灵衢互联'
      ],
      precisionOptions: ['BF16', 'FP16', 'FP8', 'MXFP8', 'MXFP4', 'INT8', 'W8A8', 'W4A8', 'W8A8C8'],
      chipModelOptions: [
        'Ascend 950PR',
        'Ascend 950DT',
        'Ascend 910C',
        'Ascend 910B2',
        'Ascend 910B3',
        'Ascend 910B4',
        'Ascend 310P'
      ],
      chipPresets: {
        'Ascend 950PR': {
          arch_generation: 'A5', form_factor: '超节点模组',
          hbm_capacity_gb: 128, hbm_bandwidth_gbs: 1600,
          fp16_bf16_tflops: 432, fp32_tflops: 216, fp8_tflops: 865, int8_tops: 865, mxfp4_tflops: 1730,
          ai_core_count: 32, cube_core_count: 32, vector_core_count: 64,
          interconnect_protocol: 'UB', interconnect_bandwidth_gbs: 840,
          host_interface: 'Host 112GB/s (msModeling)',
          supported_precisions: ['FP16', 'BF16', 'FP32', 'FP8', 'HIF8', 'MXFP8', 'MXFP4', 'INT8', 'W8A8', 'W8A8C8', 'W4A8', 'W4A8C8'],
          has_operator_profile: true, sim_hardware_name: 'ATLAS_950_486T_128G'
        },
        'Ascend 950DT': {
          arch_generation: 'A5', form_factor: '超节点模组',
          hbm_capacity_gb: 144, hbm_bandwidth_gbs: 4000,
          fp16_bf16_tflops: 432, fp32_tflops: 216, fp8_tflops: 865, int8_tops: 865, mxfp4_tflops: 1730,
          ai_core_count: 32, cube_core_count: 32, vector_core_count: 64,
          interconnect_protocol: 'UB', interconnect_bandwidth_gbs: 840,
          host_interface: 'Host 112GB/s (msModeling)',
          supported_precisions: ['FP16', 'BF16', 'FP32', 'FP8', 'HIF8', 'MXFP8', 'MXFP4', 'INT8', 'W8A8', 'W8A8C8', 'W4A8', 'W4A8C8'],
          has_operator_profile: true, sim_hardware_name: 'ATLAS_950_486T_144G'
        },
        'Ascend 910C': {
          arch_generation: 'A3', form_factor: '超节点模组',
          hbm_capacity_gb: 64, hbm_bandwidth_gbs: 1600,
          fp16_bf16_tflops: 376, fp8_tflops: null, int8_tops: 752, mxfp4_tflops: null, ai_core_count: 24,
          interconnect_protocol: 'HCCS', interconnect_bandwidth_gbs: 392,
          host_interface: 'PCIe Gen5 x16 (64GB/s)',
          supported_precisions: ['FP16', 'BF16', 'INT8', 'W8A8', 'W4A8', 'W8A8C8'],
          has_operator_profile: true, sim_hardware_name: 'ATLAS_910C_376T_64G'
        },
        'Ascend 910B2': {
          arch_generation: 'A2', form_factor: '标准模组',
          hbm_capacity_gb: 64, hbm_bandwidth_gbs: 1600,
          fp16_bf16_tflops: 376, fp8_tflops: null, int8_tops: 752, mxfp4_tflops: null, ai_core_count: 24,
          interconnect_protocol: 'HCCS', interconnect_bandwidth_gbs: 392,
          host_interface: 'PCIe Gen4 x16 (32GB/s)',
          supported_precisions: ['FP16', 'BF16', 'INT8', 'W8A8', 'W4A8'],
          has_operator_profile: true, sim_hardware_name: 'ATLAS_910B2_376T_64G'
        },
        'Ascend 910B3': {
          arch_generation: 'A2', form_factor: '标准模组',
          hbm_capacity_gb: 64, hbm_bandwidth_gbs: 1200,
          fp16_bf16_tflops: 313, fp8_tflops: null, int8_tops: 626, mxfp4_tflops: null, ai_core_count: 20,
          interconnect_protocol: 'HCCS', interconnect_bandwidth_gbs: 280,
          host_interface: 'PCIe Gen4 x16 (32GB/s)',
          supported_precisions: ['FP16', 'BF16', 'INT8', 'W8A8', 'W4A8'],
          has_operator_profile: true, sim_hardware_name: 'ATLAS_910B3_313T_64G'
        },
        'Ascend 910B4': {
          arch_generation: 'A2', form_factor: 'PCIe标卡',
          hbm_capacity_gb: 32, hbm_bandwidth_gbs: 1200,
          fp16_bf16_tflops: 280, fp8_tflops: null, int8_tops: 560, mxfp4_tflops: null, ai_core_count: 20,
          interconnect_protocol: '仅PCIe', interconnect_bandwidth_gbs: 32,
          host_interface: 'PCIe Gen4 x16 (32GB/s)',
          supported_precisions: ['FP16', 'BF16', 'INT8', 'W8A8', 'W4A8'],
          has_operator_profile: true, sim_hardware_name: ''
        },
        'Ascend 310P': {
          arch_generation: '310', form_factor: 'PCIe标卡',
          hbm_capacity_gb: 96, hbm_bandwidth_gbs: 408,
          fp16_bf16_tflops: 140, fp8_tflops: null, int8_tops: 280, mxfp4_tflops: null, ai_core_count: 16,
          interconnect_protocol: '仅PCIe', interconnect_bandwidth_gbs: 32,
          host_interface: 'PCIe Gen4 x16 (32GB/s)',
          supported_precisions: ['FP16', 'INT8', 'W8A8'],
          has_operator_profile: true, sim_hardware_name: ''
        }
      },

      inspectCard: null,
      linkedBaselinesExpanded: false,
      showFormModal: false,
      saving: false,
      formErrors: {},
      form: this.emptyForm(),
      chipSelectMode: 'Ascend 950PR',
      customChipModel: '',

      confirmDeleteCard: null
    };
  },
  watch: {
    openCreateToken(val) {
      if (val > 0) this.openCreateModal();
    }
  },
  computed: {
    chipFilterOptions() {
      const seen = new Set();
      const opts = [];
      (this.hardwareList || []).forEach(c => {
        const cm = (c.chip_model || '').trim();
        if (cm && !seen.has(cm)) {
          seen.add(cm);
          opts.push(cm);
        }
      });
      return opts;
    },
    filteredCards() {
      const kw = (this.filter.keyword || '').trim().toLowerCase();
      return (this.hardwareList || []).filter(c => {
        if (this.filter.chipModel && c.chip_model !== this.filter.chipModel) return false;
        if (this.filter.formFactor && c.form_factor !== this.filter.formFactor) return false;
        if (this.filter.operatorProfile === 'ready' && !c.has_operator_profile) return false;
        if (this.filter.operatorProfile === 'missing' && c.has_operator_profile) return false;
        if (kw) {
          const hay = [
            c.card_name,
            c.chip_model,
            c.arch_generation,
            c.form_factor,
            c.interconnect_protocol,
            c.sim_hardware_name,
            c.description,
            ...(c.supported_precisions || [])
          ].join(' ').toLowerCase();
          if (!hay.includes(kw)) return false;
        }
        return true;
      });
    },
    operatorProfileReadyCount() {
      return (this.hardwareList || []).filter(c => c.has_operator_profile).length;
    },
    fp8Mxfp4Count() {
      return (this.hardwareList || []).filter(c => c.fp8_tflops != null || c.mxfp4_tflops != null).length;
    },
    coveredBaselineCount() {
      return (this.hardwareList || []).reduce((sum, c) => sum + (c.baseline_count || 0), 0);
    },
    availableInterconnectProtocols() {
      if (this.form && this.form.form_factor === 'PCIe标卡') {
        return ['UB', '仅PCIe'];
      }
      if (this.form && (this.form.form_factor === '标准模组' || this.form.form_factor === '超节点模组')) {
        return ['UB', 'HCCS'];
      }
      return this.interconnectProtocolOptions;
    },
    availableHostInterfaces() {
      if (this.form && this.form.form_factor === 'PCIe标卡') {
        return this.hostInterfaceOptions.filter(hi => hi !== 'UB 灵衢互联');
      }
      return this.hostInterfaceOptions;
    },
    inspectLinkedBaselines() {
      if (!this.inspectCard) return [];
      return (this.baselines || []).filter(
        b => b.card_id === this.inspectCard.id || (!b.card_id && b.chip_model === this.inspectCard.chip_model)
      );
    }
  },
  methods: {
    displayName(card) {
      return (card && (card.card_name || card.chip_model)) || '-';
    },
    formatDate(iso) {
      if (!iso) return '—';
      return String(iso).slice(0, 10);
    },
    formatPeak(val, unit) {
      if (val === null || val === undefined || val === '') return '—';
      return `${val} ${unit}`;
    },
    formatInterconnect(card) {
      if (!card) return '—';
      const proto = card.interconnect_protocol || '—';
      const bw = Number(card.interconnect_bandwidth_gbs) || 0;
      return bw > 0 ? `${proto} ${bw} GB/s` : proto;
    },
    sameChipProfileCount(chipModel) {
      return (this.hardwareList || []).filter(c => c.chip_model === chipModel).length;
    },
    isDeleteLocked(card) {
      return (card.baseline_count || 0) > 0 && this.sameChipProfileCount(card.chip_model) <= 1;
    },
    emptyForm() {
      return {
        id: 0,
        // 1. 基本信息
        card_name: '',
        chip_model: 'Ascend 950PR',
        arch_generation: 'A5',
        form_factor: 'PCIe标卡',
        // 2. 计算与显存
        hbm_capacity_gb: 128,
        hbm_bandwidth_gbs: 1600,
        fp16_bf16_tflops: 500,
        fp32_tflops: 60,
        fp8_tflops: 1000,
        int8_tops: 1000,
        mxfp4_tflops: 2000,
        ai_core_count: 36,
        cube_core_count: 36,
        vector_core_count: 72,
        // 3. 互联与接口
        interconnect_protocol: 'UB',
        interconnect_bandwidth_gbs: 2000,
        host_interface: 'PCIe Gen5 x16 (64GB/s)',
        // 4. 仿真适配
        supported_precisions: ['FP16', 'BF16', 'FP32', 'FP8', 'MXFP8', 'MXFP4', 'INT8', 'W8A8', 'W4A8', 'W8A8C8', 'W4A8C8'],
        has_operator_profile: true,
        sim_hardware_name: 'ATLAS_950_500T_128G',
        description: '',
        baseline_count: 0
      };
    },
    openCreateModal() {
      this.formErrors = {};
      this.form = this.emptyForm();
      this.chipSelectMode = 'Ascend 950PR';
      this.customChipModel = '';
      this.showFormModal = true;
    },
    openEditModal(card) {
      this.formErrors = {};
      const chip = card.chip_model || 'Ascend 950PR';
      const inPresets = this.chipModelOptions.includes(chip);
      this.chipSelectMode = inPresets ? chip : '__CUSTOM__';
      this.customChipModel = inPresets ? '' : chip;
      this.form = {
        id: card.id,
        card_name: card.card_name || card.chip_model || '',
        chip_model: chip,
        arch_generation: String(card.arch_generation || 'A5').replace(/^Ascend\s+/i, ''),
        form_factor: card.form_factor === 'OAM模组' ? '标准模组' : (card.form_factor === '板载模组' ? '超节点模组' : (card.form_factor || '标准模组')),
        hbm_capacity_gb: card.hbm_capacity_gb || 64,
        hbm_bandwidth_gbs: card.hbm_bandwidth_gbs || 0,
        fp16_bf16_tflops: card.fp16_bf16_tflops != null ? card.fp16_bf16_tflops : '',
        fp32_tflops: card.fp32_tflops != null ? card.fp32_tflops : '',
        fp8_tflops: card.fp8_tflops != null ? card.fp8_tflops : '',
        int8_tops: card.int8_tops != null ? card.int8_tops : '',
        mxfp4_tflops: card.mxfp4_tflops != null ? card.mxfp4_tflops : '',
        ai_core_count: card.ai_core_count != null ? card.ai_core_count : '',
        cube_core_count: card.cube_core_count != null ? card.cube_core_count : (card.ai_core_count != null ? card.ai_core_count : ''),
        vector_core_count: card.vector_core_count != null ? card.vector_core_count : '',
        interconnect_protocol: card.interconnect_protocol || 'HCCS',
        interconnect_bandwidth_gbs: card.interconnect_bandwidth_gbs || 0,
        host_interface: card.host_interface || 'PCIe Gen5 x16 (64GB/s)',
        supported_precisions: [...(card.supported_precisions || [])],
        has_operator_profile: !!card.has_operator_profile,
        sim_hardware_name: card.sim_hardware_name || '',
        description: card.description || '',
        baseline_count: card.baseline_count || 0
      };
      this.showFormModal = true;
    },
    onChipSelectChange() {
      if (this.chipSelectMode === '__CUSTOM__') {
        this.form.chip_model = this.customChipModel.trim();
        return;
      }
      this.form.chip_model = this.chipSelectMode;
      if (!this.form.id && this.chipPresets[this.chipSelectMode]) {
        const p = this.chipPresets[this.chipSelectMode];
        this.form.arch_generation = p.arch_generation;
        this.form.form_factor = p.form_factor;
        this.form.hbm_capacity_gb = p.hbm_capacity_gb;
        this.form.hbm_bandwidth_gbs = p.hbm_bandwidth_gbs;
        this.form.fp16_bf16_tflops = p.fp16_bf16_tflops != null ? p.fp16_bf16_tflops : '';
        this.form.fp32_tflops = p.fp32_tflops != null ? p.fp32_tflops : '';
        this.form.fp8_tflops = p.fp8_tflops != null ? p.fp8_tflops : '';
        this.form.int8_tops = p.int8_tops != null ? p.int8_tops : '';
        this.form.mxfp4_tflops = p.mxfp4_tflops != null ? p.mxfp4_tflops : '';
        this.form.ai_core_count = p.ai_core_count != null ? p.ai_core_count : '';
        this.form.cube_core_count = p.cube_core_count != null ? p.cube_core_count : (p.ai_core_count != null ? p.ai_core_count : '');
        this.form.vector_core_count = p.vector_core_count != null ? p.vector_core_count : '';
        this.form.interconnect_protocol = p.interconnect_protocol;
        this.form.interconnect_bandwidth_gbs = p.interconnect_bandwidth_gbs;
        this.form.host_interface = p.host_interface;
        this.form.supported_precisions = [...p.supported_precisions];
        this.form.has_operator_profile = p.has_operator_profile;
        this.form.sim_hardware_name = p.sim_hardware_name || '';
      }
    },
    pcieBandwidthFromHost(hi) {
      const s = String(hi || '');
      if (s.includes('Gen5')) return 64;
      if (s.includes('Gen3')) return 16;
      return 32;
    },
    onFormFactorOrArchChange() {
      const ff = this.form.form_factor;
      const arch = this.form.arch_generation;
      if (ff === 'PCIe标卡') {
        if (arch === 'A5') {
          this.form.interconnect_protocol = 'UB';
          this.form.interconnect_bandwidth_gbs = 2000;
          this.form.host_interface = 'PCIe Gen5 x16 (64GB/s)';
        } else {
          this.form.interconnect_protocol = '仅PCIe';
          if (this.form.host_interface === 'UB 灵衢互联') {
            this.form.host_interface = 'PCIe Gen4 x16 (32GB/s)';
          }
          this.form.interconnect_bandwidth_gbs = this.pcieBandwidthFromHost(this.form.host_interface);
        }
        return;
      }
      if (ff === '超节点模组') {
        if (arch === 'A5') {
          this.form.interconnect_protocol = 'UB';
          this.form.interconnect_bandwidth_gbs = 2000;
          this.form.host_interface = 'UB 灵衢互联';
        } else {
          this.form.interconnect_protocol = 'HCCS';
          this.form.interconnect_bandwidth_gbs = 392;
          this.form.host_interface = 'PCIe Gen5 x16 (64GB/s)';
        }
        return;
      }
      // 标准模组
      if (arch === 'A5') {
        this.form.interconnect_protocol = 'UB';
        this.form.interconnect_bandwidth_gbs = 2000;
        if (this.form.host_interface === 'PCIe Gen4 x16 (32GB/s)') {
          this.form.host_interface = 'PCIe Gen5 x16 (64GB/s)';
        }
      } else {
        this.form.interconnect_protocol = 'HCCS';
        this.form.interconnect_bandwidth_gbs = 392;
        if (this.form.host_interface === 'UB 灵衢互联') {
          this.form.host_interface = 'PCIe Gen4 x16 (32GB/s)';
        }
      }
    },
    onInterconnectProtocolChange() {
      const proto = this.form.interconnect_protocol;
      if (proto === 'UB') {
        this.form.interconnect_bandwidth_gbs = 2000;
      } else if (proto === 'HCCS') {
        this.form.interconnect_bandwidth_gbs = 392;
      } else if (proto === '仅PCIe') {
        this.form.interconnect_bandwidth_gbs = this.pcieBandwidthFromHost(this.form.host_interface);
      }
    },
    onHostInterfaceChange() {
      if (this.form.interconnect_protocol === '仅PCIe') {
        this.form.interconnect_bandwidth_gbs = this.pcieBandwidthFromHost(this.form.host_interface);
      }
    },
    onCustomChipInput() {
      if (this.chipSelectMode === '__CUSTOM__') {
        this.form.chip_model = this.customChipModel;
      }
    },
    toggleArrayItem(arr, val) {
      const idx = arr.indexOf(val);
      if (idx >= 0) arr.splice(idx, 1);
      else arr.push(val);
    },
    nullableFloat(v) {
      if (v === '' || v === null || v === undefined) return null;
      const n = Number(v);
      return Number.isFinite(n) && n > 0 ? n : null;
    },
    nullableInt(v) {
      if (v === '' || v === null || v === undefined) return null;
      const n = Math.floor(Number(v));
      return Number.isFinite(n) && n > 0 ? n : null;
    },
    deriveSupportedPrecisions() {
      const precs = [];
      if (this.nullableFloat(this.form.fp16_bf16_tflops) !== null) {
        precs.push('FP16', 'BF16');
      }
      if (this.nullableFloat(this.form.fp32_tflops) !== null) {
        precs.push('FP32');
      }
      if (this.nullableFloat(this.form.fp8_tflops) !== null) {
        precs.push('FP8', 'MXFP8');
      }
      if (this.nullableFloat(this.form.mxfp4_tflops) !== null) {
        precs.push('MXFP4');
      }
      if (this.nullableFloat(this.form.int8_tops) !== null) {
        precs.push('INT8', 'W8A8', 'W4A8', 'W8A8C8', 'W4A8C8');
      }
      return Array.from(new Set(precs));
    },
    validateForm() {
      const errs = {};
      if (!this.form.card_name || !this.form.card_name.trim()) errs.card_name = '请输入型号名称';
      const resolvedChip = this.chipSelectMode === '__CUSTOM__' ? this.customChipModel.trim() : this.chipSelectMode;
      this.form.chip_model = resolvedChip;
      if (!resolvedChip) errs.chip_model = '请选择或输入芯片型号';
      if (!this.form.hbm_capacity_gb || Number(this.form.hbm_capacity_gb) <= 0) errs.hbm_capacity_gb = 'HBM 容量必须大于 0';
      if (this.form.has_operator_profile && (!this.form.sim_hardware_name || !this.form.sim_hardware_name.trim())) {
        errs.sim_hardware_name = '开启支持性能仿真后，必须填写仿真平台硬件名称';
      }
      this.formErrors = errs;
      return Object.keys(errs).length === 0;
    },
    async parseApiResponse(res) {
      const text = await res.text();
      let data = null;
      if (text) {
        try {
          data = JSON.parse(text);
        } catch (e) {
          if (res.status === 404 || res.status === 405) {
            throw new Error(`HTTP ${res.status}：当前访问的后端服务为旧版本，未包含 /api/v1/cards 接口，请停止占用 8090 端口的旧进程后刷新重试`);
          }
          throw new Error(`服务端返回了非 JSON 响应 (HTTP ${res.status})，请确认访问的是新版 ModBaseLib 服务`);
        }
      }
      if (!res.ok) {
        if ((res.status === 404 || res.status === 405) && (!data || !data.error)) {
          throw new Error(`HTTP ${res.status}：当前访问的后端服务为旧版本，未包含 /api/v1/cards 接口，请停止占用 8090 端口的旧进程后刷新重试`);
        }
        throw new Error((data && data.error) || `HTTP ${res.status}`);
      }
      return data || {};
    },
    async saveCard() {
      if (!this.validateForm()) return;
      if (this.form.id && this.form.baseline_count > 0) {
        const ok = window.confirm(
          `设备档案「${this.form.card_name}」(${this.form.chip_model}) 当前关联 ${this.form.baseline_count} 条场景基线，确认保存更新？`
        );
        if (!ok) return;
      }
      this.saving = true;
      try {
        const isEdit = !!this.form.id;
        const url = isEdit ? `/api/v1/cards/${this.form.id}` : '/api/v1/cards';
        const method = isEdit ? 'PUT' : 'POST';
        const payload = {
          card_name: this.form.card_name.trim(),
          chip_model: this.form.chip_model.trim(),
          arch_generation: this.form.arch_generation,
          form_factor: this.form.form_factor,
          hbm_capacity_gb: Number(this.form.hbm_capacity_gb) || 0,
          hbm_bandwidth_gbs: Number(this.form.hbm_bandwidth_gbs) || 0,
          fp16_bf16_tflops: this.nullableFloat(this.form.fp16_bf16_tflops),
          fp32_tflops: this.nullableFloat(this.form.fp32_tflops),
          fp8_tflops: this.nullableFloat(this.form.fp8_tflops),
          int8_tops: this.nullableFloat(this.form.int8_tops),
          mxfp4_tflops: this.nullableFloat(this.form.mxfp4_tflops),
          ai_core_count: this.nullableInt(this.form.cube_core_count),
          cube_core_count: this.nullableInt(this.form.cube_core_count),
          vector_core_count: this.nullableInt(this.form.vector_core_count),
          interconnect_protocol: this.form.interconnect_protocol,
          interconnect_bandwidth_gbs: Number(this.form.interconnect_bandwidth_gbs) || 0,
          host_interface: this.form.host_interface,
          supported_precisions: this.deriveSupportedPrecisions(),
          has_operator_profile: !!this.form.has_operator_profile,
          sim_hardware_name: this.form.has_operator_profile ? (this.form.sim_hardware_name || '').trim() : '',
          description: (this.form.description || '').trim()
        };
        const res = await fetch(url, {
          method,
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const data = await this.parseApiResponse(res);
        this.showFormModal = false;
        if (this.inspectCard && this.inspectCard.id === data.id) {
          this.inspectCard = data;
        }
        this.$emit('reload');
        this.$emit('notify', isEdit ? `已更新设备档案：${this.displayName(data)}` : `已新建设备档案：${this.displayName(data)}`);
      } catch (err) {
        this.$emit('notify', `保存失败：${err.message}`);
      } finally {
        this.saving = false;
      }
    },
    askDeleteCard(card) {
      if (this.isDeleteLocked(card)) {
        this.$emit('notify', `禁止删除：「${this.displayName(card)}」正被 ${card.baseline_count} 条场景基线引用。`);
        return;
      }
      this.confirmDeleteCard = card;
    },
    async executeDeleteCard() {
      if (!this.confirmDeleteCard) return;
      const target = this.confirmDeleteCard;
      try {
        const res = await fetch(`/api/v1/cards/${target.id}`, { method: 'DELETE' });
        await this.parseApiResponse(res);
        if (this.inspectCard && this.inspectCard.id === target.id) {
          this.inspectCard = null;
        }
        this.confirmDeleteCard = null;
        this.$emit('reload');
        this.$emit('notify', `已删除设备规格档案：${this.displayName(target)}`);
      } catch (err) {
        this.confirmDeleteCard = null;
        this.$emit('notify', `删除失败：${err.message}`);
      }
    },
    jumpRecommend(card) {
      this.inspectCard = null;
      this.$emit('recommend-chip', card.chip_model, card.id);
    },
    resetFilters() {
      this.filter = { keyword: '', chipModel: '', formFactor: '', operatorProfile: '' };
    },
    openCardDetail(card) {
      this.inspectCard = card;
      this.linkedBaselinesExpanded = false;
    },
    closeCardDetail() {
      this.inspectCard = null;
      this.linkedBaselinesExpanded = false;
    },
    deployFormBadge(b) {
      const form = (b.deploy_hardware_config && b.deploy_hardware_config.deploy_form) || 'node';
      if (form === 'card') return '单卡交付';
      if (form === 'superpod') return '超节点';
      return '标准节点';
    }
  },
  template: `
<div class="mr-root">
  <!-- ==================== LIST VIEW ==================== -->
  <div v-if="!inspectCard">
  <!-- KPI Summary -->
  <div class="summary-grid" style="grid-template-columns: repeat(3, minmax(0, 1fr));">
    <div class="kpi-card">
      <div class="kpi-label">设备总数</div>
      <div class="kpi-value">{{ hardwareList.length }} 款</div>
    </div>
    <div class="kpi-card">
      <div class="kpi-label">已支持性能仿真</div>
      <div class="kpi-value" style="color:var(--primary);">{{ operatorProfileReadyCount }} / {{ hardwareList.length }}</div>
    </div>
    <div class="kpi-card">
      <div class="kpi-label">已关联场景基线</div>
      <div class="kpi-value" style="color:var(--primary);">{{ coveredBaselineCount }} 条</div>
    </div>
  </div>

  <!-- Device List Card -->
  <div class="card">
    <!-- Filters -->
    <div class="filter-bar">
      <input class="form-control" v-model="filter.keyword" placeholder="搜索型号名称 / 芯片 / 互联 / 描述..." />
      <select class="form-control" v-model="filter.chipModel">
        <option value="">全部芯片类型</option>
        <option v-for="cm in chipFilterOptions" :key="cm" :value="cm">{{ cm }}</option>
      </select>
      <select class="form-control" v-model="filter.formFactor">
        <option value="">全部硬件形态</option>
        <option v-for="f in formFactorOptions" :key="f" :value="f">{{ f }}</option>
      </select>
      <select class="form-control" v-model="filter.operatorProfile">
        <option value="">全部仿真状态</option>
        <option value="ready">支持仿真</option>
        <option value="missing">暂不支持仿真</option>
      </select>
      <button class="btn btn-sm btn-primary" @click="openCreateModal">+ 新建设备档案</button>
    </div>

    <!-- Table -->
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>型号名称</th>
            <th>芯片 / 代际 / 硬件形态</th>
            <th>HBM 容量 &amp; 带宽</th>
            <th>Dense 峰值算力</th>
            <th>互联与主机接口</th>
            <th>仿真支持 / 基线</th>
            <th>更新时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="filteredCards.length === 0">
            <td colspan="8" style="text-align:center; padding:28px;" class="muted">暂无匹配的设备档案</td>
          </tr>
          <tr v-for="c in filteredCards" :key="c.id">
            <td>
              <a href="javascript:void(0)" class="mr-link" @click="openCardDetail(c)">{{ displayName(c) }}</a>
            </td>
            <td>
              <div class="mono" style="font-weight:600; font-size:12.5px;">{{ c.chip_model }}</div>
              <div class="muted" style="font-size:11.5px; margin-top:2px;">
                {{ c.arch_generation }} · {{ c.form_factor }}
              </div>
              <div v-if="c.cube_core_count || c.vector_core_count || c.ai_core_count" class="muted mono" style="font-size:11px; margin-top:2px;">
                {{ c.cube_core_count || c.ai_core_count || '—' }} Cube / {{ c.vector_core_count || '—' }} Vector
              </div>
            </td>
            <td class="mono" style="font-size:12px;">
              <div><b style="color:var(--primary);">{{ c.hbm_capacity_gb }} GB</b></div>
              <div class="muted">{{ c.hbm_bandwidth_gbs ? c.hbm_bandwidth_gbs + ' GB/s' : '—' }}</div>
            </td>
            <td class="mono" style="font-size:11.5px;">
              <div>MXFP4: <b>{{ formatPeak(c.mxfp4_tflops, 'T') }}</b> · FP8/MXFP8: <b>{{ formatPeak(c.fp8_tflops, 'T') }}</b></div>
              <div class="muted">BF16/FP16: {{ formatPeak(c.fp16_bf16_tflops, 'T') }} · FP32: {{ formatPeak(c.fp32_tflops, 'T') }}</div>
            </td>
            <td style="font-size:12px;">
              <div class="mono" style="font-weight:600;">{{ formatInterconnect(c) }}</div>
              <div class="muted mono">{{ c.host_interface || '—' }}</div>
            </td>
            <td>
              <div>
                <span class="badge" :class="c.has_operator_profile ? 'badge-green' : 'badge-gray'">
                  {{ c.has_operator_profile ? '支持仿真' : '暂不支持' }}
                </span>
              </div>
              <div v-if="c.has_operator_profile && c.sim_hardware_name" class="muted mono" style="font-size:11px; margin-top:3px;">{{ c.sim_hardware_name }}</div>
              <div class="muted mono" style="font-size:11.5px; margin-top:2px;">关联基线 {{ c.baseline_count || 0 }} 条</div>
            </td>
            <td class="mono muted" style="font-size:12px; white-space:nowrap;">{{ formatDate(c.updated_at) }}</td>
            <td>
              <div style="display:flex; gap:4px; flex-wrap:wrap;">
                <button class="btn btn-xs btn-primary" @click="openCardDetail(c)">查看</button>
                <button class="btn btn-xs btn-outline" @click="openEditModal(c)">编辑</button>
                <button
                  class="btn btn-xs btn-danger"
                  :disabled="isDeleteLocked(c)"
                  :title="isDeleteLocked(c) ? '该设备正被场景基线引用，禁止删除' : '删除该设备档案'"
                  @click="askDeleteCard(c)"
                >删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
  </div>

  <!-- ==================== FULL-PAGE DEVICE DETAIL (Aligned with Model Registry Style) ==================== -->
  <div v-if="inspectCard">
    <div class="mr-subheader">
      <div style="display:flex; align-items:center; gap:10px; flex-wrap:wrap;">
        <div class="mr-breadcrumb">
          <a href="javascript:void(0)" class="mr-bc-link" @click="closeCardDetail">设备档案库</a>
          <span class="mr-bc-sep">/</span>
          <a href="javascript:void(0)" class="mr-bc-link" @click="closeCardDetail">设备列表</a>
          <span class="mr-bc-sep">/</span>
          <span class="mr-bc-current">{{ displayName(inspectCard) }}</span>
        </div>
      </div>
      <button class="btn btn-sm btn-outline" @click="closeCardDetail">← 返回设备列表</button>
    </div>

    <div class="card">
      <div class="card-header" style="display:flex; justify-content:space-between; align-items:center; gap:12px; flex-wrap:nowrap;">
        <div style="display:flex; align-items:center; gap:8px; flex-wrap:wrap; min-width:0;">
          <h2 style="margin:0; font-size:20px;">{{ displayName(inspectCard) }}</h2>
          <span class="badge badge-blue">{{ inspectCard.arch_generation }}</span>
          <span class="badge badge-gray">{{ inspectCard.form_factor }}</span>
          <span class="badge" :class="inspectCard.has_operator_profile ? 'badge-green' : 'badge-gray'">
            {{ inspectCard.has_operator_profile ? '支持仿真' : '暂不支持' }}
          </span>
        </div>
        <div style="display:flex; gap:8px; flex-shrink:0; white-space:nowrap;">
          <button class="btn btn-sm btn-outline" @click="openEditModal(inspectCard)">编辑设备</button>
          <button
            class="btn btn-sm btn-danger"
            :disabled="isDeleteLocked(inspectCard)"
            :title="isDeleteLocked(inspectCard) ? '该设备正被场景基线引用，禁止删除' : '删除该设备档案'"
            @click="askDeleteCard(inspectCard)"
          >删除设备</button>
        </div>
      </div>

      <div class="detail-meta-strip">
        <div><span class="muted">芯片型号</span><b class="mono">{{ inspectCard.chip_model }}</b></div>
        <div><span class="muted">架构代际</span><b>{{ inspectCard.arch_generation }}</b></div>
        <div><span class="muted">硬件形态</span><b>{{ inspectCard.form_factor }}</b></div>
        <div><span class="muted">HBM 容量 / 带宽</span><b class="mono">{{ inspectCard.hbm_capacity_gb }} GB / {{ inspectCard.hbm_bandwidth_gbs ? inspectCard.hbm_bandwidth_gbs + ' GB/s' : '—' }}</b></div>
        <div><span class="muted">Cube / Vector</span><b class="mono">{{ inspectCard.cube_core_count || inspectCard.ai_core_count || '—' }} / {{ inspectCard.vector_core_count || '—' }}</b></div>
        <div><span class="muted">卡间互联</span><b class="mono">{{ formatInterconnect(inspectCard) }}</b></div>
        <div><span class="muted">关联基线数</span><b class="mono">{{ inspectLinkedBaselines.length }}</b></div>
      </div>

      <div class="table-wrap" style="margin-top:14px;">
        <table class="kv-table">
          <tbody>
            <tr><th>型号名称</th><td><b>{{ inspectCard.card_name }}</b></td><th>芯片型号</th><td class="mono">{{ inspectCard.chip_model }}</td></tr>
            <tr><th>架构代际</th><td>{{ inspectCard.arch_generation }}</td><th>硬件形态</th><td>{{ inspectCard.form_factor }}</td></tr>
            <tr><th>HBM 容量</th><td class="mono"><b style="color:var(--primary);">{{ inspectCard.hbm_capacity_gb }} GB</b></td><th>HBM 带宽</th><td class="mono">{{ inspectCard.hbm_bandwidth_gbs ? inspectCard.hbm_bandwidth_gbs + ' GB/s' : '—' }}</td></tr>
            <tr><th>Cube Core 数量</th><td class="mono">{{ (inspectCard.cube_core_count || inspectCard.ai_core_count) ? (inspectCard.cube_core_count || inspectCard.ai_core_count) + ' 核' : '—' }}</td><th>Vector Core 数量</th><td class="mono">{{ inspectCard.vector_core_count ? inspectCard.vector_core_count + ' 核' : '—' }}</td></tr>
            <tr><th>MXFP4 算力</th><td class="mono">{{ formatPeak(inspectCard.mxfp4_tflops, 'TFLOPS') }}</td><th>FP8/MXFP8 算力</th><td class="mono">{{ formatPeak(inspectCard.fp8_tflops, 'TFLOPS') }}</td></tr>
            <tr><th>BF16/FP16 算力</th><td class="mono">{{ formatPeak(inspectCard.fp16_bf16_tflops, 'TFLOPS') }}</td><th>FP32 算力</th><td class="mono">{{ formatPeak(inspectCard.fp32_tflops, 'TFLOPS') }}</td></tr>
            <tr><th>INT8 算力</th><td class="mono">{{ formatPeak(inspectCard.int8_tops, 'TOPS') }}</td><th>卡间互联协议与带宽</th><td class="mono">{{ formatInterconnect(inspectCard) }}</td></tr>
            <tr><th>主机接口</th><td class="mono">{{ inspectCard.host_interface || '—' }}</td><th>仿真平台硬件名称</th><td class="mono">{{ (inspectCard.has_operator_profile && inspectCard.sim_hardware_name) ? inspectCard.sim_hardware_name : '—' }}</td></tr>
            <tr>
              <th>仿真支持状态</th>
              <td>
                <span class="badge" :class="inspectCard.has_operator_profile ? 'badge-green' : 'badge-gray'">
                  {{ inspectCard.has_operator_profile ? '支持仿真' : '暂不支持' }}
                </span>
              </td>
              <th>更新时间</th>
              <td class="mono">{{ formatDate(inspectCard.updated_at) }}</td>
            </tr>
            <tr><th>描述说明</th><td colspan="3">{{ inspectCard.description || '—' }}</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Collapsible Linked Baselines Card -->
    <div class="card" style="margin-top:14px;">
      <div class="card-header" style="margin-bottom:0; cursor:pointer;" @click="linkedBaselinesExpanded = !linkedBaselinesExpanded">
        <h4 style="margin:0; font-size:14px;">已关联的场景基线 ({{ inspectLinkedBaselines.length }})</h4>
        <button type="button" class="btn btn-xs btn-outline" @click.stop="linkedBaselinesExpanded = !linkedBaselinesExpanded">
          {{ linkedBaselinesExpanded ? '收起 ▾' : '展开 ▸' }}
        </button>
      </div>
      <div v-if="linkedBaselinesExpanded" style="margin-top:12px;">
        <div v-if="inspectLinkedBaselines.length === 0" class="muted" style="font-size:12.5px;">
          当前尚无绑定设备「{{ inspectCard.card_name }}」的场景基线。
        </div>
        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>基线标题</th>
                <th>模型</th>
                <th>交付形态 / 规模</th>
                <th>实测 SLA (P90)</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="b in inspectLinkedBaselines" :key="b.id">
                <td>
                  <a href="javascript:void(0)" class="mr-link mono" style="font-size:12px;" title="点击查看基线详情" @click="$emit('open-baseline', b.id)">{{ b.code }}</a>
                  <div style="font-size:12px; font-weight:600; margin-top:2px;">
                    <a href="javascript:void(0)" class="mr-link" style="color:#0f172a;" title="点击查看基线详情" @click="$emit('open-baseline', b.id)">{{ b.title }}</a>
                  </div>
                </td>
                <td style="font-size:12px;">{{ b.model_name }}<div class="muted">{{ b.quantization }}</div></td>
                <td style="font-size:12px;">
                  <span class="badge badge-gray">{{ deployFormBadge(b) }}</span>
                  <div class="muted">{{ b.node_count }}N/{{ b.total_npus }}C · {{ b.deploy_mode }}</div>
                </td>
                <td class="mono" style="font-size:11.5px;">TTFT {{ b.ttft_p90_ms }}ms<br/>TPOT {{ b.tpot_p90_ms }}ms</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>

  <!-- Create / Edit Device Modal (4 Grouped Cards) -->
  <div v-if="showFormModal" class="modal-backdrop" @click.self="showFormModal = false">
    <div class="modal" style="max-width:900px;">
      <div class="modal-header">
        <h3 style="margin:0;">{{ form.id ? '编辑设备档案：' + form.card_name : '新建设备档案' }}</h3>
      </div>
      <div class="modal-body" style="padding:18px 22px;">
        <div v-if="form.id && form.baseline_count > 0" class="alert alert-amber" style="margin-bottom:14px;">
          ⚠️ 设备 <b>{{ form.card_name }}</b> 当前关联 <b>{{ form.baseline_count }}</b> 条场景基线，请谨慎修改显存与仿真适配状态。
        </div>

        <!-- Section 1: 基本信息 -->
        <div class="bl-section">
          <h4>1. 基本信息</h4>
          <div class="grid-2" style="gap:12px;">
            <div class="form-group">
              <label>型号名称 <span class="req">*</span></label>
              <input class="form-control" v-model="form.card_name" placeholder="如 Atlas 300I Duo / Ascend 950PR" />
              <div v-if="formErrors.card_name" class="field-error">{{ formErrors.card_name }}</div>
            </div>
            <div class="form-group">
              <label>芯片型号 <span class="req">*</span></label>
              <select class="form-control" v-model="chipSelectMode" @change="onChipSelectChange">
                <option v-for="c in chipModelOptions" :key="c" :value="c">{{ c }}</option>
                <option value="__CUSTOM__">其它（自定义芯片型号）</option>
              </select>
              <input
                v-if="chipSelectMode === '__CUSTOM__'"
                class="form-control"
                style="margin-top:6px;"
                v-model="customChipModel"
                @input="onCustomChipInput"
                placeholder="输入自定义芯片代号"
              />
              <div v-if="formErrors.chip_model" class="field-error">{{ formErrors.chip_model }}</div>
            </div>
            <div class="form-group">
              <label>架构代际 <span class="req">*</span></label>
              <select class="form-control" v-model="form.arch_generation" @change="onFormFactorOrArchChange">
                <option v-for="g in archGenerationOptions" :key="g" :value="g">{{ g }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>硬件形态 <span class="req">*</span></label>
              <select class="form-control" v-model="form.form_factor" @change="onFormFactorOrArchChange">
                <option v-for="f in formFactorOptions" :key="f" :value="f">{{ f }}</option>
              </select>
            </div>
            <div class="form-group" style="grid-column:span 2;">
              <label>描述说明</label>
              <textarea class="form-control" rows="2" v-model="form.description" placeholder="适用场景、典型交付形态及补丁注意事项..."></textarea>
            </div>
          </div>
        </div>

        <!-- Section 2: 计算与显存 -->
        <div class="bl-section">
          <h4>2. 计算与显存</h4>
          <div class="grid-3" style="gap:12px;">
            <div class="form-group">
              <label>HBM 容量 (GB) <span class="req">*</span></label>
              <input type="number" step="0.1" class="form-control" v-model.number="form.hbm_capacity_gb" min="1" />
              <div v-if="formErrors.hbm_capacity_gb" class="field-error">{{ formErrors.hbm_capacity_gb }}</div>
            </div>
            <div class="form-group">
              <label>HBM 带宽 (GB/s)</label>
              <input type="number" step="0.1" class="form-control" v-model.number="form.hbm_bandwidth_gbs" min="0" placeholder="如 1600 / 4000" />
            </div>
            <div class="form-group">
              <label>Cube Core 数量</label>
              <input type="number" class="form-control" v-model="form.cube_core_count" min="1" placeholder="如 36 / 32 / 28" />
            </div>
            <div class="form-group">
              <label>Vector Core 数量</label>
              <input type="number" class="form-control" v-model="form.vector_core_count" min="1" placeholder="如 72 / 64 / 56" />
            </div>
            <div class="form-group">
              <label>MXFP4 算力 (TFLOPS)</label>
              <input type="number" step="0.1" class="form-control" v-model="form.mxfp4_tflops" placeholder="不支持请留空" />
            </div>
            <div class="form-group">
              <label>FP8/MXFP8 算力 (TFLOPS)</label>
              <input type="number" step="0.1" class="form-control" v-model="form.fp8_tflops" placeholder="不支持请留空" />
            </div>
            <div class="form-group">
              <label>BF16/FP16 算力 (TFLOPS)</label>
              <input type="number" step="0.1" class="form-control" v-model="form.fp16_bf16_tflops" placeholder="不支持请留空" />
            </div>
            <div class="form-group">
              <label>FP32 算力 (TFLOPS)</label>
              <input type="number" step="0.1" class="form-control" v-model="form.fp32_tflops" placeholder="不支持请留空" />
            </div>
            <div class="form-group">
              <label>INT8 算力 (TOPS)</label>
              <input type="number" step="0.1" class="form-control" v-model="form.int8_tops" placeholder="不支持请留空" />
            </div>
          </div>
        </div>

        <!-- Section 3: 互联与接口 -->
        <div class="bl-section">
          <h4>3. 互联与接口</h4>
          <div class="grid-3" style="gap:12px;">
            <div class="form-group">
              <label>卡间互联协议</label>
              <select class="form-control" v-model="form.interconnect_protocol" @change="onInterconnectProtocolChange">
                <option v-for="p in availableInterconnectProtocols" :key="p" :value="p">{{ p }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>双向互联带宽 (GB/s)</label>
              <input type="number" step="1" class="form-control" v-model.number="form.interconnect_bandwidth_gbs" min="0" placeholder="如 2000 / 392" />
            </div>
            <div class="form-group">
              <label>主机接口</label>
              <select class="form-control" v-model="form.host_interface" @change="onHostInterfaceChange">
                <option v-for="hi in availableHostInterfaces" :key="hi" :value="hi">{{ hi }}</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Section 4: 仿真适配 -->
        <div class="bl-section" style="margin-bottom:0;">
          <h4>4. 仿真适配</h4>
          <div style="display:flex; align-items:flex-end; gap:16px; flex-wrap:wrap;">
            <div style="background:#f8fafc; border:1px solid var(--border); border-radius:8px; padding:9px 14px; flex:0 0 auto;">
              <label style="display:inline-flex; align-items:center; gap:8px; margin:0; cursor:pointer; font-weight:600; font-size:13px; white-space:nowrap;">
                <input type="checkbox" v-model="form.has_operator_profile" />
                <span>已支持仿真建模</span>
              </label>
            </div>

            <div v-if="form.has_operator_profile" class="form-group" style="margin-bottom:0; flex:1 1 260px; min-width:220px;">
              <label>仿真平台硬件名称 <span class="req">*</span></label>
              <input class="form-control mono" v-model="form.sim_hardware_name" placeholder="如 ATLAS_950_485T_128G" />
              <div v-if="formErrors.sim_hardware_name" class="field-error">{{ formErrors.sim_hardware_name }}</div>
            </div>
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button class="btn btn-outline" @click="showFormModal = false">取消</button>
        <button class="btn btn-primary" :disabled="saving" @click="saveCard">
          {{ saving ? '保存中...' : '保存' }}
        </button>
      </div>
    </div>
  </div>

  <!-- Delete Confirm Modal -->
  <div v-if="confirmDeleteCard" class="modal-backdrop" @click.self="confirmDeleteCard = null">
    <div class="modal" style="max-width:460px;">
      <div class="modal-header">
        <h3>确认删除设备档案</h3>
        <button class="btn btn-sm btn-outline" @click="confirmDeleteCard = null">关闭</button>
      </div>
      <div class="modal-body">
        确认删除设备档案「<b>{{ displayName(confirmDeleteCard) }}</b>」（芯片：{{ confirmDeleteCard.chip_model }}）？此操作不可撤销。
      </div>
      <div class="modal-footer">
        <button class="btn btn-outline" @click="confirmDeleteCard = null">取消</button>
        <button class="btn btn-danger" @click="executeDeleteCard">确认删除</button>
      </div>
    </div>
  </div>
</div>
`
};
