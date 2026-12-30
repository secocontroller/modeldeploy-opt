// Enterprise Model Registry Vue 3 Component (Simplified 3-Tier Architecture)
// Hierarchy: ModelFamily -> ModelProfile -> ModelArtifact (with versionTag / checkpoint attribute)
// Views: Model List, Model Families, 3-Step Create/Edit Model Wizard, Model Detail (2 Tabs: Basic Info & Weight Artifacts)

window.ModelRegistryComponent = {
  props: {
    initialPage: { type: String, default: 'list' },
    navToken: { type: Number, default: 0 },
    baselines: { type: Array, default: () => [] },
    hardwareList: { type: Array, default: () => [] }
  },
  emits: ['notify', 'recommend-model', 'page-change', 'open-baseline'],
  data() {
    const store = window.ModelRegistryStore;
    const db = store.load();
    return {
      store,
      db,
      page: this.initialPage || 'list', // 'list' | 'families' | 'create' | 'detail'
      detailTab: 'basic', // 'basic' | 'artifacts'
      linkedBaselinesExpanded: false,
      editTab: 'basic', // 'basic' | 'artifacts'
      selectedModelId: null,

      // Model List Filters, Sorting & Pagination
      listFilter: { keyword: '', familyId: '', taskType: '', archType: '', modality: '' },
      listSortBy: 'updatedAt', // 'updatedAt' | 'name'
      listSortDir: 'desc',
      listPage: 1,
      listPageSize: 10,

      // Family Management
      familySearch: '',
      showFamilyDrawer: false,
      familyForm: { id: '', name: '', vendor: '', description: '' },
      familyErrors: {},

      // Create / Edit Model Profile (Modal)
      showModelFormModal: false,
      modelFormMode: 'create', // 'create' | 'edit'
      wizardStep: 1, // 1: Identity & Architecture, 2: Weight Artifacts (Optional), 3: Preview & Confirm
      modelForm: {
        id: '',
        familyId: '',
        name: '',
        hfModelId: '',
        vendor: '',
        description: '',
        taskType: [],
        architectureType: [],
        modalities: [],
        parameterCount: '',
        layerCount: null,
        contextLength: '',
        simulationSupported: false
      },
      modelErrors: {},
      hfFetchLoading: false,
      hfFetchMessage: '',
      hfFetchError: '',

      // Wizard Step 2: Weight Artifacts Staging
      wizardArtifacts: [],
      wizardArtDraft: {
        tempId: '',
        versionTag: '',
        releaseDate: '',
        name: '',
        origin: 'OFFICIAL',
        weightDtype: 'FP8',
        quantizationMethod: 'None',
        quantizationGranularity: '',
        groupSize: null,
        weightFormat: 'Safetensors',
        quantizationConfigText: '{}',
        sourceRepo: '',
        artifactUri: '',
        sha256: '',
        sourceTempId: '',
        conversionTool: '',
        conversionToolVersion: '',
        conversionParametersText: '{}',
        notes: ''
      },
      wizardArtErrors: {},
      wizardUploadState: { uploading: false, progress: 0, fileName: '', done: false },

      // Artifact Filter & Drawer (inside Model Detail)
      artifactFilter: { versionTag: '', origin: '', dtype: '' },
      showArtifactDrawer: false,
      artifactForm: {
        id: '',
        modelId: '',
        versionTag: '',
        releaseDate: '',
        name: '',
        origin: 'OFFICIAL',
        weightDtype: 'FP8',
        quantizationMethod: 'None',
        quantizationGranularity: '',
        groupSize: null,
        weightFormat: 'Safetensors',
        quantizationConfigText: '{}',
        sourceRepo: '',
        artifactUri: '',
        sha256: '',
        sourceArtifactId: '',
        conversionTool: '',
        conversionToolVersion: '',
        conversionParametersText: '{}',
        notes: ''
      },
      artifactErrors: {},
      uploadState: { uploading: false, progress: 0, fileName: '', done: false },
      inspectArtifact: null,

      // Confirm Delete Dialog
      confirmModal: { open: false, title: '', message: '', onConfirm: null }
    };
  },
  watch: {
    initialPage(val) {
      if (val && val !== this.page) {
        if (val === 'create') {
          this.page = 'list';
          this.openCreateModelPage('');
        } else {
          this.page = val;
        }
      }
    },
    navToken() {
      this.page = this.initialPage || 'list';
    },
    page(val) {
      if (val === 'list' || val === 'families') {
        this.$emit('page-change', val);
      }
    }
  },
  computed: {
    familyMap() {
      const m = {};
      (this.db.families || []).forEach(f => { m[f.id] = f; });
      return m;
    },
    modelMap() {
      const m = {};
      (this.db.models || []).forEach(item => { m[item.id] = item; });
      return m;
    },
    artifactMap() {
      const m = {};
      (this.db.artifacts || []).forEach(a => { m[a.id] = a; });
      return m;
    },
    verifiedBaselines() {
      return (this.baselines || []).filter(b => b && b.maturity !== 'Draft');
    },
    weightDtypeOptions() {
      return [...(this.store.WEIGHT_DTYPE_OPTIONS || this.store.PRECISION_STRATEGY_OPTIONS || [])];
    },
    showQuantToolField() {
      const dt = String(this.artifactForm.weightDtype || '').toUpperCase();
      return dt !== 'BF16' && dt !== 'FP16';
    },
    stats() {
      const verifiedArtifactCount = (this.db.artifacts || []).filter(a => this.isArtifactVerified(a)).length;
      return {
        familyCount: (this.db.families || []).length,
        modelCount: (this.db.models || []).length,
        artifactCount: (this.db.artifacts || []).length,
        verifiedArtifactCount
      };
    },
    filteredFamilies() {
      const kw = (this.familySearch || '').trim().toLowerCase();
      return (this.db.families || []).filter(f => {
        if (!kw) return true;
        return (f.name + ' ' + f.vendor + ' ' + (f.description || '')).toLowerCase().includes(kw);
      });
    },
    filteredModels() {
      const kw = (this.listFilter.keyword || '').trim().toLowerCase();
      const list = (this.db.models || []).filter(m => {
        if (this.listFilter.familyId && m.familyId !== this.listFilter.familyId) return false;
        if (this.listFilter.taskType && !(m.taskType || []).includes(this.listFilter.taskType)) return false;
        if (this.listFilter.archType && !(m.architectureType || []).includes(this.listFilter.archType)) return false;
        if (this.listFilter.modality && !(m.modalities || []).includes(this.listFilter.modality)) return false;
        if (kw) {
          const fam = this.familyMap[m.familyId];
          const hay = (m.name + ' ' + (m.hfModelId || '') + ' ' + m.id + ' ' + m.vendor + ' ' + (fam ? fam.name : '') + ' ' + (m.description || '')).toLowerCase();
          if (!hay.includes(kw)) return false;
        }
        return true;
      });
      const dir = this.listSortDir === 'asc' ? 1 : -1;
      return list.sort((a, b) => {
        if (this.listSortBy === 'name') {
          return a.name.localeCompare(b.name) * dir;
        }
        return ((a.updatedAt || '') > (b.updatedAt || '') ? 1 : -1) * dir;
      });
    },
    totalListPages() {
      return Math.max(1, Math.ceil(this.filteredModels.length / this.listPageSize));
    },
    pagedModels() {
      const start = (this.listPage - 1) * this.listPageSize;
      return this.filteredModels.slice(start, start + this.listPageSize);
    },
    currentModel() {
      return (this.db.models || []).find(m => m.id === this.selectedModelId) || null;
    },
    currentModelBaselines() {
      if (!this.currentModel) return [];
      const target = String(this.currentModel.name || '').trim().toLowerCase();
      return (this.baselines || []).filter(
        b => b && String(b.model_name || '').trim().toLowerCase() === target
      );
    },
    currentModelArtifacts() {
      if (!this.currentModel) return [];
      return (this.db.artifacts || [])
        .filter(a => a.modelId === this.currentModel.id)
        .sort((a, b) => {
          const da = a.releaseDate || a.createdAt || '';
          const dbVal = b.releaseDate || b.createdAt || '';
          return dbVal.localeCompare(da);
        });
    },
    currentModelVersionTags() {
      const set = new Set();
      this.currentModelArtifacts.forEach(a => {
        if (a.versionTag) set.add(a.versionTag);
      });
      return Array.from(set);
    },
    filteredCurrentArtifacts() {
      return this.currentModelArtifacts.filter(a => {
        if (this.artifactFilter.versionTag && a.versionTag !== this.artifactFilter.versionTag) return false;
        if (this.artifactFilter.origin && a.origin !== this.artifactFilter.origin) return false;
        if (this.artifactFilter.dtype && a.weightDtype !== this.artifactFilter.dtype) return false;
        return true;
      });
    },
    availableSourceArtifacts() {
      return this.currentModelArtifacts.filter(a => a.id !== this.artifactForm.id);
    },
    isCreateMode() {
      return this.showModelFormModal && this.modelFormMode === 'create';
    },
    activeFormArtifacts() {
      return this.isCreateMode ? this.wizardArtifacts : this.currentModelArtifacts;
    },
    activeFormVersionTags() {
      const set = new Set();
      this.activeFormArtifacts.forEach(a => {
        if (a.versionTag) set.add(a.versionTag);
      });
      return Array.from(set);
    },
    filteredActiveFormArtifacts() {
      return this.activeFormArtifacts.filter(a => {
        if (this.artifactFilter.versionTag && a.versionTag !== this.artifactFilter.versionTag) return false;
        if (this.artifactFilter.origin && a.origin !== this.artifactFilter.origin) return false;
        if (this.artifactFilter.dtype && a.weightDtype !== this.artifactFilter.dtype) return false;
        return true;
      });
    },
    breadcrumbItems() {
      const items = [{ label: 'Model Registry', action: () => { this.page = 'list'; } }];
      if (this.page === 'list') items.push({ label: '模型列表' });
      else if (this.page === 'families') items.push({ label: '模型家族管理' });
      else if (this.page === 'create') {
        items.push({
          label: this.modelFormMode === 'edit' ? '编辑模型档案' : '新建模型档案'
        });
      } else if (this.page === 'detail' && this.currentModel) {
        items.push({ label: '模型列表', action: () => { this.page = 'list'; } });
        items.push({ label: this.currentModel.name });
      }
      return items;
    }
  },
  methods: {
    persist() {
      this.store.save(this.db);
    },
    notify(msg) {
      this.$emit('notify', msg);
    },
    copyText(txt) {
      if (!txt) return;
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(txt).then(() => this.notify('已复制到剪贴板'));
      } else {
        this.notify('复制失败：浏览器不支持剪贴板 API');
      }
    },
    formatDate(iso) {
      if (!iso) return '-';
      return String(iso).slice(0, 10);
    },
    getFamilyName(familyId) {
      return this.familyMap[familyId] ? this.familyMap[familyId].name : '-';
    },
    getModelCountByFamily(familyId) {
      return (this.db.models || []).filter(m => m.familyId === familyId).length;
    },
    getArtifactsByModel(modelId) {
      return (this.db.artifacts || []).filter(a => a.modelId === modelId);
    },
    getBaselineCountByModel(m) {
      if (!m || !m.name) return 0;
      const target = String(m.name).trim().toLowerCase();
      return (this.baselines || []).filter(b => b && String(b.model_name || '').trim().toLowerCase() === target).length;
    },
    getLatestVersionTag(modelId) {
      const arts = this.getArtifactsByModel(modelId)
        .filter(a => a.versionTag)
        .sort((a, b) => (b.releaseDate || b.createdAt || '').localeCompare(a.releaseDate || a.createdAt || ''));
      return arts.length ? arts[0].versionTag : '-';
    },
    getOriginLabel(origin) {
      const list = this.store.ARTIFACT_ORIGIN_OPTIONS || this.store.ARCHIVE_PLATFORM_OPTIONS || [];
      const found = list.find(o => o.value === origin);
      return found ? found.label : origin;
    },
    isArtifactVerified(art) {
      if (!art) return false;
      if (art.verifiedInScenario) return true;
      const mdl = this.modelMap[art.modelId];
      if (!mdl) return false;
      const mName = (mdl.name || '').toLowerCase();
      const vTag = (art.versionTag || '').toLowerCase();
      const dtype = (art.weightDtype || '').toLowerCase();
      return this.verifiedBaselines.some(b => {
        const bm = (b.model_name || '').toLowerCase();
        if (!bm || (bm !== mName && !bm.includes(mName) && !mName.includes(bm))) return false;
        const bDesc = `${b.model_variant || ''} ${b.quantization || ''}`.toLowerCase();
        const verTokens = bDesc.match(/\b\d{4}\b/g);
        if (verTokens && vTag && !verTokens.includes(vTag)) return false;
        if (!dtype) return true;
        if (bDesc.includes(dtype)) return true;
        if (dtype === 'int8' && (bDesc.includes('w8a8') || bDesc.includes('int8'))) return true;
        if (dtype === 'int4' && (bDesc.includes('w4a8') || bDesc.includes('int4') || bDesc.includes('fp4'))) return true;
        if (dtype === 'fp8' && (bDesc.includes('fp8') || bDesc.includes('mxfp'))) return true;
        return false;
      });
    },
    toggleSort(field) {
      if (this.listSortBy === field) {
        this.listSortDir = this.listSortDir === 'asc' ? 'desc' : 'asc';
      } else {
        this.listSortBy = field;
        this.listSortDir = field === 'name' ? 'asc' : 'desc';
      }
      this.listPage = 1;
    },
    resetListFilters() {
      this.listFilter = { keyword: '', familyId: '', taskType: '', archType: '', modality: '' };
      this.listPage = 1;
    },
    toggleArrayItem(arr, val) {
      const idx = arr.indexOf(val);
      if (idx >= 0) arr.splice(idx, 1);
      else arr.push(val);
    },
    selectSingleArchType(val) {
      this.modelForm.architectureType = [val];
    },
    touchModel(modelId) {
      const m = (this.db.models || []).find(item => item.id === modelId);
      if (m) m.updatedAt = new Date().toISOString();
    },

    // ---- Model Family CRUD ----
    openFamilyDrawer(fam) {
      this.familyErrors = {};
      if (fam) {
        this.familyForm = { id: fam.id, name: fam.name, vendor: fam.vendor, description: fam.description || '' };
      } else {
        this.familyForm = { id: '', name: '', vendor: '', description: '' };
      }
      this.showFamilyDrawer = true;
    },
    saveFamily() {
      const errs = {};
      if (!this.familyForm.name.trim()) errs.name = '请输入模型家族名称';
      if (!this.familyForm.vendor.trim()) errs.vendor = '请输入模型厂商';
      const dup = (this.db.families || []).find(
        f => f.name.toLowerCase() === this.familyForm.name.trim().toLowerCase() && f.id !== this.familyForm.id
      );
      if (dup) errs.name = `模型家族「${this.familyForm.name.trim()}」已存在`;
      this.familyErrors = errs;
      if (Object.keys(errs).length) return;

      const now = new Date().toISOString();
      if (this.familyForm.id) {
        const target = this.db.families.find(f => f.id === this.familyForm.id);
        if (target) {
          target.name = this.familyForm.name.trim();
          target.vendor = this.familyForm.vendor.trim();
          target.description = this.familyForm.description.trim();
          target.updatedAt = now;
        }
        this.notify(`已更新模型家族 ${this.familyForm.name.trim()}`);
      } else {
        const newFam = {
          id: this.store.nextId('MF', this.db.families),
          name: this.familyForm.name.trim(),
          vendor: this.familyForm.vendor.trim(),
          description: this.familyForm.description.trim(),
          createdAt: now,
          updatedAt: now
        };
        this.db.families.unshift(newFam);
        this.notify(`已创建模型家族 ${newFam.name}`);
      }
      this.persist();
      this.showFamilyDrawer = false;
    },
    requestDeleteFamily(fam) {
      const count = this.getModelCountByFamily(fam.id);
      if (count > 0) {
        this.notify(`禁止删除：模型家族「${fam.name}」下仍存在 ${count} 个具体模型，请先清理关联模型。`);
        return;
      }
      this.confirmModal = {
        open: true,
        title: '确认删除模型家族',
        message: `确认删除模型家族「${fam.name}」？此操作不可撤销。`,
        onConfirm: () => {
          this.db.families = this.db.families.filter(f => f.id !== fam.id);
          this.persist();
          this.confirmModal.open = false;
          this.notify(`已删除模型家族 ${fam.name}`);
        }
      };
    },
    viewModelsByFamily(familyId) {
      this.resetListFilters();
      this.listFilter.familyId = familyId;
      this.page = 'list';
    },

    // ---- Model Profile Create / Edit / Delete (Unified 2-Tab View) ----
    openCreateModelPage(presetFamilyId) {
      this.modelFormMode = 'create';
      this.selectedModelId = null;
      this.editTab = 'basic';
      this.artifactFilter = { versionTag: '', origin: '', dtype: '' };
      this.modelErrors = {};
      this.hfFetchLoading = false;
      this.hfFetchMessage = '';
      this.hfFetchError = '';
      const defaultFamId = presetFamilyId || (this.db.families[0] ? this.db.families[0].id : '');
      const fam = this.familyMap[defaultFamId];
      this.modelForm = {
        id: '',
        familyId: defaultFamId,
        name: '',
        hfModelId: '',
        vendor: fam ? fam.vendor : '',
        description: '',
        taskType: ['文本生成'],
        architectureType: ['MoE'],
        modalities: ['Text'],
        parameterCount: '',
        layerCount: null,
        contextLength: '',
        simulationSupported: false
      };
      this.wizardArtifacts = [];
      this.showModelFormModal = true;
    },
    closeModelFormModal() {
      this.showModelFormModal = false;
      this.hfFetchLoading = false;
      this.hfFetchMessage = '';
      this.hfFetchError = '';
    },
    resetWizardArtifactDraft() {
      this.wizardArtErrors = {};
      this.wizardUploadState = { uploading: false, progress: 0, fileName: '', done: false };
      this.wizardArtDraft = {
        tempId: '',
        versionTag: '',
        releaseDate: new Date().toISOString().slice(0, 10),
        name: '',
        origin: 'OFFICIAL',
        weightDtype: 'FP8',
        quantizationMethod: 'None',
        quantizationGranularity: '',
        groupSize: null,
        weightFormat: 'Safetensors',
        quantizationConfigText: '{}',
        sourceRepo: '',
        artifactUri: '',
        sha256: '',
        sourceTempId: '',
        conversionTool: '',
        conversionToolVersion: '',
        conversionParametersText: '{}',
        notes: ''
      };
    },
    onModelFamilyChange() {
      const fam = this.familyMap[this.modelForm.familyId];
      if (fam) this.modelForm.vendor = fam.vendor;
    },
    async fetchHFModelStructure() {
      const raw = (this.modelForm.hfModelId || '').trim();
      if (!raw) {
        this.hfFetchError = '请先输入 HuggingFace 模型 ID（如 Qwen/Qwen3-32B）';
        this.hfFetchMessage = '';
        return;
      }
      this.hfFetchLoading = true;
      this.hfFetchError = '';
      this.hfFetchMessage = '';
      try {
        const resp = await fetch(`/api/v1/models/hf-metadata?repo_id=${encodeURIComponent(raw)}`);
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) {
          throw new Error(data.error || `请求失败（HTTP ${resp.status}）`);
        }
        if (data.repo_id) {
          this.modelForm.hfModelId = data.repo_id;
          delete this.modelErrors.hfModelId;
        }
        if (this.modelFormMode === 'create') {
          if (!String(this.modelForm.name || '').trim() && data.name) {
            this.modelForm.name = data.name;
            delete this.modelErrors.name;
          }
          if (data.family_hint) {
            const hint = String(data.family_hint).toLowerCase();
            const matched = (this.db.families || []).find(f =>
              String(f.name || '').toLowerCase() === hint ||
              String(f.vendor || '').toLowerCase() === hint ||
              String(f.name || '').toLowerCase().includes(hint)
            );
            if (matched) {
              this.modelForm.familyId = matched.id;
              this.onModelFamilyChange();
              delete this.modelErrors.familyId;
            }
          }
        }
        if (data.description) {
          this.modelForm.description = data.description;
        }
        if (Array.isArray(data.task_types) && data.task_types.length) {
          const validTasks = data.task_types.filter(t => this.store.TASK_TYPE_OPTIONS.includes(t));
          if (validTasks.length) {
            this.modelForm.taskType = validTasks;
            delete this.modelErrors.taskType;
          }
        }
        if (data.architecture_type && this.store.ARCH_TYPE_OPTIONS.includes(data.architecture_type)) {
          this.modelForm.architectureType = [data.architecture_type];
          delete this.modelErrors.architectureType;
        }
        if (Array.isArray(data.modalities) && data.modalities.length) {
          const validMods = data.modalities.filter(m => this.store.MODALITY_OPTIONS.includes(m));
          if (validMods.length) {
            this.modelForm.modalities = validMods;
            delete this.modelErrors.modalities;
          }
        }
        if (data.parameter_count) {
          this.modelForm.parameterCount = data.parameter_count;
          delete this.modelErrors.parameterCount;
        }
        if (data.layer_count > 0) {
          this.modelForm.layerCount = data.layer_count;
        }
        if (data.context_length) {
          this.modelForm.contextLength = data.context_length;
        }
        const summary = [
          data.architecture_type,
          data.parameter_count,
          data.layer_count > 0 ? `${data.layer_count}层` : '',
          data.context_length
        ].filter(Boolean).join(' · ');
        this.hfFetchMessage = `已从 ${data.source || 'HuggingFace'} 填充${summary ? '：' + summary : ''}`;
      } catch (err) {
        this.hfFetchError = (err && err.message) ? err.message : '获取模型结构失败';
      } finally {
        this.hfFetchLoading = false;
      }
    },
    validateWizardStep(step) {
      if (step === 1) {
        const errs = {};
        if (!this.modelForm.familyId) {
          errs.familyId = '请选择所属模型家族';
        } else {
          const fam = this.familyMap[this.modelForm.familyId];
          if (fam && fam.vendor) this.modelForm.vendor = fam.vendor;
        }
        if (!this.modelForm.name.trim()) errs.name = '请输入完整模型名称';
        if (!this.modelForm.hfModelId || !this.modelForm.hfModelId.trim()) {
          errs.hfModelId = '请输入 HuggingFace 模型 ID（如 Qwen/Qwen3-32B）';
        }
        if (!this.modelForm.taskType.length) errs.taskType = '请至少选择一项任务类型';
        if (!this.modelForm.architectureType.length) errs.architectureType = '请至少选择一项架构类型';
        if (!this.modelForm.modalities.length) errs.modalities = '请至少选择一项模态';
        if (!this.modelForm.parameterCount || !this.modelForm.parameterCount.trim()) {
          errs.parameterCount = '请输入参数规模（如 552B / 32B）';
        }
        this.modelErrors = errs;
        return Object.keys(errs).length === 0;
      }
      return true;
    },
    wizardNext() {
      if (!this.validateWizardStep(this.wizardStep)) return;
      if (this.wizardStep < 3) this.wizardStep++;
    },
    wizardPrev() {
      if (this.wizardStep > 1) this.wizardStep--;
    },
    wizardJumpTo(targetStep) {
      if (targetStep === this.wizardStep) return;
      if (targetStep > this.wizardStep && !this.validateWizardStep(1)) return;
      this.wizardStep = targetStep;
    },
    triggerWizardMockUpload(evt) {
      const file = evt.target.files && evt.target.files[0];
      const fname = file ? file.name : 'model-00001-of-00016.safetensors';
      this.wizardUploadState = { uploading: true, progress: 20, fileName: fname, done: false };
      const timer = setInterval(() => {
        this.wizardUploadState.progress = Math.min(100, this.wizardUploadState.progress + 30);
        if (this.wizardUploadState.progress >= 100) {
          clearInterval(timer);
          this.wizardUploadState.uploading = false;
          this.wizardUploadState.done = true;
          const mSlug = (this.modelForm.name || 'model').toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
          const vTag = (this.wizardArtDraft.versionTag || 'default').trim();
          if (!this.wizardArtDraft.artifactUri) {
            this.wizardArtDraft.artifactUri = `obs://ascend-model-hub/${mSlug}/${vTag}/${fname}`;
          }
          if (!this.wizardArtDraft.sha256) {
            this.wizardArtDraft.sha256 = 'sha256:' + Math.random().toString(16).slice(2, 18) + Date.now().toString(16);
          }
          this.notify(`模拟权重上传完成：${fname}`);
        }
      }, 140);
    },
    addWizardArtifact() {
      const errs = {};
      if (!this.wizardArtDraft.name.trim()) errs.name = '请输入制品名称';
      if (!this.wizardArtDraft.versionTag.trim()) errs.versionTag = '请输入实践版本标识（如 1214 / v1.0）';
      if (!this.wizardArtDraft.weightDtype) errs.weightDtype = '请选择权重数据类型';
      if (!this.wizardArtDraft.weightFormat) errs.weightFormat = '请选择文件格式';
      let qCfg = {};
      let cParams = {};
      try {
        qCfg = this.wizardArtDraft.quantizationConfigText.trim() ? JSON.parse(this.wizardArtDraft.quantizationConfigText) : {};
      } catch {
        errs.quantizationConfigText = 'Quantization Config 必须为合法 JSON';
      }
      try {
        cParams = this.wizardArtDraft.conversionParametersText.trim() ? JSON.parse(this.wizardArtDraft.conversionParametersText) : {};
      } catch {
        errs.conversionParametersText = 'Conversion Parameters 必须为合法 JSON';
      }
      this.wizardArtErrors = errs;
      if (Object.keys(errs).length) return;

      this.wizardArtifacts.push({
        tempId: 'TMP-' + (this.wizardArtifacts.length + 1) + '-' + Date.now().toString(36),
        versionTag: this.wizardArtDraft.versionTag.trim(),
        releaseDate: this.wizardArtDraft.releaseDate || new Date().toISOString().slice(0, 10),
        name: this.wizardArtDraft.name.trim(),
        origin: this.wizardArtDraft.origin,
        weightDtype: this.wizardArtDraft.weightDtype,
        quantizationMethod: this.wizardArtDraft.quantizationMethod,
        quantizationGranularity: (this.wizardArtDraft.quantizationGranularity || '').trim(),
        groupSize: this.wizardArtDraft.groupSize ? Number(this.wizardArtDraft.groupSize) : null,
        weightFormat: this.wizardArtDraft.weightFormat,
        quantizationConfig: qCfg,
        sourceRepo: (this.wizardArtDraft.sourceRepo || '').trim(),
        artifactUri: (this.wizardArtDraft.artifactUri || '').trim(),
        sha256: (this.wizardArtDraft.sha256 || '').trim(),
        sourceTempId: this.wizardArtDraft.sourceTempId || '',
        conversionTool: (this.wizardArtDraft.conversionTool || '').trim(),
        conversionToolVersion: (this.wizardArtDraft.conversionToolVersion || '').trim(),
        conversionParameters: cParams,
        notes: (this.wizardArtDraft.notes || '').trim()
      });
      this.notify(`已添加权重制品「${this.wizardArtDraft.name.trim()}」`);
      this.resetWizardArtifactDraft();
    },
    removeWizardArtifact(idx) {
      const removed = this.wizardArtifacts[idx];
      this.wizardArtifacts.splice(idx, 1);
      this.wizardArtifacts.forEach(a => {
        if (a.sourceTempId === removed.tempId) a.sourceTempId = '';
      });
    },
    submitFullModelArchive() {
      if (!this.validateWizardStep(1)) {
        this.editTab = 'basic';
        this.notify('请先完善「1. 基本信息」中的必填项（所属模型家族、具体模型名称等）');
        return;
      }
      const now = new Date().toISOString();
      const fam = this.familyMap[this.modelForm.familyId];
      const newModel = {
        id: this.store.nextId('MP', this.db.models),
        familyId: this.modelForm.familyId,
        name: this.modelForm.name.trim(),
        hfModelId: (this.modelForm.hfModelId || '').trim(),
        vendor: fam ? fam.vendor : (this.modelForm.vendor || '').trim(),
        description: (this.modelForm.description || '').trim(),
        taskType: [...this.modelForm.taskType],
        architectureType: [...this.modelForm.architectureType],
        modalities: [...this.modelForm.modalities],
        parameterCount: (this.modelForm.parameterCount || '').trim(),
        layerCount: this.modelForm.layerCount ? Number(this.modelForm.layerCount) : undefined,
        contextLength: (this.modelForm.contextLength || '').trim(),
        simulationSupported: !!this.modelForm.simulationSupported,
        createdAt: now,
        updatedAt: now
      };
      this.db.models.unshift(newModel);

      const tempToRealId = {};
      const createdArts = [];
      this.wizardArtifacts.forEach(wa => {
        const realId = this.store.nextId('MA', this.db.artifacts);
        tempToRealId[wa.tempId] = realId;
        const art = {
          id: realId,
          modelId: newModel.id,
          versionTag: wa.versionTag,
          releaseDate: wa.releaseDate,
          name: wa.name,
          origin: wa.origin,
          weightDtype: wa.weightDtype,
          quantizationMethod: wa.quantizationMethod,
          quantizationGranularity: wa.quantizationGranularity,
          groupSize: wa.groupSize,
          weightFormat: wa.weightFormat,
          quantizationConfig: wa.quantizationConfig || {},
          sourceRepo: wa.sourceRepo,
          artifactUri: wa.artifactUri,
          sha256: wa.sha256,
          sourceArtifactId: '',
          conversionTool: wa.conversionTool,
          conversionToolVersion: wa.conversionToolVersion,
          conversionParameters: wa.conversionParameters || {},
          notes: wa.notes,
          createdAt: now
        };
        this.db.artifacts.unshift(art);
        createdArts.push({ art, sourceTempId: wa.sourceTempId });
      });
      createdArts.forEach(item => {
        if (item.sourceTempId && tempToRealId[item.sourceTempId]) {
          item.art.sourceArtifactId = tempToRealId[item.sourceTempId];
        }
      });

      this.persist();
      this.showModelFormModal = false;
      this.selectedModelId = newModel.id;
      this.detailTab = createdArts.length > 0 ? 'artifacts' : 'basic';
      this.page = 'detail';
      this.notify(
        createdArts.length > 0
          ? `已创建模型「${newModel.name}」并同步入库 ${createdArts.length} 个权重制品`
          : `已创建模型档案「${newModel.name}」`
      );
    },
    openEditModelPage(m) {
      this.modelFormMode = 'edit';
      this.selectedModelId = m.id;
      this.editTab = 'basic';
      this.artifactFilter = { versionTag: '', origin: '', dtype: '' };
      this.modelErrors = {};
      this.hfFetchLoading = false;
      this.hfFetchMessage = '';
      this.hfFetchError = '';
      this.modelForm = {
        id: m.id,
        familyId: m.familyId,
        name: m.name,
        hfModelId: m.hfModelId || '',
        vendor: m.vendor,
        description: m.description || '',
        taskType: [...(m.taskType || [])],
        architectureType: [...(m.architectureType || [])],
        modalities: [...(m.modalities || [])],
        parameterCount: m.parameterCount || '',
        layerCount: m.layerCount || null,
        contextLength: m.contextLength || '',
        simulationSupported: !!m.simulationSupported
      };
      this.showModelFormModal = true;
    },
    saveEditModelProfile() {
      if (!this.validateWizardStep(1)) {
        this.editTab = 'basic';
        this.notify('请先完善「1. 基本信息与架构」中的必填项');
        return;
      }
      const target = this.db.models.find(m => m.id === this.modelForm.id);
      if (!target) return;
      // Keep familyId and name immutable in edit mode
      target.hfModelId = (this.modelForm.hfModelId || '').trim();
      target.description = (this.modelForm.description || '').trim();
      target.taskType = [...this.modelForm.taskType];
      target.architectureType = [...this.modelForm.architectureType];
      target.modalities = [...this.modelForm.modalities];
      target.parameterCount = (this.modelForm.parameterCount || '').trim();
      target.layerCount = this.modelForm.layerCount ? Number(this.modelForm.layerCount) : undefined;
      target.contextLength = (this.modelForm.contextLength || '').trim();
      target.simulationSupported = !!this.modelForm.simulationSupported;
      target.updatedAt = new Date().toISOString();
      this.persist();
      this.showModelFormModal = false;
      this.notify(`已保存模型基本信息：${target.name}`);
    },
    openModelDetail(modelId) {
      this.selectedModelId = modelId;
      this.detailTab = 'basic';
      this.linkedBaselinesExpanded = false;
      this.artifactFilter = { versionTag: '', origin: '', dtype: '' };
      this.page = 'detail';
    },
    requestDeleteModel(m) {
      const mNameLower = (m.name || '').toLowerCase();
      const refBaselines = (this.baselines || []).filter(
        b => b && (b.model_name || '').toLowerCase() === mNameLower
      );
      if (refBaselines.length > 0) {
        this.notify(`禁止删除：模型「${m.name}」已被 ${refBaselines.length} 条场景基线引用，请先清理关联基线。`);
        return;
      }
      const aCount = this.getArtifactsByModel(m.id).length;
      const confirmMsg = aCount > 0
        ? `确认删除具体模型「${m.name}」(${m.id})？该操作将同时删除其下关联的 ${aCount} 个权重制品，且不可撤销。`
        : `确认删除具体模型「${m.name}」(${m.id})？此操作不可撤销。`;
      this.confirmModal = {
        open: true,
        title: '确认删除模型档案',
        message: confirmMsg,
        onConfirm: () => {
          this.db.models = this.db.models.filter(item => item.id !== m.id);
          if (aCount > 0) {
            this.db.artifacts = (this.db.artifacts || []).filter(a => a.modelId !== m.id);
            if (this.inspectArtifact && this.inspectArtifact.modelId === m.id) {
              this.inspectArtifact = null;
            }
          }
          this.persist();
          this.confirmModal.open = false;
          if (this.selectedModelId === m.id) {
            this.selectedModelId = null;
            this.page = 'list';
          }
          this.notify(
            aCount > 0
              ? `已删除模型 ${m.name} 及其下 ${aCount} 个权重制品`
              : `已删除模型 ${m.name}`
          );
        }
      };
    },

    // ---- Model Artifact CRUD ----
    openArtifactDrawer(art) {
      this.artifactErrors = {};
      this.uploadState = { uploading: false, progress: 0, fileName: '', done: false };
      if (art) {
        this.artifactForm = {
          id: art.id,
          modelId: art.modelId,
          versionTag: art.versionTag || '',
          releaseDate: art.releaseDate || '',
          name: art.name,
          origin: art.origin || 'OBS',
          weightDtype: art.weightDtype || 'FP8',
          quantizationMethod: art.quantizationMethod || '',
          quantizationGranularity: art.quantizationGranularity || '',
          groupSize: art.groupSize ?? null,
          weightFormat: art.weightFormat || 'Safetensors',
          quantizationConfigText: JSON.stringify(art.quantizationConfig || {}, null, 2),
          sourceRepo: art.sourceRepo || '',
          artifactUri: art.artifactUri || '',
          sha256: art.sha256 || '',
          sourceArtifactId: art.sourceArtifactId || '',
          conversionTool: art.conversionTool || '',
          conversionToolVersion: art.conversionToolVersion || '',
          conversionParametersText: JSON.stringify(art.conversionParameters || {}, null, 2),
          notes: art.notes || ''
        };
      } else {
        this.artifactForm = {
          id: '',
          modelId: this.selectedModelId,
          versionTag: this.currentModelVersionTags[0] || '',
          releaseDate: new Date().toISOString().slice(0, 10),
          name: '',
          origin: 'OBS',
          weightDtype: 'FP8',
          quantizationMethod: '官方原生',
          quantizationGranularity: '',
          groupSize: null,
          weightFormat: 'Safetensors',
          quantizationConfigText: '{}',
          sourceRepo: '',
          artifactUri: '',
          sha256: '',
          sourceArtifactId: '',
          conversionTool: '',
          conversionToolVersion: '',
          conversionParametersText: '{}',
          notes: ''
        };
      }
      this.showArtifactDrawer = true;
    },
    closeArtifactDrawer() {
      this.showArtifactDrawer = false;
      this.artifactErrors = {};
    },
    triggerMockUpload(evt) {
      const file = evt.target.files && evt.target.files[0];
      const fname = file ? file.name : 'model-00001-of-00016.safetensors';
      this.uploadState = { uploading: true, progress: 20, fileName: fname, done: false };
      const timer = setInterval(() => {
        this.uploadState.progress = Math.min(100, this.uploadState.progress + 30);
        if (this.uploadState.progress >= 100) {
          clearInterval(timer);
          this.uploadState.uploading = false;
          this.uploadState.done = true;
          const mSlug = (this.currentModel ? this.currentModel.name : 'model').toLowerCase().replace(/[^a-z0-9.-]+/g, '-');
          const vTag = (this.artifactForm.versionTag || 'default').trim();
          if (!this.artifactForm.artifactUri) {
            this.artifactForm.artifactUri = `obs://ascend-model-hub/${mSlug}/${vTag}/${fname}`;
          }
          if (!this.artifactForm.sha256) {
            this.artifactForm.sha256 = 'sha256:' + Math.random().toString(16).slice(2, 18) + Date.now().toString(16);
          }
          this.notify(`模拟权重上传完成：${fname}`);
        }
      }, 140);
    },
    saveArtifact() {
      const errs = {};
      if (!this.artifactForm.name.trim()) errs.name = '请输入制品名称';
      if (!this.artifactForm.versionTag.trim()) errs.versionTag = '请输入官方权重版本（如 1214 / 1017 / v1.0）';
      if (!this.artifactForm.weightDtype) errs.weightDtype = '请选择精度策略';
      if (!this.artifactForm.artifactUri || !this.artifactForm.artifactUri.trim()) {
        errs.artifactUri = '请输入归档地址 (URI)';
      }
      if (!this.artifactForm.weightFormat) errs.weightFormat = '请选择文件格式';
      let qCfg = {};
      let cParams = {};
      try {
        qCfg = this.artifactForm.quantizationConfigText.trim() ? JSON.parse(this.artifactForm.quantizationConfigText) : {};
      } catch {
        errs.quantizationConfigText = 'Quantization Config 必须为合法 JSON';
      }
      try {
        cParams = this.artifactForm.conversionParametersText.trim() ? JSON.parse(this.artifactForm.conversionParametersText) : {};
      } catch {
        errs.conversionParametersText = 'Conversion Parameters 必须为合法 JSON';
      }
      this.artifactErrors = errs;
      if (Object.keys(errs).length) return;

      const payload = {
        modelId: this.artifactForm.modelId || this.selectedModelId,
        versionTag: this.artifactForm.versionTag.trim(),
        releaseDate: this.artifactForm.releaseDate || new Date().toISOString().slice(0, 10),
        name: this.artifactForm.name.trim(),
        origin: this.artifactForm.origin,
        weightDtype: this.artifactForm.weightDtype,
        quantizationMethod: this.showQuantToolField ? (this.artifactForm.quantizationMethod || '') : '',
        quantizationGranularity: (this.artifactForm.quantizationGranularity || '').trim(),
        groupSize: this.artifactForm.groupSize ? Number(this.artifactForm.groupSize) : null,
        weightFormat: this.artifactForm.weightFormat,
        quantizationConfig: qCfg,
        sourceRepo: (this.artifactForm.sourceRepo || '').trim(),
        artifactUri: (this.artifactForm.artifactUri || '').trim(),
        sha256: (this.artifactForm.sha256 || '').trim(),
        sourceArtifactId: this.artifactForm.sourceArtifactId || '',
        conversionTool: (this.artifactForm.conversionTool || '').trim(),
        conversionToolVersion: (this.artifactForm.conversionToolVersion || '').trim(),
        conversionParameters: cParams,
        notes: (this.artifactForm.notes || '').trim()
      };

      if (this.isCreateMode) {
        if (this.artifactForm.id) {
          const target = this.wizardArtifacts.find(a => a.id === this.artifactForm.id);
          if (target) Object.assign(target, payload);
          this.notify(`已更新待创建权重制品 ${payload.name}`);
        } else {
          const tempId = 'TMP-' + (this.wizardArtifacts.length + 1) + '-' + Date.now().toString(36);
          this.wizardArtifacts.unshift({
            id: tempId,
            tempId,
            ...payload,
            createdAt: new Date().toISOString()
          });
          this.notify(`已添加权重制品 ${payload.name}`);
        }
        this.showArtifactDrawer = false;
        return;
      }

      if (this.artifactForm.id) {
        const target = this.db.artifacts.find(a => a.id === this.artifactForm.id);
        if (target) Object.assign(target, payload);
        this.notify(`已更新权重制品 ${payload.name}`);
      } else {
        const newArt = {
          id: this.store.nextId('MA', this.db.artifacts),
          ...payload,
          createdAt: new Date().toISOString()
        };
        this.db.artifacts.unshift(newArt);
        this.notify(`已登记权重制品 ${newArt.name}`);
      }
      this.touchModel(this.selectedModelId);
      this.persist();
      this.showArtifactDrawer = false;
    },
    requestDeleteArtifact(art) {
      if (this.isCreateMode) {
        this.wizardArtifacts = this.wizardArtifacts.filter(a => a.id !== art.id);
        if (this.inspectArtifact && this.inspectArtifact.id === art.id) this.inspectArtifact = null;
        this.notify(`已移除待创建权重制品 ${art.name}`);
        return;
      }
      const derived = this.db.artifacts.filter(a => a.sourceArtifactId === art.id);
      if (derived.length > 0) {
        this.notify(`禁止删除：制品「${art.name}」是 ${derived.map(d => d.name).join(', ')} 的来源制品。`);
        return;
      }
      this.confirmModal = {
        open: true,
        title: '确认删除权重制品',
        message: `确认删除权重制品「${art.name}」(${art.id})？`,
        onConfirm: () => {
          this.db.artifacts = this.db.artifacts.filter(a => a.id !== art.id);
          this.touchModel(this.selectedModelId);
          this.persist();
          this.confirmModal.open = false;
          if (this.inspectArtifact && this.inspectArtifact.id === art.id) this.inspectArtifact = null;
          this.notify(`已删除权重制品 ${art.name}`);
        }
      };
    },
    getArtifactLineage(art) {
      const chain = [];
      let curr = art;
      const visited = new Set();
      while (curr && !visited.has(curr.id)) {
        visited.add(curr.id);
        chain.unshift(curr);
        curr = curr.sourceArtifactId ? this.artifactMap[curr.sourceArtifactId] : null;
      }
      return chain;
    },
    getDerivedArtifacts(artifactId) {
      return (this.db.artifacts || []).filter(a => a.sourceArtifactId === artifactId);
    }
  },
  template: `
<div class="mr-root">
  <!-- Detail-only Breadcrumb Bar (List/Families switcher lives in topbar) -->
  <div v-if="page === 'detail' && currentModel" class="mr-subheader">
    <div style="display:flex; align-items:center; gap:10px; flex-wrap:wrap;">
      <div class="mr-breadcrumb">
        <a href="javascript:void(0)" class="mr-bc-link" @click="page = 'list'">模型档案库</a>
        <span class="mr-bc-sep">/</span>
        <a href="javascript:void(0)" class="mr-bc-link" @click="page = 'list'">模型列表</a>
        <span class="mr-bc-sep">/</span>
        <span class="mr-bc-current">{{ currentModel.name }}</span>
      </div>
    </div>
    <button class="btn btn-sm btn-outline" @click="page = 'list'">← 返回模型列表</button>
  </div>

  <!-- ==================== PAGE 1: MODEL LIST ==================== -->
  <div v-if="page === 'list'">
    <!-- Dynamic KPI Summary -->
    <div class="summary-grid" style="grid-template-columns: repeat(3, minmax(0, 1fr));">
      <div class="kpi-card">
        <div class="kpi-label">具体模型数量 (Model Profile)</div>
        <div class="kpi-value" style="color:var(--primary);">{{ stats.modelCount }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">权重制品数量 (Model Artifact)</div>
        <div class="kpi-value">{{ stats.artifactCount }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-label">经场景验证权重制品</div>
        <div class="kpi-value" style="color:var(--success);">{{ stats.verifiedArtifactCount }}</div>
      </div>
    </div>

    <div class="card">
      <!-- Filter Bar -->
      <div class="filter-bar">
        <input class="form-control" v-model="listFilter.keyword" @input="listPage = 1" placeholder="搜索模型名称 / ID / 厂商..." />
        <select class="form-control" v-model="listFilter.familyId" @change="listPage = 1">
          <option value="">全部模型家族</option>
          <option v-for="f in db.families" :key="f.id" :value="f.id">{{ f.name }} ({{ f.vendor }})</option>
        </select>
        <select class="form-control" v-model="listFilter.archType" @change="listPage = 1">
          <option value="">全部架构类型</option>
          <option v-for="a in store.ARCH_TYPE_OPTIONS" :key="a" :value="a">{{ a }}</option>
        </select>
        <button class="btn btn-sm btn-primary" @click="openCreateModelPage('')">+ 新建模型</button>
      </div>

      <!-- Model Profile Table -->
      <div class="table-wrap">
        <table class="compact-table">
          <thead>
            <tr>
              <th class="sortable-th" @click="toggleSort('name')">
                模型名称 <span class="muted">{{ listSortBy==='name' ? (listSortDir==='asc'?'↑':'↓') : '↕' }}</span>
              </th>
              <th>模型家族</th>
              <th>架构类型</th>
              <th>参数规模</th>
              <th>权重制品数</th>
              <th>仿真支持 / 基线</th>
              <th class="sortable-th" @click="toggleSort('updatedAt')">
                更新时间 <span class="muted">{{ listSortBy==='updatedAt' ? (listSortDir==='asc'?'↑':'↓') : '↕' }}</span>
              </th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in pagedModels" :key="m.id">
              <td>
                <a href="javascript:void(0)" class="model-name-link" @click="openModelDetail(m.id)">{{ m.name }}</a>
              </td>
              <td><span class="badge badge-blue">{{ getFamilyName(m.familyId) }}</span></td>
              <td>
                <span v-for="a in (m.architectureType || [])" :key="a" class="badge badge-blue" style="margin:1px 3px 1px 0;">{{ a }}</span>
              </td>
              <td style="font-size:13px;"><b>{{ m.parameterCount || '-' }}</b></td>
              <td style="font-size:13px;"><b>{{ getArtifactsByModel(m.id).length }}</b></td>
              <td>
                <div>
                  <span class="badge" :class="m.simulationSupported ? 'badge-green' : 'badge-gray'">
                    {{ m.simulationSupported ? '已支持' : '不支持' }}
                  </span>
                </div>
                <div class="muted" style="font-size:12px; margin-top:2px;">关联基线 {{ getBaselineCountByModel(m) }} 条</div>
              </td>
              <td class="muted" style="font-size:12px; white-space:nowrap;">{{ formatDate(m.updatedAt) }}</td>
              <td>
                <div style="display:flex; gap:5px; white-space:nowrap;">
                  <button class="btn btn-xs btn-primary" @click="openModelDetail(m.id)">查看</button>
                  <button class="btn btn-xs btn-outline" @click="openEditModelPage(m)">编辑</button>
                  <button class="btn btn-xs btn-danger" @click="requestDeleteModel(m)">删除</button>
                </div>
              </td>
            </tr>
            <tr v-if="pagedModels.length === 0">
              <td colspan="8" style="text-align:center; padding:28px;" class="muted">
                未找到匹配的模型档案。请调整筛选条件，或点击「+ 新建模型」登记新模型。
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div class="pagination-bar">
        <span class="muted">共 {{ filteredModels.length }} 条记录，第 {{ listPage }} / {{ totalListPages }} 页</span>
        <div style="display:flex; gap:6px; align-items:center;">
          <select class="form-control" style="width:95px; padding:4px 6px; font-size:12px;" v-model.number="listPageSize" @change="listPage = 1">
            <option :value="5">5 条/页</option>
            <option :value="10">10 条/页</option>
            <option :value="20">20 条/页</option>
          </select>
          <button class="btn btn-xs btn-outline" :disabled="listPage <= 1" @click="listPage--">上一页</button>
          <button class="btn btn-xs btn-outline" :disabled="listPage >= totalListPages" @click="listPage++">下一页</button>
        </div>
      </div>
    </div>
  </div>

  <!-- ==================== PAGE 2: MODEL FAMILIES ==================== -->
  <div v-if="page === 'families'">
    <div class="card">
      <div class="card-header" style="justify-content:flex-end;">
        <div style="display:flex; gap:8px;">
          <input class="form-control" style="width:240px;" v-model="familySearch" placeholder="搜索家族名称 / 厂商..." />
          <button class="btn btn-primary btn-sm" @click="openFamilyDrawer(null)">+ 新建模型家族</button>
        </div>
      </div>
      <div class="table-wrap">
        <table class="compact-table">
          <thead>
            <tr>
              <th>家族名称</th>
              <th>模型厂商</th>
              <th>模型数量</th>
              <th>家族说明</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="f in filteredFamilies" :key="f.id">
              <td><b>{{ f.name }}</b></td>
              <td>{{ f.vendor }}</td>
              <td class="mono">
                <span class="badge badge-blue">{{ getModelCountByFamily(f.id) }} 个模型</span>
              </td>
              <td style="max-width:380px;">{{ f.description || '-' }}</td>
              <td>
                <div style="display:flex; gap:6px; white-space:nowrap;">
                  <button class="btn btn-xs btn-primary" @click="viewModelsByFamily(f.id)">查看模型</button>
                  <button class="btn btn-xs btn-outline" @click="openFamilyDrawer(f)">编辑</button>
                  <button class="btn btn-xs btn-danger" @click="requestDeleteFamily(f)">删除</button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredFamilies.length === 0">
              <td colspan="5" style="text-align:center; padding:24px;" class="muted">暂无匹配的模型家族</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>

  <!-- ==================== MODAL: CREATE / EDIT MODEL (UNIFIED BASELINE STYLE) ==================== -->
  <div v-if="showModelFormModal" class="modal-backdrop" @click.self="closeModelFormModal">
    <div class="modal bl-modal-wide">
      <div class="modal-header" style="align-items:center;">
        <h3 style="margin:0;">{{ modelFormMode === 'edit' ? '✏️ 编辑模型档案' : '新建模型档案' }}</h3>
      </div>

      <!-- 2-Step Horizontal Stepper matching 新建场景基线 -->
      <div class="bl-stepper" style="grid-template-columns: repeat(2, minmax(0, 1fr));">
        <button type="button" class="bl-step-item" :class="{ active: editTab === 'basic', done: editTab === 'artifacts' }" @click="editTab = 'basic'">
          <span class="bl-step-num">{{ editTab === 'artifacts' ? '✓' : '1' }}</span>
          <div>
            <div class="bl-step-title">基本信息与架构</div>
            <div class="bl-step-sub">模型身份、任务类型、架构与规格</div>
          </div>
        </button>
        <button type="button" class="bl-step-item" :class="{ active: editTab === 'artifacts' }" @click="editTab = 'artifacts'">
          <span class="bl-step-num">2</span>
          <div>
            <div class="bl-step-title">权重制品 ({{ activeFormArtifacts.length }})</div>
            <div class="bl-step-sub">登记与管理该模型各量化版本权重</div>
          </div>
        </button>
      </div>

      <div class="modal-body">
        <!-- STEP 1: BASIC INFO -->
        <div v-show="editTab === 'basic'">
          <div class="bl-section mr-form-stack" style="margin-bottom:0;">
            <div class="grid-3">
              <div class="form-group">
                <label>模型名称 <span class="req">*</span></label>
                <input class="form-control" v-model="modelForm.name" :disabled="modelFormMode === 'edit'" placeholder="如 DeepSeek-V4.1-Flash" />
                <div v-if="modelErrors.name" class="field-error">{{ modelErrors.name }}</div>
              </div>
              <div class="form-group">
                <label>模型家族 <span class="req">*</span></label>
                <select class="form-control" v-model="modelForm.familyId" @change="onModelFamilyChange" :disabled="modelFormMode === 'edit'">
                  <option value="">请选择模型家族</option>
                  <option v-for="f in db.families" :key="f.id" :value="f.id">{{ f.name }} ({{ f.vendor }})</option>
                </select>
                <div v-if="modelErrors.familyId" class="field-error">{{ modelErrors.familyId }}</div>
              </div>
              <div class="form-group">
                <label>
                  模型 ID <span class="req">*</span>
                  <span class="help-tip-icon" data-tip="HuggingFace / ModelScope 模型标识（msModeling 采用 HuggingFace 风格 repo_id，如 deepseek-ai/DeepSeek-V4-Flash、Qwen/Qwen3-32B）">?</span>
                </label>
                <div style="display:flex; gap:6px; align-items:center;">
                  <input class="form-control mono" style="flex:1; min-width:0;" v-model="modelForm.hfModelId" placeholder="如 Qwen/Qwen3-32B" @keyup.enter="fetchHFModelStructure" />
                  <button type="button" class="btn btn-sm btn-outline" style="white-space:nowrap; flex-shrink:0;"
                          :disabled="hfFetchLoading || !(modelForm.hfModelId || '').trim()"
                          title="从 HuggingFace 获取模型 config.json 结构信息并自动填充下方表单"
                          @click="fetchHFModelStructure">
                    {{ hfFetchLoading ? '获取中...' : '获取结构' }}
                  </button>
                </div>
                <div v-if="hfFetchMessage" style="font-size:11.5px; color:#15803d; margin-top:4px;">✓ {{ hfFetchMessage }}</div>
                <div v-if="hfFetchError" class="field-error">{{ hfFetchError }}</div>
                <div v-if="modelErrors.hfModelId" class="field-error">{{ modelErrors.hfModelId }}</div>
              </div>
            </div>

            <div style="background:#f8fafc; border:1px solid var(--border); border-radius:8px; padding:10px 14px;">
              <label style="display:flex; align-items:center; gap:8px; margin:0; cursor:pointer; font-weight:600; font-size:13px; color:#1e293b;">
                <input type="checkbox" v-model="modelForm.simulationSupported" />
                <span>已支持性能仿真</span>
              </label>
            </div>

            <div class="form-group">
              <label>描述说明</label>
              <textarea class="form-control" style="min-height:76px;" v-model="modelForm.description" placeholder="简述模型业务定位与特点..."></textarea>
            </div>

            <hr class="bl-divider" style="margin:2px 0;" />

            <div class="mr-attr-row">
              <label style="font-size:12px; font-weight:600; color:#334155;">任务类型（多选） <span class="req">*</span></label>
              <div class="check-pills">
                <button type="button" v-for="t in store.TASK_TYPE_OPTIONS" :key="t"
                        class="check-pill" :class="{active: modelForm.taskType.includes(t)}"
                        @click="toggleArrayItem(modelForm.taskType, t)">{{ t }}</button>
              </div>
              <div v-if="modelErrors.taskType" class="field-error">{{ modelErrors.taskType }}</div>
            </div>

            <div class="mr-attr-row">
              <label style="font-size:12px; font-weight:600; color:#334155;">架构类型（单选） <span class="req">*</span></label>
              <div class="check-pills">
                <button type="button" v-for="a in store.ARCH_TYPE_OPTIONS" :key="a"
                        class="check-pill" :class="{active: modelForm.architectureType.includes(a)}"
                        @click="selectSingleArchType(a)">{{ a }}</button>
              </div>
              <div v-if="modelErrors.architectureType" class="field-error">{{ modelErrors.architectureType }}</div>
            </div>

            <div class="mr-attr-row">
              <label style="font-size:12px; font-weight:600; color:#334155;">模态（多选） <span class="req">*</span></label>
              <div class="check-pills">
                <button type="button" v-for="mod in store.MODALITY_OPTIONS" :key="mod"
                        class="check-pill" :class="{active: modelForm.modalities.includes(mod)}"
                        @click="toggleArrayItem(modelForm.modalities, mod)">{{ mod }}</button>
              </div>
              <div v-if="modelErrors.modalities" class="field-error">{{ modelErrors.modalities }}</div>
            </div>

            <div class="grid-3" style="margin-top:4px;">
              <div class="form-group">
                <label>参数规模 <span class="req">*</span></label>
                <input class="form-control" v-model="modelForm.parameterCount" placeholder="如 284B / 235B / 32B" />
                <div v-if="modelErrors.parameterCount" class="field-error">{{ modelErrors.parameterCount }}</div>
              </div>
              <div class="form-group">
                <label>层数</label>
                <input type="number" class="form-control" v-model.number="modelForm.layerCount" placeholder="如 40" />
              </div>
              <div class="form-group">
                <label>上下文长度</label>
                <input class="form-control" v-model="modelForm.contextLength" placeholder="如 128K / 1M" />
              </div>
            </div>
          </div>
        </div>

        <!-- STEP 2: WEIGHT ARTIFACTS -->
        <div v-show="editTab === 'artifacts'">
          <div class="bl-section" style="margin-bottom:0;">
            <div class="bl-subtitle" style="margin-bottom:12px;">
              <span>权重制品列表</span>
              <button type="button" class="btn btn-sm btn-primary" @click="openArtifactDrawer(null)">+ 新增权重制品</button>
            </div>
            <div style="display:flex; gap:8px; flex-wrap:wrap; align-items:center; margin-bottom:12px;">
              <select class="form-control" style="width:160px;" v-model="artifactFilter.versionTag">
                <option value="">全部官方版本</option>
                <option v-for="vt in activeFormVersionTags" :key="vt" :value="vt">{{ vt }}</option>
              </select>
              <select class="form-control" style="width:150px;" v-model="artifactFilter.origin">
                <option value="">全部归档平台</option>
                <option v-for="o in store.ARTIFACT_ORIGIN_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
              <select class="form-control" style="width:140px;" v-model="artifactFilter.dtype">
                <option value="">全部精度策略</option>
                <option v-for="d in weightDtypeOptions" :key="d" :value="d">{{ d }}</option>
              </select>
            </div>

            <div class="table-wrap">
              <table class="compact-table">
                <thead>
                  <tr>
                    <th>制品名称</th>
                    <th>官方权重版本</th>
                    <th>归档平台</th>
                    <th>精度策略</th>
                    <th>归档地址 (URI)</th>
                    <th v-if="modelFormMode === 'edit'">场景验证</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="a in filteredActiveFormArtifacts" :key="a.id">
                    <td>
                      <b>{{ a.name }}</b>
                      <div v-if="modelFormMode === 'edit'" class="muted mono" style="font-size:11px;">{{ a.id }}</div>
                    </td>
                    <td>
                      <span class="badge badge-gray mono">{{ a.versionTag || '-' }}</span>
                    </td>
                    <td><span class="badge" :class="a.origin==='HUGGINGFACE'?'badge-blue':(a.origin==='MODELSCOPE'?'badge-green':'badge-gray')">{{ getOriginLabel(a.origin) }}</span></td>
                    <td class="mono">
                      <b>{{ a.weightDtype }}</b>
                      <span v-if="a.quantizationMethod && a.quantizationMethod !== 'None'" class="muted"> / {{ a.quantizationMethod }}</span>
                    </td>
                    <td class="mono" style="font-size:11.5px; max-width:240px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;" :title="a.artifactUri">{{ a.artifactUri || '-' }}</td>
                    <td v-if="modelFormMode === 'edit'">
                      <span class="badge" :class="isArtifactVerified(a) ? 'badge-green' : 'badge-gray'">
                        {{ isArtifactVerified(a) ? '已验证' : '未验证' }}
                      </span>
                    </td>
                    <td>
                      <div style="display:flex; gap:5px; white-space:nowrap;">
                        <button type="button" class="btn btn-xs btn-primary" @click="inspectArtifact = a">详情</button>
                        <button type="button" class="btn btn-xs btn-outline" @click="openArtifactDrawer(a)">编辑</button>
                        <button type="button" class="btn btn-xs btn-danger" @click="requestDeleteArtifact(a)">删除</button>
                      </div>
                    </td>
                  </tr>
                  <tr v-if="filteredActiveFormArtifacts.length === 0">
                    <td :colspan="modelFormMode === 'edit' ? 7 : 6" style="text-align:center; padding:28px;" class="muted">
                      暂无匹配的权重制品，可点击右上角「+ 新增权重制品」添加。
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <div class="muted" style="font-size:12px;">
          第 {{ editTab === 'basic' ? 1 : 2 }} / 2 步
          <span v-if="editTab === 'artifacts'"> · 可随时保存，缺失项支持在详情页继续补充</span>
        </div>
        <div style="display:flex; gap:8px;">
          <button type="button" class="btn btn-outline" @click="closeModelFormModal">取消</button>
          <button v-if="editTab === 'artifacts'" type="button" class="btn btn-outline" @click="editTab = 'basic'">← 上一步</button>
          <button v-if="editTab === 'basic'" type="button" class="btn btn-primary" @click="editTab = 'artifacts'">下一步 →</button>
          <button type="button" :class="editTab === 'artifacts' ? 'btn btn-success' : 'btn btn-outline'"
            @click="modelFormMode === 'create' ? submitFullModelArchive() : saveEditModelProfile()">
            保存
          </button>
        </div>
      </div>
    </div>
  </div>

  <!-- ==================== PAGE 4: MODEL DETAIL (2 TABS) ==================== -->
  <div v-if="page === 'detail' && currentModel">
    <div class="card">
      <div class="card-header" style="align-items:center;">
        <div style="display:flex; align-items:center; gap:8px; flex-wrap:wrap; min-width:0;">
          <h2 style="margin:0; font-size:20px;">{{ currentModel.name }}</h2>
          <span class="badge badge-gray mono" style="cursor:pointer;" @click="copyText(currentModel.id)" title="点击复制 ID">{{ currentModel.id }} 📋</span>
          <span class="badge badge-blue">{{ getFamilyName(currentModel.familyId) }}</span>
        </div>
        <div style="display:flex; gap:8px; flex-shrink:0; white-space:nowrap;">
          <button class="btn btn-sm btn-outline" @click="openEditModelPage(currentModel)">编辑模型</button>
          <button class="btn btn-sm btn-danger" @click="requestDeleteModel(currentModel)">删除模型</button>
        </div>
      </div>

      <div class="detail-meta-strip">
        <div><span class="muted">模型厂商</span><b>{{ currentModel.vendor }}</b></div>
        <div><span class="muted">任务类型</span><b>{{ (currentModel.taskType || []).join(', ') || '-' }}</b></div>
        <div><span class="muted">架构类型</span><b>{{ (currentModel.architectureType || []).join(', ') || '-' }}</b></div>
        <div><span class="muted">模态</span><b>{{ (currentModel.modalities || []).join(', ') || '-' }}</b></div>
        <div><span class="muted">参数规模</span><b class="mono">{{ currentModel.parameterCount || '-' }}</b></div>
        <div><span class="muted">权重制品数</span><b class="mono">{{ currentModelArtifacts.length }}</b></div>
        <div><span class="muted">仿真支持</span><span class="badge" :class="currentModel.simulationSupported ? 'badge-green' : 'badge-gray'">{{ currentModel.simulationSupported ? '已支持' : '不支持' }}</span></div>
      </div>

      <!-- 2 Tabs -->
      <div class="tab-bar" style="margin-top:14px;">
        <button class="tab-btn" :class="{active: detailTab === 'basic'}" @click="detailTab = 'basic'">1. 基本信息</button>
        <button class="tab-btn" :class="{active: detailTab === 'artifacts'}" @click="detailTab = 'artifacts'">
          2. 权重制品 ({{ currentModelArtifacts.length }})
        </button>
      </div>

      <!-- TAB 1: BASIC INFO -->
      <div v-if="detailTab === 'basic'">
        <div class="table-wrap">
          <table class="kv-table">
            <tbody>
              <tr><th>模型名称</th><td><b>{{ currentModel.name }}</b></td><th>模型家族</th><td>{{ getFamilyName(currentModel.familyId) }}</td></tr>
              <tr><th>模型 ID (HF)</th><td class="mono">{{ currentModel.hfModelId || '-' }}</td><th>模型厂商</th><td>{{ currentModel.vendor }}</td></tr>
              <tr><th>任务类型</th><td>{{ (currentModel.taskType || []).join(', ') }}</td><th>架构类型</th><td>{{ (currentModel.architectureType || []).join(', ') }}</td></tr>
              <tr><th>模态</th><td>{{ (currentModel.modalities || []).join(', ') }}</td><th>参数规模</th><td class="mono">{{ currentModel.parameterCount || '-' }}</td></tr>
              <tr><th>层数</th><td class="mono">{{ currentModel.layerCount || '-' }}</td><th>上下文长度</th><td class="mono">{{ currentModel.contextLength || '-' }}</td></tr>
              <tr><th>创建时间</th><td class="mono">{{ formatDate(currentModel.createdAt) }}</td><th>更新时间</th><td class="mono">{{ formatDate(currentModel.updatedAt) }}</td></tr>
              <tr><th>支持仿真</th><td colspan="3"><span class="badge" :class="currentModel.simulationSupported ? 'badge-green' : 'badge-gray'">{{ currentModel.simulationSupported ? '已支持' : '不支持' }}</span></td></tr>
              <tr><th>描述说明</th><td colspan="3">{{ currentModel.description || '-' }}</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- TAB 2: WEIGHT ARTIFACTS -->
      <div v-if="detailTab === 'artifacts'">
        <div class="card-header" style="margin-bottom:10px; gap:8px; flex-wrap:wrap;">
          <div style="display:flex; gap:8px; flex-wrap:wrap; align-items:center;">
            <select class="form-control" style="width:160px;" v-model="artifactFilter.versionTag">
              <option value="">全部官方版本</option>
              <option v-for="vt in currentModelVersionTags" :key="vt" :value="vt">{{ vt }}</option>
            </select>
            <select class="form-control" style="width:150px;" v-model="artifactFilter.origin">
              <option value="">全部归档平台</option>
              <option v-for="o in store.ARTIFACT_ORIGIN_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
            <select class="form-control" style="width:140px;" v-model="artifactFilter.dtype">
              <option value="">全部精度策略</option>
              <option v-for="d in weightDtypeOptions" :key="d" :value="d">{{ d }}</option>
            </select>
          </div>
          <button class="btn btn-sm btn-primary" @click="openArtifactDrawer(null)">+ 新增权重制品</button>
        </div>

        <div class="table-wrap">
          <table class="compact-table">
            <thead>
              <tr>
                <th>制品名称</th>
                <th>官方权重版本</th>
                <th>归档平台</th>
                <th>精度策略</th>
                <th>归档地址 (URI)</th>
                <th>场景验证</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="a in filteredCurrentArtifacts" :key="a.id">
                <td>
                  <b>{{ a.name }}</b>
                  <div class="muted mono" style="font-size:11px;">{{ a.id }}</div>
                </td>
                <td>
                  <span class="badge badge-gray mono">{{ a.versionTag || '-' }}</span>
                </td>
                <td><span class="badge" :class="a.origin==='HUGGINGFACE'?'badge-blue':(a.origin==='MODELSCOPE'?'badge-green':'badge-gray')">{{ getOriginLabel(a.origin) }}</span></td>
                <td class="mono">
                  <b>{{ a.weightDtype }}</b>
                  <span v-if="a.quantizationMethod && a.quantizationMethod !== 'None'" class="muted"> / {{ a.quantizationMethod }}</span>
                </td>
                <td class="mono" style="font-size:11.5px; max-width:240px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;" :title="a.artifactUri">{{ a.artifactUri || '-' }}</td>
                <td>
                  <span class="badge" :class="isArtifactVerified(a) ? 'badge-green' : 'badge-gray'">
                    {{ isArtifactVerified(a) ? '已验证' : '未验证' }}
                  </span>
                </td>
                <td>
                  <div style="display:flex; gap:5px; white-space:nowrap;">
                    <button class="btn btn-xs btn-primary" @click="inspectArtifact = a">详情</button>
                    <button class="btn btn-xs btn-outline" @click="openArtifactDrawer(a)">编辑</button>
                    <button class="btn btn-xs btn-danger" @click="requestDeleteArtifact(a)">删除</button>
                  </div>
                </td>
              </tr>
              <tr v-if="filteredCurrentArtifacts.length === 0">
                <td colspan="7" style="text-align:center; padding:24px;" class="muted">暂无匹配的权重制品。</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Collapsible Linked Baselines Card (collapsed by default) -->
    <div class="card" style="margin-top:14px;">
      <div class="card-header" style="margin-bottom:0; cursor:pointer;" @click="linkedBaselinesExpanded = !linkedBaselinesExpanded">
        <h4 style="margin:0; font-size:14px;">已关联的场景基线 ({{ currentModelBaselines.length }})</h4>
        <button type="button" class="btn btn-xs btn-outline" @click.stop="linkedBaselinesExpanded = !linkedBaselinesExpanded">
          {{ linkedBaselinesExpanded ? '收起 ▾' : '展开 ▸' }}
        </button>
      </div>
      <div v-if="linkedBaselinesExpanded" style="margin-top:12px;">
        <div v-if="currentModelBaselines.length === 0" class="muted" style="font-size:12.5px;">
          当前尚无关联模型「{{ currentModel.name }}」的场景基线。
        </div>
        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>基线标题</th>
                <th>设备与规模</th>
                <th>部署模式 / 精度</th>
                <th>实测 SLA (P90)</th>
                <th>成熟度 / 状态</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="b in currentModelBaselines" :key="b.id">
                <td>
                  <a href="javascript:void(0)" class="mr-link" title="点击查看基线详情" @click="$emit('open-baseline', b.id)">{{ b.code }}</a>
                  <div style="font-size:12px; font-weight:500; margin-top:2px;">
                    <a href="javascript:void(0)" class="mr-link" style="color:var(--text-main); font-weight:500;" title="点击查看基线详情" @click="$emit('open-baseline', b.id)">{{ b.title }}</a>
                  </div>
                </td>
                <td style="font-size:12.5px;">
                  <div><b>{{ b.card_name || b.chip_model }}</b></div>
                  <div class="muted" style="font-size:12px;">{{ b.node_count }}节点 × {{ b.npus_per_node }}卡 = {{ b.total_npus }}卡</div>
                </td>
                <td style="font-size:12.5px;">
                  <div>{{ b.deploy_mode }}</div>
                  <div class="muted" style="font-size:12px;">{{ b.quantization || '—' }}</div>
                </td>
                <td style="font-size:12.5px;">
                  <template v-if="b.ttft_p90_ms > 0 || b.tpot_p90_ms > 0">
                    TTFT {{ b.ttft_p90_ms || '—' }}ms<br/>TPOT {{ b.tpot_p90_ms || '—' }}ms
                  </template>
                  <span v-else class="muted">—</span>
                </td>
                <td style="font-size:12px;">
                  <span class="badge" :class="b.maturity === 'Verified-Prod' ? 'badge-green' : (b.maturity === 'Verified-Lab' ? 'badge-blue' : 'badge-amber')">
                    {{ b.maturity === 'Verified-Prod' ? '商用验证' : (b.maturity === 'Verified-Lab' ? 'POC验证' : (b.maturity === 'Draft' ? '调优中' : b.maturity)) }}
                  </span>
                  <div style="margin-top:3px;">
                    <span class="badge" :class="b.publish_status === 'published' ? 'badge-green' : 'badge-gray'">
                      {{ b.publish_status === 'published' ? '已发布' : '未发布' }}
                    </span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>

  <!-- ==================== DRAWER: FAMILY CREATE/EDIT ==================== -->
  <div v-if="showFamilyDrawer" class="drawer-backdrop" @click.self="showFamilyDrawer = false">
    <div class="drawer">
      <div class="drawer-header">
        <h3 style="margin:0;">{{ familyForm.id ? '编辑模型家族' : '新建模型家族' }}</h3>
        <button class="btn btn-sm btn-outline" @click="showFamilyDrawer = false">关闭</button>
      </div>
      <div class="drawer-body">
        <div class="form-group">
          <label>家族名称 <span class="req">*</span></label>
          <input class="form-control" v-model="familyForm.name" placeholder="如 DeepSeek / Qwen / Hunyuan" />
          <div v-if="familyErrors.name" class="field-error">{{ familyErrors.name }}</div>
        </div>
        <div class="form-group">
          <label>模型厂商 <span class="req">*</span></label>
          <input class="form-control" v-model="familyForm.vendor" placeholder="如 DeepSeek / Alibaba / Tencent" />
          <div v-if="familyErrors.vendor" class="field-error">{{ familyErrors.vendor }}</div>
        </div>
        <div class="form-group">
          <label>家族说明</label>
          <textarea class="form-control" style="min-height:90px;" v-model="familyForm.description" placeholder="简述该模型家族的定位与覆盖范围..."></textarea>
        </div>
      </div>
      <div class="drawer-footer">
        <button class="btn btn-outline" @click="showFamilyDrawer = false">取消</button>
        <button class="btn btn-primary" @click="saveFamily">保存</button>
      </div>
    </div>
  </div>

  <!-- ==================== DRAWER: ARTIFACT CREATE/EDIT ==================== -->
  <div v-if="showArtifactDrawer" class="drawer-backdrop" @click.self="closeArtifactDrawer">
    <div class="drawer" style="width:600px; max-width:96vw;">
      <div class="drawer-header">
        <h3 style="margin:0;">{{ artifactForm.id ? '编辑权重制品' : '新增权重制品' }}</h3>
      </div>
      <div class="drawer-body" style="background:#f8fafc;">
        <div class="bl-section">
          <h4>1. 制品标识</h4>
          <div class="grid-2">
            <div class="form-group">
              <label>制品名称 <span class="req">*</span></label>
              <input class="form-control" v-model="artifactForm.name" placeholder="如 Official-FP8 / 910C-W4A8" />
              <div v-if="artifactErrors.name" class="field-error">{{ artifactErrors.name }}</div>
            </div>
            <div class="form-group">
              <label>
                官方权重版本 <span class="req">*</span>
                <span class="help-tip-icon" data-tip="官方发布的权重批次或版本（如 1214 / v1.0）">?</span>
              </label>
              <input class="form-control mono" v-model="artifactForm.versionTag" placeholder="如 1214 / 1017 / v1.0" />
              <div v-if="artifactErrors.versionTag" class="field-error">{{ artifactErrors.versionTag }}</div>
            </div>
          </div>
        </div>

        <div class="bl-section">
          <h4>2. 精度与量化</h4>
          <div class="grid-2">
            <div class="form-group">
              <label>精度策略 <span class="req">*</span></label>
              <select class="form-control" v-model="artifactForm.weightDtype">
                <option v-for="d in weightDtypeOptions" :key="d" :value="d">{{ d }}</option>
              </select>
              <div v-if="artifactErrors.weightDtype" class="field-error">{{ artifactErrors.weightDtype }}</div>
            </div>
            <div v-if="showQuantToolField" class="form-group">
              <label>量化工具</label>
              <select class="form-control" v-model="artifactForm.quantizationMethod">
                <option value="">不指定</option>
                <option v-for="q in store.QUANT_METHOD_OPTIONS" :key="q" :value="q">{{ q }}</option>
              </select>
            </div>
          </div>
        </div>

        <div class="bl-section" style="margin-bottom:0;">
          <h4>3. 归档与说明</h4>
          <div style="display:flex; flex-direction:column; gap:14px;">
            <div class="form-group">
              <label>归档平台</label>
              <select class="form-control" v-model="artifactForm.origin">
                <option v-for="o in store.ARTIFACT_ORIGIN_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>归档地址 (URI) <span class="req">*</span></label>
              <input class="form-control mono" v-model="artifactForm.artifactUri" placeholder="obs://... 或 https://huggingface.co/..." />
              <div v-if="artifactErrors.artifactUri" class="field-error">{{ artifactErrors.artifactUri }}</div>
            </div>
            <div class="form-group">
              <label>描述说明</label>
              <textarea class="form-control" style="min-height:80px;" v-model="artifactForm.notes" placeholder="如 适用 Ascend 950PR / 精度评测结论等"></textarea>
            </div>
          </div>
        </div>
      </div>
      <div class="drawer-footer">
        <button type="button" class="btn btn-outline" @click.stop.prevent="closeArtifactDrawer">取消</button>
        <button type="button" class="btn btn-primary" @click="saveArtifact">保存</button>
      </div>
    </div>
  </div>

  <!-- ==================== DRAWER: ARTIFACT DETAIL ==================== -->
  <div v-if="inspectArtifact" class="drawer-backdrop" @click.self="inspectArtifact = null">
    <div class="drawer" style="width:560px; max-width:96vw;">
      <div class="drawer-header">
        <div>
          <h3 style="margin:0;">{{ inspectArtifact.name }}</h3>
          <div class="muted mono" style="font-size:12px;">{{ inspectArtifact.id }} · 官方版本 {{ inspectArtifact.versionTag || '-' }}</div>
        </div>
        <button class="btn btn-sm btn-outline" @click="inspectArtifact = null">关闭</button>
      </div>
      <div class="drawer-body">
        <table class="kv-table" style="margin-bottom:14px;">
          <tbody>
            <tr><th>官方权重版本</th><td class="mono"><b>{{ inspectArtifact.versionTag || '-' }}</b></td><th>场景验证</th><td><span class="badge" :class="isArtifactVerified(inspectArtifact)?'badge-green':'badge-gray'">{{ isArtifactVerified(inspectArtifact)?'已验证':'未验证' }}</span></td></tr>
            <tr><th>归档平台</th><td>{{ getOriginLabel(inspectArtifact.origin) }}</td><th>登记时间</th><td class="mono">{{ formatDate(inspectArtifact.createdAt) }}</td></tr>
            <tr><th>精度策略</th><td class="mono"><b>{{ inspectArtifact.weightDtype }}</b></td><th>量化工具</th><td>{{ inspectArtifact.quantizationMethod || '—' }}</td></tr>
            <tr><th>归档地址</th><td colspan="3" class="mono" style="word-break:break-all;">{{ inspectArtifact.artifactUri || '-' }}</td></tr>
            <tr><th>描述说明</th><td colspan="3">{{ inspectArtifact.notes || '-' }}</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>

  <!-- ==================== MODAL: CONFIRM DELETE ==================== -->
  <div v-if="confirmModal.open" class="modal-backdrop" style="z-index:130;" @click.self="confirmModal.open = false">
    <div class="modal" style="max-width:440px;">
      <div class="modal-header">
        <h3 style="margin:0;">{{ confirmModal.title }}</h3>
        <button class="btn btn-sm btn-outline" @click="confirmModal.open = false">关闭</button>
      </div>
      <div class="modal-body">{{ confirmModal.message }}</div>
      <div class="modal-footer">
        <button class="btn btn-outline" @click="confirmModal.open = false">取消</button>
        <button class="btn btn-danger" @click="confirmModal.onConfirm && confirmModal.onConfirm()">确认删除</button>
      </div>
    </div>
  </div>
</div>
`
};
