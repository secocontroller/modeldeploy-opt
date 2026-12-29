// Enterprise Model Profile Registry Store (Schema-aligned with DeepSeek-V4.1-Flash, DeepSeek-V4-Pro, GLM-5.3-Flash, Hy4.1-Flash)
window.ModelRegistryStore = (function () {
  const STORAGE_KEY = 'ascendrecipe.model_registry.v2';

  const TASK_TYPE_OPTIONS = [
    '文本生成',
    '图像生成',
    '语音交互',
    '视频生成',
    '其它'
  ];

  const ARCH_TYPE_OPTIONS = [
    'Dense',
    'MoE',
    '混合架构 (Hybrid)',
    'Diffusion / DiT',
    'Encoder'
  ];

  const MODALITY_OPTIONS = [
    'Text',
    'Image',
    'Audio',
    'Video'
  ];

  const ARCHIVE_PLATFORM_OPTIONS = [
    { value: 'HUGGINGFACE', label: 'HuggingFace', badge: 'badge-blue' },
    { value: 'MODELSCOPE', label: 'ModelScope', badge: 'badge-green' },
    { value: 'OBS', label: '内部 OBS', badge: 'badge-amber' },
    { value: 'OTHER', label: '其它', badge: 'badge-gray' }
  ];

  const PRECISION_STRATEGY_OPTIONS = [
    'BF16',
    'FP16',
    'FP8',
    'MXFP8',
    'MXFP4',
    'W8A8',
    'W8A8C8',
    'W4A8',
    'W4A8C8',
    'W4A16',
    'W8A16'
  ];

  const QUANT_TOOL_OPTIONS = [
    '官方原生',
    'msModelSlim',
    'AutoAWQ / AWQ',
    'GPTQModel',
    'LLM Compressor',
    '其它'
  ];

  const WEIGHT_FORMAT_OPTIONS = [
    'Safetensors',
    'PyTorch Bin',
    'GGUF',
    'Other'
  ];

  function buildDefaultState() {
    return {
      schemaVersion: 2,
      families: [
        {
          id: 'MF-001',
          name: 'DeepSeek',
          vendor: 'DeepSeek',
          description: '深度求索开源大模型家族，覆盖 V4.1-Flash、V4-Pro 等长文本 MoE 模型。',
          createdAt: '2026-10-01T08:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        },
        {
          id: 'MF-002',
          name: 'GLM',
          vendor: 'Zhipu AI',
          description: '智谱 GLM-5 系列开源大模型家族，覆盖多模态混合稀疏与线性注意力模型。',
          createdAt: '2026-10-10T08:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        },
        {
          id: 'MF-003',
          name: 'Hunyuan',
          vendor: 'Tencent',
          description: '腾讯混元开源大模型家族，覆盖 Hy4.1-Flash 多模态 MoE 与 Engram 记忆架构。',
          createdAt: '2026-10-20T08:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        }
      ],
      models: [
        {
          id: 'MP-001',
          familyId: 'MF-001',
          hfModelId: 'deepseek-ai/DeepSeek-V4.1-Flash-1214',
          name: 'DeepSeek-V4.1-Flash',
          vendor: 'DeepSeek',
          taskType: ['文本生成'],
          architectureType: ['MoE'],
          modalities: ['Text', 'Image'],
          parameterCount: '552B (16B/8B)',
          layerCount: 40,
          contextLength: '1M',
          simulationSupported: true,
          description: '40层 CED MoE（Prefill 8B / Decode 16B），引入 CSA2、FP4 主 KV、SWA Bounded Replay、Engram 条件记忆与 DSpark 投机解码。',
          createdAt: '2026-11-01T09:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        },
        {
          id: 'MP-002',
          familyId: 'MF-001',
          hfModelId: 'deepseek-ai/DeepSeek-V4-Pro-0813',
          name: 'DeepSeek-V4-Pro',
          vendor: 'DeepSeek',
          taskType: ['文本生成'],
          architectureType: ['MoE'],
          modalities: ['Text'],
          parameterCount: '1.6T (49B)',
          layerCount: 61,
          contextLength: '1M',
          simulationSupported: true,
          description: '约 1.6T 总参数 / 49B 激活参数 MoE，采用 Hybrid CSA（Compress-4/128）与 mHC 残差连接。',
          createdAt: '2026-11-05T09:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        },
        {
          id: 'MP-003',
          familyId: 'MF-002',
          hfModelId: 'zai-org/GLM-5.3-Flash',
          name: 'GLM-5.3-Flash',
          vendor: 'Zhipu AI',
          taskType: ['文本生成'],
          architectureType: ['混合架构 (Hybrid)'],
          modalities: ['Text', 'Image', 'Video'],
          parameterCount: '320B (18B)',
          layerCount: 45,
          contextLength: '1M',
          simulationSupported: true,
          description: 'GLM-5 系列首个原生多模态模型，混合 KDA 线性注意力与 NoPE Sparse MLA，支持低/高/最大思考预算控制。',
          createdAt: '2026-11-10T09:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        },
        {
          id: 'MP-004',
          familyId: 'MF-003',
          hfModelId: 'tencent/Hy4.1-flash',
          name: 'Hy4.1-Flash',
          vendor: 'Tencent',
          taskType: ['文本生成'],
          architectureType: ['MoE'],
          modalities: ['Text', 'Image'],
          parameterCount: '220B (12B)',
          layerCount: 42,
          contextLength: '1M',
          simulationSupported: false,
          description: '42层 MoE + SigLIP2 视觉塔 + 63.5B Engram 记忆模块 + 5 层 Fuse012 DFly 投机解码草稿头。',
          createdAt: '2026-11-15T09:00:00Z',
          updatedAt: '2026-12-28T00:00:00Z'
        }
      ],
      artifacts: [
        {
          id: 'MA-001',
          modelId: 'MP-001',
          versionTag: '1214',
          releaseDate: '2026-12-14',
          name: 'Official MXFP (1214)',
          origin: 'OBS',
          weightDtype: 'MXFP4',
          quantizationMethod: '官方原生',
          weightFormat: 'Safetensors',
          artifactUri: 'obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/',
          notes: '950PR/950DT 官方原生 MXFP 权重，无需额外量化。',
          createdAt: '2026-12-14T16:00:00Z'
        },
        {
          id: 'MA-002',
          modelId: 'MP-001',
          versionTag: '1214',
          releaseDate: '2026-12-16',
          name: 'Ascend W4A8 (1214)',
          origin: 'MODELSCOPE',
          weightDtype: 'W4A8',
          quantizationMethod: 'msModelSlim',
          weightFormat: 'Safetensors',
          artifactUri: 'https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash',
          notes: '低比特量化制品，适合高并发部署。',
          createdAt: '2026-12-16T10:00:00Z'
        },
        {
          id: 'MA-003',
          modelId: 'MP-002',
          versionTag: '0813',
          releaseDate: '2026-08-13',
          name: 'Official 0813 (MXFP8+MXFP4)',
          origin: 'HUGGINGFACE',
          weightDtype: 'MXFP8',
          quantizationMethod: '官方原生',
          weightFormat: 'Safetensors',
          artifactUri: 'https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro-0813',
          notes: 'Attention 为 MXFP8、MoE 为 MXFP4，950DT 双机 16 卡直载。',
          createdAt: '2026-08-13T10:00:00Z'
        },
        {
          id: 'MA-004',
          modelId: 'MP-002',
          versionTag: '0813',
          releaseDate: '2026-09-01',
          name: 'Ascend W4A4C8 (0813)',
          origin: 'OBS',
          weightDtype: 'W4A8C8',
          quantizationMethod: 'msModelSlim',
          weightFormat: 'Safetensors',
          artifactUri: 'obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813-w4a4c8/',
          notes: '极低比特本地量化权重，支撑 950DT 单机 8 卡运行。',
          createdAt: '2026-09-01T10:00:00Z'
        },
        {
          id: 'MA-005',
          modelId: 'MP-003',
          versionTag: 'v1.0',
          releaseDate: '2026-11-20',
          name: 'GLM-5.3-Flash-w8a8-mxfp8',
          origin: 'MODELSCOPE',
          weightDtype: 'MXFP8',
          quantizationMethod: '官方原生',
          weightFormat: 'Safetensors',
          artifactUri: 'https://www.modelscope.cn/models/vllm-ascend/GLM-5.3-Flash-w8a8-mxfp8',
          notes: 'ModelScope 官方 950PR/950DT 专用 MXFP8 权重。',
          createdAt: '2026-11-20T10:00:00Z'
        },
        {
          id: 'MA-006',
          modelId: 'MP-003',
          versionTag: 'v1.0',
          releaseDate: '2026-11-18',
          name: 'Official BF16',
          origin: 'HUGGINGFACE',
          weightDtype: 'BF16',
          quantizationMethod: '',
          weightFormat: 'Safetensors',
          artifactUri: 'https://huggingface.co/zai-org/GLM-5.3-Flash',
          notes: 'HuggingFace 开源全精度权重。',
          createdAt: '2026-11-18T10:00:00Z'
        },
        {
          id: 'MA-007',
          modelId: 'MP-004',
          versionTag: 'v1.0',
          releaseDate: '2026-12-01',
          name: 'Hy4.1-Flash W4A4 (Prefill)',
          origin: 'OBS',
          weightDtype: 'W4A8',
          quantizationMethod: 'msModelSlim',
          weightFormat: 'Safetensors',
          artifactUri: 'obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a4-bf16-engram/',
          notes: 'Prefill 节点专用异构权重（W4A4 + BF16 Engram）。',
          createdAt: '2026-12-01T10:00:00Z'
        },
        {
          id: 'MA-008',
          modelId: 'MP-004',
          versionTag: 'v1.0',
          releaseDate: '2026-12-01',
          name: 'Hy4.1-Flash W4A8 + DFly5 (Decode)',
          origin: 'OBS',
          weightDtype: 'W4A8',
          quantizationMethod: 'msModelSlim',
          weightFormat: 'Safetensors',
          artifactUri: 'obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a8-int8-engram/',
          notes: 'Decode 节点专用异构权重（W4A8 + INT8 g16 Engram + DFly5）。',
          createdAt: '2026-12-01T10:30:00Z'
        }
      ]
    };
  }

  function normalize(state) {
    const taskTypeMap = {
      '语音识别 / 合成': '语音交互',
      '多模态理解': '其它',
      '向量 / 重排': '其它'
    };
    const allowedTasks = new Set(TASK_TYPE_OPTIONS);
    (state.models || []).forEach(m => {
      if (Array.isArray(m.architectureType) && m.architectureType.length > 1) {
        m.architectureType = [m.architectureType[0]];
      }
      if (Array.isArray(m.taskType)) {
        const seen = new Set();
        const mapped = [];
        m.taskType.forEach(t => {
          const val = taskTypeMap[t] || (allowedTasks.has(t) ? t : '其它');
          if (!seen.has(val)) {
            seen.add(val);
            mapped.push(val);
          }
        });
        m.taskType = mapped.length ? mapped : ['文本生成'];
      }
      if (typeof m.simulationSupported !== 'boolean') {
        m.simulationSupported = false;
      }
    });
    return state;
  }

  function load() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (parsed && Array.isArray(parsed.families) && Array.isArray(parsed.models) && Array.isArray(parsed.artifacts)) {
          return normalize(parsed);
        }
      }
    } catch (e) {}
    const fresh = buildDefaultState();
    save(fresh);
    return fresh;
  }

  function save(state) {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
    } catch (e) {}
  }

  function reset() {
    const fresh = buildDefaultState();
    save(fresh);
    return fresh;
  }

  function nextId(prefix, items) {
    if (Array.isArray(prefix)) {
      const tmp = prefix;
      prefix = items;
      items = tmp;
    }
    let maxNum = 0;
    const re = new RegExp(`^${prefix}-(\\d+)$`);
    (items || []).forEach(it => {
      const m = String(it.id || '').match(re);
      if (m) {
        const n = parseInt(m[1], 10);
        if (n > maxNum) maxNum = n;
      }
    });
    return `${prefix}-${String(maxNum + 1).padStart(3, '0')}`;
  }

  function getLatestArtifact(artifacts, modelId) {
    const list = (artifacts || []).filter(a => a.modelId === modelId);
    if (!list.length) return null;
    list.sort((a, b) => (b.releaseDate || b.createdAt || '').localeCompare(a.releaseDate || a.createdAt || ''));
    return list[0];
  }

  function getPlatformMeta(origin) {
    return ARCHIVE_PLATFORM_OPTIONS.find(p => p.value === origin) || ARCHIVE_PLATFORM_OPTIONS[ARCHIVE_PLATFORM_OPTIONS.length - 1];
  }

  return {
    TASK_TYPE_OPTIONS,
    ARCH_TYPE_OPTIONS,
    MODALITY_OPTIONS,
    ARCHIVE_PLATFORM_OPTIONS,
    PRECISION_STRATEGY_OPTIONS,
    QUANT_TOOL_OPTIONS,
    ARTIFACT_ORIGIN_OPTIONS: ARCHIVE_PLATFORM_OPTIONS,
    WEIGHT_DTYPE_OPTIONS: PRECISION_STRATEGY_OPTIONS,
    QUANT_METHOD_OPTIONS: QUANT_TOOL_OPTIONS,
    WEIGHT_FORMAT_OPTIONS,
    load,
    save,
    reset,
    nextId,
    getLatestArtifact,
    getPlatformMeta
  };
})();
