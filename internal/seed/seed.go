package seed

import (
	"encoding/json"
	"log"
	"strings"

	"modbaselib/internal/model"
	"modbaselib/internal/repository"
)

func f64(v float64) *float64 {
	return &v
}

func iptr(v int) *int {
	return &v
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return json.RawMessage(b)
}

// defaultAICardProfiles returns the exact 9 Ascend 950PR & 950DT device profiles aligned with
// Ascend/msmodeling (tensor_cast/device.py, class A5).
func defaultAICardProfiles() []model.AICardProfile {
	precs := []string{"FP16", "BF16", "FP32", "FP8", "HIF8", "MXFP8", "MXFP4", "INT8", "W8A8", "W8A8C8", "W4A8", "W4A8C8"}
	return []model.AICardProfile{
		// ---- Ascend 950PR (5 profiles in msModeling A5: HiBL 1.0, 1.4~1.6 TB/s) ----
		{
			CardName:                 "Ascend 950PR · Atlas 950 (32C/128G)",
			ChipModel:                "Ascend 950PR",
			ArchGeneration:           "A5",
			FormFactor:               "超节点模组",
			HBMCapacityGB:            128,
			HBMBandwidthGBs:          1600,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_950_486T_128G",
			Description:              "msModeling 官方画像 ATLAS_950_486T_128G（A5.Chip.C486T + M128G_1_6T，POD_1K 互联网格）：32 Cube / 64 Vector Core，128GB HBM（1.6 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950PR · Atlas 850 (32C/128G)",
			ChipModel:                "Ascend 950PR",
			ArchGeneration:           "A5",
			FormFactor:               "标准模组",
			HBMCapacityGB:            128,
			HBMBandwidthGBs:          1600,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_850_486T_128G",
			Description:              "msModeling 官方画像 ATLAS_850_486T_128G（A5.Chip.C486T + M128G_1_6T，SERVER_UB_1K 互联网格）：32 Cube / 64 Vector Core，128GB HBM（1.6 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950PR · Atlas 850 (32C/112G)",
			ChipModel:                "Ascend 950PR",
			ArchGeneration:           "A5",
			FormFactor:               "标准模组",
			HBMCapacityGB:            112,
			HBMBandwidthGBs:          1400,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_850_486T_112G",
			Description:              "msModeling 官方画像 ATLAS_850_486T_112G（A5.Chip.C486T + M112G_1_4T，SERVER_UB_1K 互联网格）：32 Cube / 64 Vector Core，112GB HBM（1.4 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950PR · Atlas 350 (28C/112G)",
			ChipModel:                "Ascend 950PR",
			ArchGeneration:           "A5",
			FormFactor:               "PCIe标卡",
			HBMCapacityGB:            112,
			HBMBandwidthGBs:          1400,
			FP16BF16TFLOPS:           f64(378),
			FP32TFLOPS:               f64(189),
			FP8TFLOPS:                f64(756),
			INT8TOPS:                 f64(756),
			MXFP4TFLOPS:              f64(1512),
			AICoreCount:              iptr(28),
			CubeCoreCount:            iptr(28),
			VectorCoreCount:          iptr(56),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 159,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_350_425T_112G",
			Description:              "msModeling 官方画像 ATLAS_350_425T_112G（A5.Chip.C425T + M112G_1_4T，PCIE2_UB4 互联网格）：28 Cube / 56 Vector Core，112GB HBM（1.4 TB/s），FP16/BF16 378T / FP32(HF32) 189T / FP8·HIF8·INT8 756T / MXFP4 1512T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950PR · Atlas 350 (28C/84G)",
			ChipModel:                "Ascend 950PR",
			ArchGeneration:           "A5",
			FormFactor:               "PCIe标卡",
			HBMCapacityGB:            84,
			HBMBandwidthGBs:          1400,
			FP16BF16TFLOPS:           f64(378),
			FP32TFLOPS:               f64(189),
			FP8TFLOPS:                f64(756),
			INT8TOPS:                 f64(756),
			MXFP4TFLOPS:              f64(1512),
			AICoreCount:              iptr(28),
			CubeCoreCount:            iptr(28),
			VectorCoreCount:          iptr(56),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 159,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_350_425T_84G",
			Description:              "msModeling 官方画像 ATLAS_350_425T_84G（A5.Chip.C425T + M84G_1_4T，PCIE2_UB4 互联网格）：28 Cube / 56 Vector Core，84GB HBM（1.4 TB/s），FP16/BF16 378T / FP32(HF32) 189T / FP8·HIF8·INT8 756T / MXFP4 1512T，Host 112 GB/s。",
		},
		// ---- Ascend 950DT (4 profiles in msModeling A5: HiZQ 2.0, 4.0 TB/s) ----
		{
			CardName:                 "Ascend 950DT · Atlas 950 (32C/144G)",
			ChipModel:                "Ascend 950DT",
			ArchGeneration:           "A5",
			FormFactor:               "超节点模组",
			HBMCapacityGB:            144,
			HBMBandwidthGBs:          4000,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_950_486T_144G",
			Description:              "msModeling 官方画像 ATLAS_950_486T_144G（A5.Chip.C486T + M144G_4T，POD_1K 互联网格）：32 Cube / 64 Vector Core，144GB HBM（4.0 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950DT · Atlas 950 (32C/96G)",
			ChipModel:                "Ascend 950DT",
			ArchGeneration:           "A5",
			FormFactor:               "超节点模组",
			HBMCapacityGB:            96,
			HBMBandwidthGBs:          4000,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_950_486T_96G",
			Description:              "msModeling 官方画像 ATLAS_950_486T_96G（A5.Chip.C486T + M96G_4_0T，POD_1K 互联网格）：32 Cube / 64 Vector Core，96GB HBM（4.0 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950DT · Atlas 850E (32C/96G)",
			ChipModel:                "Ascend 950DT",
			ArchGeneration:           "A5",
			FormFactor:               "标准模组",
			HBMCapacityGB:            96,
			HBMBandwidthGBs:          4000,
			FP16BF16TFLOPS:           f64(432),
			FP32TFLOPS:               f64(216),
			FP8TFLOPS:                f64(865),
			INT8TOPS:                 f64(865),
			MXFP4TFLOPS:              f64(1730),
			AICoreCount:              iptr(32),
			CubeCoreCount:            iptr(32),
			VectorCoreCount:          iptr(64),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_850E_486T_96G",
			Description:              "msModeling 官方画像 ATLAS_850E_486T_96G（A5.Chip.C486T + M96G_4_0T，SERVER_UB_1K 互联网格）：32 Cube / 64 Vector Core，96GB HBM（4.0 TB/s），FP16/BF16 432T / FP32(HF32) 216T / FP8·HIF8·INT8 865T / MXFP4 1730T，Host 112 GB/s。",
		},
		{
			CardName:                 "Ascend 950DT · Atlas 850E (28C/96G)",
			ChipModel:                "Ascend 950DT",
			ArchGeneration:           "A5",
			FormFactor:               "标准模组",
			HBMCapacityGB:            96,
			HBMBandwidthGBs:          4000,
			FP16BF16TFLOPS:           f64(378),
			FP32TFLOPS:               f64(189),
			FP8TFLOPS:                f64(756),
			INT8TOPS:                 f64(756),
			MXFP4TFLOPS:              f64(1512),
			AICoreCount:              iptr(28),
			CubeCoreCount:            iptr(28),
			VectorCoreCount:          iptr(56),
			InterconnectProtocol:     "UB",
			InterconnectBandwidthGBs: 840,
			HostInterface:            "Host 112GB/s (msModeling)",
			SupportedPrecisions:      precs,
			HasOperatorProfile:       true,
			SimHardwareName:          "ATLAS_850E_425T_96G",
			Description:              "msModeling 官方画像 ATLAS_850E_425T_96G（A5.Chip.C425T + M96G_4_0T，SERVER_UB_1K 互联网格）：28 Cube / 56 Vector Core，96GB HBM（4.0 TB/s），FP16/BF16 378T / FP32(HF32) 189T / FP8·HIF8·INT8 756T / MXFP4 1512T，Host 112 GB/s。",
		},
	}
}

func backfillAICardCatalog(repo *repository.Repository) error {
	// 1. Always upsert all 9 canonical msModeling A5 profiles.
	canonicalNames := map[string]bool{}
	for _, def := range defaultAICardProfiles() {
		canonicalNames[def.CardName] = true
		c := def
		if err := repo.UpsertHardwareProfile(&c); err != nil {
			return err
		}
	}

	// 2. Relink baselines from legacy non-msModeling 950PR/950DT rows and remove legacy rows.
	cards, err := repo.ListHardwareProfiles()
	if err != nil {
		return err
	}
	var prFlagshipID, dtFlagshipID int64
	for _, c := range cards {
		if c.CardName == "Ascend 950PR · Atlas 950 (32C/128G)" {
			prFlagshipID = c.ID
		} else if c.CardName == "Ascend 950DT · Atlas 950 (32C/144G)" {
			dtFlagshipID = c.ID
		}
	}
	legacyNames := map[string]bool{
		"Ascend 950PR (32C/128G)": true,
		"Ascend 950PR (32C/112G)": true,
		"Ascend 950PR (28C/128G)": true,
		"Ascend 950PR (28C/112G)": true,
		"Ascend 950DT (36C/144G)": true,
		"Ascend 950DT (36C/128G)": true,
		"Ascend 950DT (32C/144G)": true,
		"Ascend 950DT (28C/96G)":  true,
	}
	for _, c := range cards {
		if !legacyNames[c.CardName] || canonicalNames[c.CardName] {
			continue
		}
		targetID := prFlagshipID
		if strings.Contains(c.ChipModel, "950DT") {
			targetID = dtFlagshipID
		}
		if targetID > 0 && targetID != c.ID {
			log.Printf("[INFO] Migrating legacy device profile %q (id=%d) -> msModeling profile id=%d", c.CardName, c.ID, targetID)
			if err := repo.RelinkAndDeleteLegacyCard(c.ID, targetID); err != nil {
				return err
			}
		}
	}
	return repo.BackfillBaselineCardLinks()
}

// EnsureSeedData seeds real Ascend 950PR/950DT devices, 4 flagship models from HuggingFace/ModelScope,
// and 9 realistic scenario baselines with real vLLM Ascend deliverables.
func EnsureSeedData(repo *repository.Repository) error {
	models, err := repo.ListModels()
	if err != nil {
		return err
	}
	if len(models) > 0 {
		log.Printf("[INFO] Database already initialized with %d models; checking AI Card catalog & baseline links.", len(models))
		return backfillAICardCatalog(repo)
	}
	log.Printf("[INFO] Empty database detected. Seeding AscendRecipe 950PR/950DT + 4-model library...")

	// 1. Devices: Ascend 950PR & Ascend 950DT
	hwDefs := defaultAICardProfiles()
	for i := range hwDefs {
		if err := repo.UpsertHardwareProfile(&hwDefs[i]); err != nil {
			return err
		}
	}
	cards, err := repo.ListHardwareProfiles()
	if err != nil {
		return err
	}
	cardByName := map[string]model.AICardProfile{}
	for _, c := range cards {
		cardByName[c.CardName] = c
	}
	c950PR := cardByName["Ascend 950PR · Atlas 950 (32C/128G)"]
	c950DT := cardByName["Ascend 950DT · Atlas 950 (32C/144G)"]

	// 2. Models: DeepSeek-V4.1-Flash, DeepSeek-V4-Pro, GLM-5.3-Flash, Hy4.1-Flash
	mDSV41 := model.ModelSpec{
		Code:                 "deepseek-v4.1-flash",
		Name:                 "DeepSeek-V4.1-Flash",
		Family:               "DeepSeek",
		Vendor:               "DeepSeek",
		RepoID:               "deepseek-ai/DeepSeek-V4.1-Flash-1214",
		TaskType:             "多模态理解",
		ArchType:             "MoE",
		Modalities:           []string{"Text", "Image"},
		TotalParamsB:         552.0,
		ActiveParamsB:        16.0,
		PrefillActiveParamsB: 8.0,
		NumLayers:            40,
		HiddenSize:           5120,
		AttentionType:        "CSA2 Sparse MLA + SWA Bounded Replay",
		MaxContextLen:        1048576,
		NumExperts:           384,
		ActiveExperts:        6,
		KVBytesPerToken:      890,
		HasVisionTower:       true,
		HasEngramMemory:      true,
		EngramSizeGB:         120.0,
		SimulationSupported:  true,
		SpecDecodeMethod:     "DSpark",
		TokenizerMode:        "auto",
		ReasoningParser:      "deepseek_r1",
		ToolCallParser:       "deepseek_v3",
		ArchitectureNotes:    "40层 Causal Encoder-Decoder MoE（20 Encoder + 20 Decoder），Prefill 激活 8B、Decode 激活 16B，引入 CSA2、FP4 主 KV、Single-Pass mHC、Engram 条件记忆与 DSpark 投机解码，全局 KV 低至 890 B/token。",
		Variants: []model.ModelVariant{
			{
				Name:              "Official MXFP (1214)",
				ParamSpec:         "552B-A16B/8B",
				Checkpoint:        "DeepSeek-V4.1-Flash-1214",
				QuantFormat:       "MXFP4/MXFP8",
				ArchiveURL:        "https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash-1214",
				InternalMirrorURL: "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
				DiskGB:            320,
				MinVRAMGB:         420,
				RecommendedChips:  []string{"Ascend 950PR", "Ascend 950DT"},
				Notes:             "950DT/950PR 官方原生 MXFP 权重，无需额外离线量化。",
			},
			{
				Name:              "Ascend W4A8 (1214)",
				ParamSpec:         "552B-A16B/8B",
				Checkpoint:        "DeepSeek-V4.1-Flash-1214-w4a8",
				QuantFormat:       "W4A8",
				ArchiveURL:        "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
				InternalMirrorURL: "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214-w4a8/",
				DiskGB:            290,
				MinVRAMGB:         380,
				RecommendedChips:  []string{"Ascend 950PR", "Ascend 950DT"},
				Notes:             "昇腾低比特量化制品，显存占用更低，适合单机或高并发场景。",
			},
		},
	}

	mDSV4Pro := model.ModelSpec{
		Code:                 "deepseek-v4-pro",
		Name:                 "DeepSeek-V4-Pro",
		Family:               "DeepSeek",
		Vendor:               "DeepSeek",
		RepoID:               "deepseek-ai/DeepSeek-V4-Pro-0813",
		TaskType:             "文本生成",
		ArchType:             "MoE",
		Modalities:           []string{"Text"},
		TotalParamsB:         1600.0,
		ActiveParamsB:        49.0,
		PrefillActiveParamsB: 49.0,
		NumLayers:            61,
		HiddenSize:           7168,
		AttentionType:        "Hybrid CSA (Compress-4 / Compress-128) + mHC",
		MaxContextLen:        1048576,
		NumExperts:           512,
		ActiveExperts:        8,
		KVBytesPerToken:      1620,
		HasVisionTower:       false,
		HasEngramMemory:      false,
		SimulationSupported:  true,
		SpecDecodeMethod:     "DSpark",
		TokenizerMode:        "auto",
		ReasoningParser:      "deepseek_r1",
		ToolCallParser:       "deepseek_v3",
		ArchitectureNotes:    "约 1.6T 总参数 / 49B 激活参数 MoE，采用 Compress-4/Compress-128 混合注意力与 mHC 残差连接；支持原版 MXFP8(Attn)+MXFP4(MoE) 权重及本地量化 W4A4C8。",
		Variants: []model.ModelVariant{
			{
				Name:              "Official 0813 (MXFP8+MXFP4)",
				ParamSpec:         "1.6T-A49B",
				Checkpoint:        "DeepSeek-V4-Pro-0813",
				QuantFormat:       "MXFP8/MXFP4",
				ArchiveURL:        "https://huggingface.co/deepseek-ai/DeepSeek-V4-Pro-0813",
				InternalMirrorURL: "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813/",
				DiskGB:            860,
				MinVRAMGB:         1020,
				RecommendedChips:  []string{"Ascend 950DT"},
				Notes:             "Attention 为 MXFP8、MoE 为 MXFP4，950DT 双节点 16 卡可直载无需再量化。",
			},
			{
				Name:              "Ascend W4A4C8 (0813)",
				ParamSpec:         "1.6T-A49B",
				Checkpoint:        "DeepSeek-V4-Pro-0813-w4a4c8",
				QuantFormat:       "W4A8C8",
				ArchiveURL:        "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4-Pro-0813",
				InternalMirrorURL: "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813-w4a4c8/",
				DiskGB:            520,
				MinVRAMGB:         720,
				RecommendedChips:  []string{"Ascend 950PR", "Ascend 950DT"},
				Notes:             "通过 msModelSlim 本地量化的极低比特版本，大幅压缩显存以支撑单机 8 卡 950DT 部署。",
			},
		},
	}

	mGLM53 := model.ModelSpec{
		Code:                 "glm-5.3-flash",
		Name:                 "GLM-5.3-Flash",
		Family:               "GLM",
		Vendor:               "Zhipu AI",
		RepoID:               "zai-org/GLM-5.3-Flash",
		TaskType:             "多模态理解",
		ArchType:             "混合架构 (Hybrid)",
		Modalities:           []string{"Text", "Image", "Video"},
		TotalParamsB:         320.0,
		ActiveParamsB:        18.0,
		PrefillActiveParamsB: 18.0,
		NumLayers:            45,
		HiddenSize:           5120,
		AttentionType:        "Hybrid KDA Linear + NoPE Sparse MLA",
		MaxContextLen:        1048576,
		NumExperts:           256,
		ActiveExperts:        8,
		KVBytesPerToken:      1024,
		HasVisionTower:       true,
		HasEngramMemory:      false,
		SimulationSupported:  true,
		SpecDecodeMethod:     "MTP",
		TokenizerMode:        "auto",
		ReasoningParser:      "glm45",
		ToolCallParser:       "glm45",
		ArchitectureNotes:    "GLM-5 系列首个原生多模态模型，320B-A18B 混合稀疏+线性注意力（KDA + NoPE Sparse MLA）+ mHC；950PR/950DT PD 分离推荐 Prefill TP1/PCP8、Decode PCP1 并启用 MTP。",
		Variants: []model.ModelVariant{
			{
				Name:              "GLM-5.3-Flash-w8a8-mxfp8",
				ParamSpec:         "320B-A18B",
				Checkpoint:        "GLM-5.3-Flash-w8a8-mxfp8",
				QuantFormat:       "MXFP8",
				ArchiveURL:        "https://www.modelscope.cn/models/vllm-ascend/GLM-5.3-Flash-w8a8-mxfp8",
				InternalMirrorURL: "obs://ascend-model-hub/glm/GLM-5.3-Flash-w8a8-mxfp8/",
				DiskGB:            330,
				MinVRAMGB:         420,
				RecommendedChips:  []string{"Ascend 950PR", "Ascend 950DT"},
				Notes:             "官方 ModelScope 发布的 950PR/950DT 专用 MXFP8 权重。",
			},
			{
				Name:              "Official BF16",
				ParamSpec:         "320B-A18B",
				Checkpoint:        "GLM-5.3-Flash",
				QuantFormat:       "BF16",
				ArchiveURL:        "https://huggingface.co/zai-org/GLM-5.3-Flash",
				InternalMirrorURL: "obs://ascend-model-hub/glm/GLM-5.3-Flash-bf16/",
				DiskGB:            640,
				MinVRAMGB:         760,
				RecommendedChips:  []string{"Ascend 950DT"},
				Notes:             "HuggingFace 官方开源全精度权重（MIT License），可作校准源。",
			},
		},
	}

	mHY41 := model.ModelSpec{
		Code:                 "hy4.1-flash",
		Name:                 "Hy4.1-Flash",
		Family:               "Hunyuan",
		Vendor:               "Tencent",
		RepoID:               "tencent/Hy4.1-flash",
		TaskType:             "多模态理解",
		ArchType:             "MoE",
		Modalities:           []string{"Text", "Image"},
		TotalParamsB:         220.0,
		ActiveParamsB:        12.0,
		PrefillActiveParamsB: 11.3,
		NumLayers:            42,
		HiddenSize:           4096,
		AttentionType:        "SWA + IndexPool Sparse MLA",
		MaxContextLen:        1048576,
		NumExperts:           512,
		ActiveExperts:        17,
		KVBytesPerToken:      960,
		HasVisionTower:       true,
		HasEngramMemory:      true,
		EngramSizeGB:         63.5,
		SimulationSupported:  false,
		SpecDecodeMethod:     "DFly5",
		TokenizerMode:        "auto",
		ReasoningParser:      "hunyuan",
		ToolCallParser:       "hunyuan",
		ArchitectureNotes:    "42层语言主干（1 Dense + 41 MoE）+ SigLIP2 视觉塔 + 63.5B Engram 条件记忆模块 + 内置 5 层 Fuse012 DFly 投机解码草稿头；PD 分离典型形态为 Prefill W4A4 + Decode W4A8 异构权重。",
		Variants: []model.ModelVariant{
			{
				Name:              "Hy4.1-Flash W4A4 (Prefill)",
				ParamSpec:         "220B-A12B",
				Checkpoint:        "Hy4.1-Flash-w4a4-engram-bf16",
				QuantFormat:       "W4A8",
				ArchiveURL:        "https://www.modelscope.cn/models/tencent/Hy4.1-flash",
				InternalMirrorURL: "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a4-bf16-engram/",
				DiskGB:            185,
				MinVRAMGB:         240,
				RecommendedChips:  []string{"Ascend 950DT"},
				Notes:             "Prefill (DP4) 专用权重：W4A4 主干 + BF16 Engram。",
			},
			{
				Name:              "Hy4.1-Flash W4A8 + DFly5 (Decode)",
				ParamSpec:         "220B-A12B",
				Checkpoint:        "Hy4.1-Flash-w4a8-engram-int8-g16",
				QuantFormat:       "W4A8",
				ArchiveURL:        "https://huggingface.co/tencent/Hy4.1-flash",
				InternalMirrorURL: "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a8-int8-engram/",
				DiskGB:            210,
				MinVRAMGB:         260,
				RecommendedChips:  []string{"Ascend 950DT", "Ascend 950PR"},
				Notes:             "Decode (DP8) 专用权重：W4A8 主干 + INT8(g16) Engram + DFly 5-token 草稿权重。",
			},
		},
	}

	modelPtrs := []*model.ModelSpec{&mDSV41, &mDSV4Pro, &mGLM53, &mHY41}
	for _, m := range modelPtrs {
		if _, err := repo.CreateModel(m); err != nil {
			return err
		}
	}

	// Helper to build ScenarioBaseline with card link & deploy_hardware_config
	mkBL := func(b model.ScenarioBaseline, card model.AICardProfile, form, ic, net string, ddr int) model.ScenarioBaseline {
		cid := card.ID
		b.CardID = &cid
		b.ChipModel = card.ChipModel
		b.NodeFormFactor = card.FormFactor
		b.Interconnect = ic
		b.HostDRAMGB = ddr
		b.TotalNPUs = b.NodeCount * b.NPUsPerNode
		b.DeployHardwareConfig = &model.DeployHardwareConfig{
			DeployForm:       form,
			Nodes:            b.NodeCount,
			CardsPerNode:     b.NPUsPerNode,
			TotalCards:       b.TotalNPUs,
			InterconnectType: ic,
			InterNodeNetwork: net,
			HostDDRGB:        ddr,
		}
		return b
	}

	// 3. Seed 9 Realistic Scenario Baselines aligned with official vLLM Ascend docs
	baselines := []struct {
		bl       model.ScenarioBaseline
		delivFn  func(repo *repository.Repository, blID int64, b model.ScenarioBaseline)
		valRuns  []model.ValidationRun
	}{
		// #1 DeepSeek-V4.1-Flash · 950PR 2N16C · 1P1D PD-Disaggregated (Published, Prod)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-DSV41F-950PR-2N16C-PD-001",
				Title:              "DeepSeek-V4.1-Flash · 950PR 双机16卡 1P1D 低时延商用基线",
				ModelID:            mDSV41.ID,
				ModelCode:          mDSV41.Code,
				ModelVariant:       "Official MXFP (1214)",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				NodeCount:          2,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "长输入低时延交互 / Agentic",
				InputLenAvg:        16384,
				InputLenP95:        32768,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        64,
				QPS:                6.8,
				PrefixCacheHitRatio: 0.45,
				MultimodalEnabled:  false,
				DeployMode:         "PD-Disaggregated",
				TopologySummary:    "1P1D (P: TP1/DP8/EP8 + D: TP1/DP8/EP8)",
				Quantization:       "MXFP4",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "MooncakeConnectorV2",
				ParallelConfig: model.ParallelConfig{
					Prefill: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 8192, MaxModelLen: 150000, GPUMemoryUtilization: 0.90, EnableEPLB: true, EngramCPUOffload: true},
					Decode:  &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 86, MaxNumBatchedTokens: 1024, MaxModelLen: 150000, GPUMemoryUtilization: 0.92, EnableSpecDecode: true, SpecTokens: 5, ACLGraphMode: "FULL_DECODE_ONLY", MoEBackend: "deep_gemm_mega_moe_opt"},
				},
				TargetTTFTMS:        150,
				TargetTPOTMS:        10,
				TTFTAvgMS:           102.4,
				TTFTP90MS:           128.5,
				TTFTP99MS:           146.0,
				TPOTAvgMS:           7.4,
				TPOTP90MS:           8.6,
				TPOTP99MS:           9.7,
				ThroughputPerNPUTPS:    320,
				TotalThroughputTPS:  5120,
				HBMPeakGB:           72.5,
				StabilityHours:      72,
				ImageURI:            "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:           "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
				OwnerFDE:            "张伟",
				Summary:             "基于官方 vLLM Ascend 文档 5.3 节 950PR 1P1D 参考实现，Prefill 启用 EPLB 与 SWA Bounded Replay，Decode 启用 DSpark 投机解码与 FULL_DECODE_ONLY ACLGraph。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"proxy_mode":          "bundled",
						"prefill_image":       "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"decode_image":        "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"proxy_image":         "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"prefill_weight_uri":  "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
						"decode_weight_uri":   "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
						"prefill_docker_args": "docker run -itd --name dsv41_prefill -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:{{WEIGHT_DIR}} quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"decode_docker_args":  "docker run -itd --name dsv41_decode -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:{{WEIGHT_DIR}} quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"proxy_docker_args":   "docker run -itd --name dsv41_proxy --net=host quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"host_requirements": map[string]any{
							"npu_driver_hdk":     "Ascend HDK 25.6.RC3.1 (Driver 25.6.RC3.1 / Firmware 7.7.0.3)",
							"npu_driver_hdk_uri": "obs://ascend-releases/hdk/25.6.RC3.1/Ascend-hdk-950-driver_firmware.tar.gz",
						},
						"manual_doc_url": "https://docs.vllm.ai/projects/ascend/en/latest/tutorials/models/DeepSeek-V4.1-Flash.html",
						"deploy_config": strings.Join([]string{
							"VLLM_USE_V2_MODEL_RUNNER=1",
							"VLLM_USE_FASTOKENS=1",
							"HCCL_OP_EXPANSION_MODE=CCU_SCHED",
							"HCCL_BUFFSIZE=1600",
							"HCCL_CONNECT_TIMEOUT=1200",
							"HCCL_EXEC_TIMEOUT=3600",
							"VLLM_EXECUTE_MODEL_TIMEOUT_SECONDS=3000",
							"OMP_PROC_BIND=false",
							"OMP_NUM_THREADS=1",
							"PYTORCH_NPU_ALLOC_CONF=expandable_segments:True",
						}, "\n"),
						"preflight_script": strings.Join([]string{
							"#!/usr/bin/env bash",
							"set -euo pipefail",
							"FAIL=0",
							"echo '[PREFLIGHT] Checking Ascend NPU driver & firmware (expect HDK 25.6.RC3.1)...'",
							"if ! command -v npu-smi >/dev/null 2>&1; then",
							"  echo '[FAIL] npu-smi not found. Install Ascend HDK 25.6.RC3.1 from: obs://ascend-releases/hdk/25.6.RC3.1/Ascend-hdk-950-driver_firmware.tar.gz'",
							"  FAIL=1",
							"else",
							"  npu-smi info",
							"fi",
							"echo '[PREFLIGHT] Checking Docker & Ascend Docker Runtime...'",
							"if ! command -v docker >/dev/null 2>&1; then",
							"  echo '[FAIL] docker not found. Please install Docker Engine and Ascend Docker Runtime.'",
							"  FAIL=1",
							"else",
							"  docker info >/dev/null 2>&1 || { echo '[FAIL] docker daemon not reachable.'; FAIL=1; }",
							"fi",
							"echo '[PREFLIGHT] Checking Host DDR & locked memory limit (ulimit -l)...'",
							"free -g || true",
							"ulimit -l || true",
							"echo '[PREFLIGHT] Checking interconnect NIC & MTU...'",
							"if command -v ip >/dev/null 2>&1 && [ -n \"${NIC_NAME:-}\" ]; then",
							"  ip link show \"${NIC_NAME}\" || echo \"[WARN] NIC ${NIC_NAME} not found on this host (verify NIC_NAME in config/cluster.env)\"",
							"fi",
							"echo '[PREFLIGHT] Checking disk space for weights...'",
							"df -h \"$(dirname \"${WEIGHT_DIR:-/data/weights}\")\" 2>/dev/null || df -h /",
							"if [ \"$FAIL\" -ne 0 ]; then",
							"  echo '[REMEDIATION] 1) Install Ascend HDK 25.6.RC3.1 from obs://ascend-releases/hdk/25.6.RC3.1/Ascend-hdk-950-driver_firmware.tar.gz'",
							"  echo '[REMEDIATION] 2) Ensure Ascend Docker Runtime is configured and docker daemon is running.'",
							"  echo '[REMEDIATION] 3) Reserve >=1TB Host DDR and set ulimit -l unlimited for Engram CPU offload.'",
							"  exit 1",
							"fi",
							"echo '[PASS] DeepSeek-V4.1-Flash host preflight passed.'",
						}, "\n"),
						"verify_attachments": []map[string]any{
							{
								"filename":   "functional_smoke_dsv41.sh",
								"category":   "功能冒烟",
								"encoding":   "text",
								"size_bytes": 680,
								"content": strings.Join([]string{
									"#!/usr/bin/env bash",
									"set -euo pipefail",
									"SERVICE_URL=\"${SERVICE_URL:-http://${PROXY_HOST_IP:-127.0.0.1}:${PROXY_PORT:-1999}}\"",
									"MODEL_NAME=\"${SERVED_MODEL_NAME:-dsv41}\"",
									"echo \"[SMOKE] Checking ${SERVICE_URL}/healthcheck ...\"",
									"HTTP_CODE=$(curl -sS -o /dev/null -w '%{http_code}' \"${SERVICE_URL}/healthcheck\" || echo 000)",
									"echo \"[SMOKE] /healthcheck -> HTTP ${HTTP_CODE}\"",
									"[ \"${HTTP_CODE}\" = \"200\" ] || { echo \"[FAIL] /healthcheck returned ${HTTP_CODE}\"; exit 1; }",
									"echo \"[SMOKE] Checking ${SERVICE_URL}/v1/models ...\"",
									"curl -sfS \"${SERVICE_URL}/v1/models\" | grep -q \"${MODEL_NAME}\"",
									"echo \"[SMOKE] Sending DeepSeek-V4.1-Flash Section 6.1 text verification request ...\"",
									"RESP=$(curl -sfS \"${SERVICE_URL}/v1/chat/completions\" \\",
									"  -H 'Content-Type: application/json' \\",
									"  -d \"{\\\"model\\\":\\\"${MODEL_NAME}\\\",\\\"messages\\\":[{\\\"role\\\":\\\"user\\\",\\\"content\\\":\\\"What is 1 + 1? Answer briefly.\\\"}],\\\"chat_template_kwargs\\\":{\\\"reasoning_effort\\\":50},\\\"temperature\\\":0,\\\"max_completion_tokens\\\":64}\")",
									"echo \"[SMOKE] Response: ${RESP}\"",
									"echo \"${RESP}\" | grep -q \"2\" && echo \"[PASS] DeepSeek-V4.1-Flash functional smoke passed.\" || { echo \"[FAIL] Unexpected smoke response.\"; exit 1; }",
								}, "\n"),
							},
						},
						"risk_notes": "28 Cube Core 卡型需改用 openEuler 预览镜像；36 Cube Core 需安装 patched FlashMLA/deep-jit-cache；Prefill/Decode 容器必须包含 fastokens>=0.3.6。",
					},
				}),
			}, c950PR, "node", "UB 800GB/s", "RoCE v2 400G", 1024),
			delivFn: seedDSV41PDDeliverables,
			valRuns: []model.ValidationRun{
				{ProjectName: "某银行智能研发助手POC", Tester: "李明", TargetChip: "Ascend 950PR", TargetNodes: 2, TargetNPUs: 16, WorkloadDesc: "16K/1K @ C=64", TargetTTFTMS: 150, TargetTPOTMS: 10, MeasuredTTFTP90MS: 126.2, MeasuredTPOTP90MS: 8.5, MeasuredThroughputTPS: 5210, AccuracyPass: true, SLAVerdict: "PASS", Notes: "72小时长稳通过"},
			},
		},

		// #2 DeepSeek-V4.1-Flash · 950DT 2N16C · PD-Memcache (Published, Prod)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-DSV41F-950DT-2N16C-MEM-002",
				Title:              "DeepSeek-V4.1-Flash · 950DT 双机16卡 Memcache 三级KV池基线",
				ModelID:            mDSV41.ID,
				ModelCode:          mDSV41.Code,
				ModelVariant:       "Official MXFP (1214)",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				NodeCount:          2,
				NPUsPerNode:        8,
				NVMeSSDRequired:    true,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "高命中率多轮对话 / 长文档",
				InputLenAvg:        32768,
				InputLenP95:        65536,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        64,
				QPS:                5.4,
				PrefixCacheHitRatio: 0.72,
				DeployMode:         "PD-Memcache",
				TopologySummary:    "1P1D + Memcache L3 (P: TP1/DP8/EP8 + D: TP1/DP8/EP8)",
				Quantization:       "MXFP4",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "MultiConnector (MooncakeConnectorV2 + AscendStoreConnector)",
				ParallelConfig: model.ParallelConfig{
					Prefill: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 8192, MaxModelLen: 150000, GPUMemoryUtilization: 0.90, EnableEPLB: true, EngramCPUOffload: true},
					Decode:  &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 86, MaxNumBatchedTokens: 1024, MaxModelLen: 150000, GPUMemoryUtilization: 0.92, EnableSpecDecode: true, SpecTokens: 5, ACLGraphMode: "FULL_DECODE_ONLY", MoEBackend: "deep_gemm_mega_moe"},
				},
				TargetTTFTMS:       160,
				TargetTPOTMS:       10,
				TTFTAvgMS:          112.0,
				TTFTP90MS:          138.0,
				TTFTP99MS:          154.0,
				TPOTAvgMS:          7.9,
				TPOTP90MS:          9.1,
				TPOTP99MS:          9.9,
				ThroughputPerNPUTPS:   305,
				TotalThroughputTPS: 4880,
				HBMPeakGB:          94.0,
				StabilityHours:     48,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
				OwnerFDE:           "陈浩",
				Summary:            "基于官方文档 5.4.1 节，引入 HBM+DRAM+NVMe SSD 三级 Memcache KV 池化（Prefill use_layerwise=true / Decode false），大幅降低多轮对话重复前缀 TTFT。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"proxy_mode":          "bundled",
						"prefill_image":       "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"decode_image":        "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"proxy_image":         "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"memcache_image":      "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"prefill_weight_uri":  "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
						"decode_weight_uri":   "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
						"prefill_docker_args": "docker run -itd --name dsv41_prefill -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v /lib/route.conf:/lib/route.conf:ro --device={{DEDICATED_NVME_DEVICE}} -v {{WEIGHT_DIR}}:{{WEIGHT_DIR}} quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"decode_docker_args":  "docker run -itd --name dsv41_decode -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v /lib/route.conf:/lib/route.conf:ro --device={{DEDICATED_NVME_DEVICE}} -v {{WEIGHT_DIR}}:{{WEIGHT_DIR}} quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"proxy_docker_args":   "docker run -itd --name dsv41_proxy --net=host quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"host_requirements": map[string]any{
							"npu_driver_hdk":     "Ascend HDK 25.6.RC3.1 (Driver 25.6.RC3.1 / Firmware 7.7.0.3)",
							"npu_driver_hdk_uri": "obs://ascend-releases/hdk/25.6.RC3.1/Ascend-hdk-950-driver_firmware.tar.gz",
						},
						"manual_doc_url": "https://docs.vllm.ai/projects/ascend/en/latest/tutorials/models/DeepSeek-V4.1-Flash.html",
						"deploy_config": strings.Join([]string{
							"VLLM_USE_V2_MODEL_RUNNER=1",
							"VLLM_USE_FASTOKENS=1",
							"HCCL_OP_EXPANSION_MODE=CCU_SCHED",
							"HCCL_BUFFSIZE=1600",
							"OMP_PROC_BIND=false",
							"OMP_NUM_THREADS=1",
							"PYTORCH_NPU_ALLOC_CONF=expandable_segments:True",
						}, "\n"),
						"risk_notes": "ubsio.standalone.force_new_disk=true 每次启动会格式化清空 NVMe 盘！复用已有池务必改为 false。\nAtlas 850/850E 请保持 moe_backend=deep_gemm_mega_moe。",
					},
				}),
			}, c950DT, "superpod", "UB 800GB/s", "UB SuperPoD", 2048),
			delivFn: seedDSV41MemcacheDeliverables,
		},

		// #3 DeepSeek-V4.1-Flash · 950PR 1N8C · Colocated (Published, Prod)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-DSV41F-950PR-1N8C-COL-003",
				Title:              "DeepSeek-V4.1-Flash · 950PR 单机8卡 PD混合高吞吐基线",
				ModelID:            mDSV41.ID,
				ModelCode:          mDSV41.Code,
				ModelVariant:       "Official MXFP (1214)",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				NodeCount:          1,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "单机敏捷交付 / 通用对话",
				InputLenAvg:        8192,
				InputLenP95:        16384,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        32,
				QPS:                3.6,
				PrefixCacheHitRatio: 0.35,
				DeployMode:         "Colocated",
				TopologySummary:    "PD混合 (TP1/DP8/EP8)",
				Quantization:       "MXFP4",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "None",
				ParallelConfig: model.ParallelConfig{
					Colocated: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 64, MaxNumBatchedTokens: 8192, MaxModelLen: 150000, GPUMemoryUtilization: 0.90, EngramCPUOffload: true, EnableSpecDecode: true, SpecTokens: 5, ACLGraphMode: "FULL_DECODE_ONLY"},
				},
				TargetTTFTMS:       200,
				TargetTPOTMS:       12,
				TTFTAvgMS:          142.0,
				TTFTP90MS:          175.0,
				TTFTP99MS:          196.0,
				TPOTAvgMS:          9.2,
				TPOTP90MS:          10.8,
				TPOTP99MS:          11.7,
				ThroughputPerNPUTPS:   380,
				TotalThroughputTPS: 3040,
				HBMPeakGB:          84.0,
				StabilityHours:     48,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
				OwnerFDE:           "张伟",
				Summary:            "单机 8 卡最简交付形态，无需 PD 路由与 RDMA 跨机传输，开启 Engram CPU Offload 与 DP 共享内存。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"colocated_image":       "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"colocated_weight_uri":  "obs://ascend-model-hub/deepseek/DeepSeek-V4.1-Flash-1214/",
						"colocated_docker_args": "docker run -itd --name dsv41_colocated -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} --net=host --shm-size={{SHM_SIZE}} -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v {{WEIGHT_DIR}}:{{WEIGHT_DIR}} quay.io/ascend/vllm-ascend:v0.35.0rc1-a5 bash",
						"host_requirements": map[string]any{
							"npu_driver_hdk":     "Ascend HDK 25.6.RC3.1 (Driver 25.6.RC3.1 / Firmware 7.7.0.3)",
							"npu_driver_hdk_uri": "obs://ascend-releases/hdk/25.6.RC3.1/Ascend-hdk-950-driver_firmware.tar.gz",
						},
						"manual_doc_url": "https://docs.vllm.ai/projects/ascend/en/latest/tutorials/models/DeepSeek-V4.1-Flash.html",
						"deploy_config": strings.Join([]string{
							"VLLM_USE_V2_MODEL_RUNNER=1",
							"HCCL_OP_EXPANSION_MODE=CCU_SCHED",
							"HCCL_BUFFSIZE=1600",
							"HCCL_CONNECT_TIMEOUT=1200",
							"HCCL_EXEC_TIMEOUT=3600",
							"VLLM_EXECUTE_MODEL_TIMEOUT_SECONDS=3000",
							"OMP_PROC_BIND=false",
							"OMP_NUM_THREADS=10",
							"PYTORCH_NPU_ALLOC_CONF=expandable_segments:True",
						}, "\n"),
					},
				}),
			}, c950PR, "node", "UB 800GB/s", "无", 1024),
			delivFn: seedColocatedDeliverables,
		},

		// #4 DeepSeek-V4-Pro · 950DT 2N16C · PD-Disaggregated PCP8 (Published, Prod, Custom Proxy)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-DSV4PRO-950DT-2N16C-PD-004",
				Title:              "DeepSeek-V4-Pro · 950DT 双机16卡 1P1D (PCP8) 超长文基线",
				ModelID:            mDSV4Pro.ID,
				ModelCode:          mDSV4Pro.Code,
				ModelVariant:       "Official 0813 (MXFP8+MXFP4)",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				NodeCount:          2,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "1M超长上下文 / 高难推理",
				InputLenAvg:        32768,
				InputLenP95:        131072,
				OutputLenAvg:       2048,
				OutputLenP95:       4096,
				Concurrency:        32,
				QPS:                1.9,
				PrefixCacheHitRatio: 0.30,
				DeployMode:         "PD-Disaggregated",
				TopologySummary:    "1P1D (P: TP1/DP2/PCP8 + D: TP1/DP8/EP8)",
				Quantization:       "MXFP8",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "MooncakeConnectorV2",
				ParallelConfig: model.ParallelConfig{
					Prefill: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 2, EP: 8, PCP: 8, PP: 1, MaxNumSeqs: 16, MaxNumBatchedTokens: 16384, MaxModelLen: 1048576, GPUMemoryUtilization: 0.90},
					Decode:  &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 1024, MaxModelLen: 1048576, GPUMemoryUtilization: 0.92, EnableSpecDecode: true, SpecTokens: 5, ACLGraphMode: "FULL_DECODE_ONLY"},
				},
				TargetTTFTMS:       450,
				TargetTPOTMS:       22,
				TTFTAvgMS:          318.0,
				TTFTP90MS:          385.0,
				TTFTP99MS:          440.0,
				TPOTAvgMS:          15.2,
				TPOTP90MS:          18.4,
				TPOTP99MS:          21.1,
				ThroughputPerNPUTPS:   115,
				TotalThroughputTPS: 1840,
				HBMPeakGB:          112.0,
				StabilityHours:     48,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813/",
				OwnerFDE:           "王强",
				Summary:            "基于官方文档 DeepSeek-V4-Pro 950DT 方案，Prefill 启用 PCP=8 切分超长上下文，使用客户侧 MindIE Motor 作为生产级自定义 Proxy。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"proxy_mode":              "custom",
						"proxy_orchestration_api": "POST /v1/chat/completions (MindIE Motor -> P: :7100, D: :7200)",
						"prefill_image":           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"decode_image":            "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"prefill_weight_uri":      "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813/",
						"decode_weight_uri":       "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813/",
						"prefill_docker_args":     "docker run -itd --net=host --shm-size=512g -v /usr/local/Ascend/driver:/usr/local/Ascend/driver",
						"decode_docker_args":      "docker run -itd --net=host --shm-size=512g -v /usr/local/Ascend/driver:/usr/local/Ascend/driver",
						"risk_notes":              "若宿主机 Glibc 高于容器内版本导致 UB 挂载报错，请在 docker run 增加 -e ASCEND_UB_DRV_MOUNT=False。",
					},
				}),
			}, c950DT, "superpod", "UB 800GB/s", "UB SuperPoD", 2048),
			delivFn: seedDSV4ProPDDeliverables,
		},

		// #5 DeepSeek-V4-Pro · 950DT 1N8C · Colocated W4A8C8 (Published, Lab)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-DSV4PRO-950DT-1N8C-COL-005",
				Title:              "DeepSeek-V4-Pro · 950DT 单机8卡 W4A8C8 紧凑部署基线",
				ModelID:            mDSV4Pro.ID,
				ModelCode:          mDSV4Pro.Code,
				ModelVariant:       "Ascend W4A4C8 (0813)",
				Version:            "v1.0",
				Maturity:           "Verified-Lab",
				PublishStatus:      "published",
				NodeCount:          1,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "单机极限压缩 / 代码推理",
				InputLenAvg:        8192,
				InputLenP95:        16384,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        16,
				QPS:                1.1,
				DeployMode:         "Colocated",
				TopologySummary:    "PD混合 (TP8/DP1/EP8)",
				Quantization:       "W4A8C8",
				KVCacheDtype:       "int8",
				KVTransferProtocol: "None",
				ParallelConfig: model.ParallelConfig{
					Colocated: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 8, DP: 1, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 4096, MaxModelLen: 131072, GPUMemoryUtilization: 0.92},
				},
				TargetTTFTMS:       350,
				TargetTPOTMS:       25,
				TTFTAvgMS:          260.0,
				TTFTP90MS:          312.0,
				TTFTP99MS:          348.0,
				TPOTAvgMS:          18.0,
				TPOTP90MS:          21.5,
				TPOTP99MS:          24.0,
				ThroughputPerNPUTPS:   98,
				TotalThroughputTPS: 784,
				HBMPeakGB:          118.0,
				StabilityHours:     24,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/deepseek/DeepSeek-V4-Pro-0813-w4a4c8/",
				OwnerFDE:           "王强",
				Summary:            "使用 msModelSlim 本地量化的 W4A4C8 权重在单机 8 卡 950DT（1TB 总显存）运行，实验室已完成功能和时延验证。",
			}, c950DT, "superpod", "UB 800GB/s", "无", 1024),
			delivFn: seedColocatedDeliverables,
		},

		// #6 GLM-5.3-Flash · 950PR 2N16C · PD-Disaggregated PCP8 + MTP (Published, Prod)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-GLM53F-950PR-2N16C-PD-006",
				Title:              "GLM-5.3-Flash · 950PR 双机16卡 1P1D (PCP8+MTP) 基线",
				ModelID:            mGLM53.ID,
				ModelCode:          mGLM53.Code,
				ModelVariant:       "GLM-5.3-Flash-w8a8-mxfp8",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				NodeCount:          2,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.34.0-a5",
				CANNVersion:        "CANN 9.3.0",
				MultimodalEnabled:  true,
				ScenarioTag:        "多模态 Coding / Agentic",
				InputLenAvg:        16384,
				InputLenP95:        32768,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        64,
				QPS:                5.8,
				PrefixCacheHitRatio: 0.40,
				DeployMode:         "PD-Disaggregated",
				TopologySummary:    "1P1D (P: TP1/DP1/PCP8 + D: TP1/DP8/EP8)",
				Quantization:       "MXFP8",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "MooncakeConnectorV2",
				ParallelConfig: model.ParallelConfig{
					Prefill: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 1, EP: 8, PCP: 8, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 8192, MaxModelLen: 262144, GPUMemoryUtilization: 0.90},
					Decode:  &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 64, MaxNumBatchedTokens: 1024, MaxModelLen: 262144, GPUMemoryUtilization: 0.92, EnableSpecDecode: true, SpecTokens: 3, ACLGraphMode: "FULL_DECODE_ONLY"},
				},
				TargetTTFTMS:       180,
				TargetTPOTMS:       12,
				TTFTAvgMS:          122.0,
				TTFTP90MS:          148.0,
				TTFTP99MS:          172.0,
				TPOTAvgMS:          8.2,
				TPOTP90MS:          9.6,
				TPOTP99MS:          11.2,
				ThroughputPerNPUTPS:   290,
				TotalThroughputTPS: 4640,
				HBMPeakGB:          78.0,
				StabilityHours:     72,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/glm/GLM-5.3-Flash-w8a8-mxfp8/",
				OwnerFDE:           "赵敏",
				Summary:            "基于官方文档 GLM5.3-Flash 950PR 配置，Prefill 使用 TP1/PCP8 分片 KDA 线性注意力状态，Decode 开启 MTP 投机解码。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"proxy_mode":          "bundled",
						"prefill_image":       "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"decode_image":        "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"proxy_image":         "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
						"prefill_weight_uri":  "obs://ascend-model-hub/glm/GLM-5.3-Flash-w8a8-mxfp8/",
						"decode_weight_uri":   "obs://ascend-model-hub/glm/GLM-5.3-Flash-w8a8-mxfp8/",
						"prefill_docker_args": "docker run -itd --net=host --shm-size=512g -v /usr/local/Ascend/driver:/usr/local/Ascend/driver",
						"decode_docker_args":  "docker run -itd --net=host --shm-size=512g -v /usr/local/Ascend/driver:/usr/local/Ascend/driver",
						"risk_notes":          "KDA 注意力头数必须能被 TP*PCP 整除；注意保持权重目录名大小写与仓库一致。",
					},
				}),
			}, c950PR, "node", "UB 800GB/s", "RoCE v2 400G", 1024),
			delivFn: seedGLM53PDDeliverables,
		},

		// #7 GLM-5.3-Flash · 950DT 1N8C · Colocated (Unpublished, POC)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-GLM53F-950DT-1N8C-COL-007",
				Title:              "GLM-5.3-Flash · 950DT 单机8卡 PD混合内部验证基线",
				ModelID:            mGLM53.ID,
				ModelCode:          mGLM53.Code,
				ModelVariant:       "GLM-5.3-Flash-w8a8-mxfp8",
				Version:            "v0.9",
				Maturity:           "Verified-Lab",
				PublishStatus:      "unpublished",
				NodeCount:          1,
				NPUsPerNode:        8,
				EngineName:         "vLLM",
				EngineVersion:      "v0.35.0rc1-a5",
				CANNVersion:        "CANN 9.3.0",
				MultimodalEnabled:  true,
				ScenarioTag:        "多模态内部POC",
				InputLenAvg:        8192,
				InputLenP95:        16384,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        32,
				QPS:                2.9,
				DeployMode:         "Colocated",
				TopologySummary:    "PD混合 (TP1/DP8/EP8)",
				Quantization:       "MXFP8",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "None",
				ParallelConfig: model.ParallelConfig{
					Colocated: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 4096, MaxModelLen: 131072, GPUMemoryUtilization: 0.90},
				},
				TargetTTFTMS:       220,
				TargetTPOTMS:       14,
				TTFTAvgMS:          162.0,
				TTFTP90MS:          192.0,
				TTFTP99MS:          218.0,
				TPOTAvgMS:          10.1,
				TPOTP90MS:          11.8,
				TPOTP99MS:          13.5,
				ThroughputPerNPUTPS:   265,
				TotalThroughputTPS: 2120,
				HBMPeakGB:          98.0,
				StabilityHours:     24,
				ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
				WeightURI:          "obs://ascend-model-hub/glm/GLM-5.3-Flash-w8a8-mxfp8/",
				OwnerFDE:           "赵敏",
				Summary:            "未发布内部 POC 基线，用于验证“包含未发布基线”筛选与寻优开关。",
			}, c950DT, "superpod", "UB 800GB/s", "无", 1024),
			delivFn: seedColocatedDeliverables,
		},

		// #8 Hy4.1-Flash · 950DT 2N16C · PD-Memcache 4P8D Heterogeneous Weights (Published, Prod)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-HY41F-950DT-2N16C-PD-008",
				Title:              "Hy4.1-Flash · 950DT 4P8D 异构权重+DFly5 商用基线",
				ModelID:            mHY41.ID,
				ModelCode:          mHY41.Code,
				ModelVariant:       "P: W4A4 / D: W4A8 + DFly5",
				Version:            "v1.0",
				Maturity:           "Verified-Prod",
				PublishStatus:      "published",
				ReuseScope:         "customer_specific",
				CustomerName:       "腾讯",
				NodeCount:          2,
				NPUsPerNode:        8,
				NVMeSSDRequired:    false,
				EngineName:         "vLLM",
				EngineVersion:      "hy4.1-flash-a5",
				CANNVersion:        "CANN 9.3.0",
				MultimodalEnabled:  true,
				ScenarioTag:        "异构 P/D 权重 / 低时延多模态",
				InputLenAvg:        16384,
				InputLenP95:        32768,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        48,
				QPS:                6.1,
				PrefixCacheHitRatio: 0.55,
				DeployMode:         "PD-Memcache",
				TopologySummary:    "4P8D (P: TP1/DP4/EP + D: TP1/DP8/EP + DFly5)",
				Quantization:       "W4A8",
				KVCacheDtype:       "fp8",
				KVTransferProtocol: "MultiConnector (MooncakeConnectorV2 + AscendStoreConnector)",
				ParallelConfig: model.ParallelConfig{
					Prefill: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 4, EP: 4, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 8192, MaxModelLen: 1048576, GPUMemoryUtilization: 0.90, EngramCPUOffload: true},
					Decode:  &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 1, DP: 8, EP: 8, PCP: 1, PP: 1, MaxNumSeqs: 64, MaxNumBatchedTokens: 1024, MaxModelLen: 1048576, GPUMemoryUtilization: 0.92, EngramCPUOffload: true, EnableSpecDecode: true, SpecTokens: 5, ACLGraphMode: "FULL_DECODE_ONLY"},
				},
				TargetTTFTMS:       160,
				TargetTPOTMS:       11,
				TTFTAvgMS:          110.0,
				TTFTP90MS:          134.0,
				TTFTP99MS:          156.0,
				TPOTAvgMS:          7.5,
				TPOTP90MS:          8.9,
				TPOTP99MS:          10.2,
				ThroughputPerNPUTPS:   310,
				TotalThroughputTPS: 4960,
				HBMPeakGB:          82.0,
				StabilityHours:     48,
				ImageURI:           "quay.io/ascend/vllm-ascend:hy4.1-flash-a5",
				WeightURI:          "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a8-int8-engram/",
				OwnerFDE:           "林涛",
				Summary:            "基于官方文档 HY4.1-Flash 950DT 方案，典型 P/D 异构权重交付：Prefill 用 W4A4+BF16 Engram，Decode 用 W4A8+INT8(g16) Engram 并启用 DFly 5-token 投机解码。",
				ProfileJSON: mustJSON(map[string]any{
					"practice": map[string]any{
						"proxy_mode":              "custom",
						"proxy_orchestration_api": "POST /v1/chat/completions (MindIE Motor 4P8D 路由)",
						"prefill_image":           "quay.io/ascend/vllm-ascend:hy4.1-flash-a5",
						"decode_image":            "quay.io/ascend/vllm-ascend:hy4.1-flash-a5",
						"prefill_weight_uri":      "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a4-bf16-engram/",
						"decode_weight_uri":       "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a8-int8-engram/",
						"prefill_docker_args":     "docker run -itd --net=host --shm-size=512g -e ASCEND_LOCAL_COMM_RES={\"version\":\"1.3\"}",
						"decode_docker_args":      "docker run -itd --net=host --shm-size=512g -e ASCEND_LOCAL_COMM_RES={\"version\":\"1.3\"}",
						"risk_notes":              "需 HIXL 9.1.0+ 支持 UB 端点自动发现；Prefill 严禁开启 DFly 投机解码。",
						"restricted_items":        []string{"image", "weight"},
						"replacement_guide":       "该基线使用腾讯内部定制 DFly5 镜像与异构权重，跨客户交付请替换为官方 vllm-ascend 通用镜像及模型档案库标准 W4A8 权重",
					},
				}),
			}, c950DT, "superpod", "UB 800GB/s", "UB SuperPoD", 2048),
			delivFn: seedHY41PDDeliverables,
		},

		// #9 Hy4.1-Flash · 950PR 1N8C · Colocated Draft (Unpublished, Tuning)
		{
			bl: mkBL(model.ScenarioBaseline{
				Code:               "BL-HY41F-950PR-1N8C-TUN-009",
				Title:              "Hy4.1-Flash · 950PR 单机8卡 MindIE 调优草稿",
				ModelID:            mHY41.ID,
				ModelCode:          mHY41.Code,
				ModelVariant:       "Hy4.1-Flash W4A8 + DFly5 (Decode)",
				Version:            "v0.1",
				Maturity:           "Draft",
				PublishStatus:      "unpublished",
				NodeCount:          1,
				NPUsPerNode:        8,
				EngineName:         "MindIE",
				EngineVersion:      "2.1.RC1",
				CANNVersion:        "CANN 9.3.0",
				ScenarioTag:        "框架适配调优中",
				InputLenAvg:        4096,
				InputLenP95:        8192,
				OutputLenAvg:       1024,
				OutputLenP95:       2048,
				Concurrency:        32,
				QPS:                1.8,
				DeployMode:         "Colocated",
				TopologySummary:    "PD混合 (TP8/DP1)",
				Quantization:       "W8A8",
				KVCacheDtype:       "int8",
				KVTransferProtocol: "None",
				ParallelConfig: model.ParallelConfig{
					Colocated: &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 8, DP: 1, EP: 1, PCP: 1, PP: 1, MaxNumSeqs: 32, MaxNumBatchedTokens: 4096, MaxModelLen: 65536, GPUMemoryUtilization: 0.90},
				},
				TargetTTFTMS:       200,
				TargetTPOTMS:       15,
				TTFTAvgMS:          210.0,
				TTFTP90MS:          245.0,
				TTFTP99MS:          280.0,
				TPOTAvgMS:          14.8,
				TPOTP90MS:          17.2,
				TPOTP99MS:          19.5,
				ThroughputPerNPUTPS:   145,
				TotalThroughputTPS: 1160,
				HBMPeakGB:          89.0,
				StabilityHours:     0,
				ImageURI:           "swr.cn-south-1.myhuaweicloud.com/ascendhub/mindie:2.1.RC1-950",
				WeightURI:          "obs://ascend-model-hub/hunyuan/Hy4.1-Flash-w4a8-int8-engram/",
				OwnerFDE:           "林涛",
				Summary:            "调优中草稿（不可发布），用于验证成熟度=调优中禁止发布约束及统计面板细分。",
			}, c950PR, "node", "UB 800GB/s", "无", 1024),
			delivFn: seedColocatedDeliverables,
		},
	}

	for _, item := range baselines {
		b := item.bl
		id, err := repo.CreateBaseline(&b)
		if err != nil {
			return err
		}
		if item.delivFn != nil {
			item.delivFn(repo, id, b)
		}
		for _, vr := range item.valRuns {
			v := vr
			v.BaselineID = id
			_, _ = repo.CreateValidationRun(&v)
		}
	}

	log.Printf("[INFO] Seeded 2 Ascend 950 devices, 4 real models, and %d scenario baselines.", len(baselines))
	return nil
}

func seedDSV41PDDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	items := []model.Deliverable{
		{
			BaselineID: blID, Category: "env_config", Title: "00. 环境预检与 950 算子补丁", Filename: "00_preflight_and_patch.sh", Format: "bash", SortOrder: 5,
			Description: "校验 NPU 可见性、fastokens 版本及 36-Cube-Core 补丁依赖。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
npu-smi info
vllm --version
python3 -c "import fastokens; print('[INFO] fastokens:', fastokens.__version__)" || pip install -q "fastokens>=0.3.6"
echo "[INFO] Verified Ascend 950PR preflight for ` + b.Code + `"
`,
		},
		{
			BaselineID: blID, Category: "env_config", Title: "01. 集群网络与 HCCL/Mooncake 环境变量", Filename: "01_cluster_env.sh", Format: "bash", SortOrder: 10,
			Description: "统一定义节点 IP、RDMA 网卡、可见卡号、共享内存与超时参数。",
			Content: `#!/usr/bin/env bash
export PREFILL_HOST_IP="{{PREFILL_HOST_IP}}"
export DECODE_HOST_IP="{{DECODE_HOST_IP}}"
export PROXY_HOST_IP="{{PROXY_HOST_IP}}"
export NIC_NAME="{{NIC_NAME}}"
export WEIGHT_DIR="{{WEIGHT_DIR}}"
export ASCEND_RT_VISIBLE_DEVICES="{{VISIBLE_DEVICES}}"
export SHM_SIZE="{{SHM_SIZE}}"
export VLLM_USE_V2_MODEL_RUNNER=1
export VLLM_USE_FASTOKENS=1
export HCCL_IF_IP="${PREFILL_HOST_IP}"
export GLOO_SOCKET_IFNAME="${NIC_NAME}"
export TP_SOCKET_IFNAME="${NIC_NAME}"
export HCCL_SOCKET_IFNAME="${NIC_NAME}"
export HCCL_OP_EXPANSION_MODE=CCU_SCHED
export HCCL_BUFFSIZE=1600
export HCCL_CONNECT_TIMEOUT=1200
export HCCL_EXEC_TIMEOUT=3600
export VLLM_EXECUTE_MODEL_TIMEOUT_SECONDS=3000
export PYTORCH_NPU_ALLOC_CONF="expandable_segments:True"
export ASCEND_LOCAL_COMM_RES='{"version":"1.3"}'
`,
		},
		{
			BaselineID: blID, Category: "startup_prefill", Title: "02. Prefill 节点启动脚本 (DP8/TP1/EP8)", Filename: "02_start_prefill.sh", Format: "bash", SortOrder: 20,
			Description: "Prefill 角色启动脚本，含 docker run 参数参考与 EPLB/Mooncake 配置。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"

# docker run --rm -it --name dsv41_prefill --net=host --shm-size={{SHM_SIZE}} \
#   -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} \
#   -v /usr/local/Ascend/driver:/usr/local/Ascend/driver \
#   -v "${WEIGHT_DIR}:${WEIGHT_DIR}" {{PREFILL_IMAGE_URI}} bash

export VLLM_HOST_IP="{{PREFILL_HOST_IP}}"
python3 launch_online_dp.py \
  --dp-size 8 --tp-size 1 --dp-size-local 8 --dp-rank-start 0 \
  --dp-address "{{PREFILL_HOST_IP}}" --dp-rpc-port {{DP_RPC_PORT}} \
  --vllm-start-port {{SERVICE_PORT}} --script run_prefill_worker.sh
`,
		},
		{
			BaselineID: blID, Category: "startup_prefill", Title: "launch_online_dp.py (DP 启动器)", Filename: "launch_online_dp.py", Format: "python", SortOrder: 22,
			Description: "vLLM Ascend 官方多 Rank DP 启动器脚本，配合 02/03 启动脚本使用。",
			Content: `#!/usr/bin/env python3
"""Minimal DP rank launcher matching vLLM Ascend DeepSeek-V4.1-Flash tutorial."""
import argparse, subprocess

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--dp-size", type=int, default=8)
    p.add_argument("--tp-size", type=int, default=1)
    p.add_argument("--pcp-size", type=int, default=1)
    p.add_argument("--dp-size-local", type=int, default=8)
    p.add_argument("--dp-rank-start", type=int, default=0)
    p.add_argument("--dp-address", required=True)
    p.add_argument("--dp-rpc-port", type=int, default=13355)
    p.add_argument("--vllm-start-port", type=int, default=8000)
    p.add_argument("--script", required=True)
    args = p.parse_args()
    procs = []
    for i in range(args.dp_size_local):
        rank = args.dp_rank_start + i
        port = args.vllm_start_port + i
        cmd = ["bash", args.script, str(i), str(port), str(args.dp_size), str(rank), args.dp_address, str(args.dp_rpc_port), str(args.tp_size), str(args.pcp_size), "1"]
        print("[LAUNCH]", " ".join(cmd))
        procs.append(subprocess.Popen(cmd))
    for pr in procs:
        pr.wait()

if __name__ == "__main__":
    main()
`,
		},
		{
			BaselineID: blID, Category: "startup_decode", Title: "03. Decode 节点启动脚本 (DP8/TP1/EP8 + DSpark)", Filename: "03_start_decode.sh", Format: "bash", SortOrder: 30,
			Description: "Decode 角色启动脚本，开启 DSpark 投机解码与 FULL_DECODE_ONLY ACLGraph。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"

# docker run --rm -it --name dsv41_decode --net=host --shm-size={{SHM_SIZE}} \
#   -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} \
#   -v /usr/local/Ascend/driver:/usr/local/Ascend/driver \
#   -v "${WEIGHT_DIR}:${WEIGHT_DIR}" {{DECODE_IMAGE_URI}} bash

export VLLM_HOST_IP="{{DECODE_HOST_IP}}"
vllm serve "{{DECODE_WEIGHT_DIR}}" \
  --served-model-name "deepseek-v4.1-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --data-parallel-size 8 --tensor-parallel-size 1 \
  --data-parallel-address "{{DECODE_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --max-model-len {{MAX_MODEL_LEN}} --max-num-seqs 86 --max-num-batched-tokens 1024 \
  --kv-cache-dtype fp8 \
  --engram-config '{"cpu_offload":true,"dp_shared_memory":true}' \
  --compilation-config '{"cudagraph_mode":"FULL_DECODE_ONLY"}' \
  --speculative-config '{"method":"dspark","num_speculative_tokens":5}' \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2","kv_role":"kv_consumer","kv_port":27010}'
`,
		},
		{
			BaselineID: blID, Category: "proxy_router", Title: "04. PD Proxy 路由启动脚本", Filename: "04_start_proxy.sh", Format: "bash", SortOrder: 40,
			Description: "交付件自带 PD 负载均衡 Proxy 启动脚本（监听 {{PROXY_PORT}}）。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
python3 /vllm-workspace/vllm-ascend/examples/disaggregated_prefill_v1/load_balance_proxy_server_example.py \
  --host 0.0.0.0 --port {{PROXY_PORT}} \
  --prefiller-hosts "{{PREFILL_HOST_IP}}" --prefiller-ports {{SERVICE_PORT}} \
  --decoder-hosts "{{DECODE_HOST_IP}}" --decoder-ports {{SERVICE_PORT}}
`,
		},
		{
			BaselineID: blID, Category: "smoke_test", Title: "05. 功能烟测脚本", Filename: "05_smoke_test.sh", Format: "bash", SortOrder: 50,
			Description: "向 Proxy 发送单条对话请求验证服务可用性。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
curl -sS "http://{{PROXY_HOST_IP}}:{{PROXY_PORT}}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"Hello Ascend 950PR"}],"max_tokens":64}'
echo ""
`,
		},
	}
	for i := range items {
		_, _ = repo.CreateDeliverable(&items[i])
	}
}

func seedDSV41MemcacheDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	seedDSV41PDDeliverables(repo, blID, b)
	mcItems := []model.Deliverable{
		{
			BaselineID: blID, Category: "kv_pool", Title: "meta.conf (Memcache MetaService)", Filename: "meta.conf", Format: "ini", SortOrder: 15,
			Description: "Memcache MetaService 配置文件，需先于 Prefill/Decode 启动。",
			Content: `ock.mmc.meta_service_url = tcp://{{META_SERVICE_IP}}:5000
ock.mmc.meta_service.config_store_url = tcp://{{META_SERVICE_IP}}:6000
ock.mmc.meta_service.metrics_url = http://{{META_SERVICE_IP}}:18000
ock.mmc.log_level = error
`,
		},
		{
			BaselineID: blID, Category: "kv_pool", Title: "mmc-local.conf (三级 KV 池化)", Filename: "mmc-local.conf", Format: "ini", SortOrder: 16,
			Description: "HBM+DRAM+SSD 三级池化配置；复用已有 SSD 务必保持 force_new_disk = false。",
			Content: `ock.mmc.meta_service_url = tcp://{{META_SERVICE_IP}}:5000
ock.mmc.local_service.config_store_url = tcp://{{META_SERVICE_IP}}:6000
ock.mmc.local_service.world_size = 256
ock.mmc.local_service.protocol = device_urma
ock.mmc.local_service.dram.size = 20GB
ock.mmc.local_service.max.dram.size = 128GB
ock.mmc.local_service.hbm.size = 0GB
ock.mmc.local_service.storage.enabled = true
ubsio.disk.path = {{DEDICATED_NVME_DEVICE}}
ubsio.mem.size_in_gb = 5
ubsio.standalone.device_count = 8
ubsio.standalone.force_new_disk = false
ock.mmc.log_level = error
`,
		},
		{
			BaselineID: blID, Category: "kv_pool", Title: "01b. 启动 MetaService", Filename: "01b_start_meta_service.sh", Format: "bash", SortOrder: 17,
			Description: "在新池启动前检查 NVMe 盘并常驻启动 MetaService。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
lsblk -o NAME,PATH,TYPE,SIZE,FSTYPE,MOUNTPOINTS "{{DEDICATED_NVME_DEVICE}}"
export MMC_META_CONFIG_PATH="$(dirname "$0")/meta.conf"
python3 -c 'from memcache_hybrid import MetaService; MetaService.main()'
`,
		},
	}
	for i := range mcItems {
		_, _ = repo.CreateDeliverable(&mcItems[i])
	}
}

func seedDSV4ProPDDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	items := []model.Deliverable{
		{
			BaselineID: blID, Category: "env_config", Title: "00. 环境与 Glibc 兼容性检查", Filename: "00_preflight_and_patch.sh", Format: "bash", SortOrder: 5,
			Content: `#!/usr/bin/env bash
set -euo pipefail
npu-smi info
# 如遇宿主机 Glibc 版本高于容器引发 UB 挂载报错，添加 -e ASCEND_UB_DRV_MOUNT=False
echo "[INFO] Preflight ready for ` + b.Code + `"
`,
		},
		{
			BaselineID: blID, Category: "startup_prefill", Title: "02. Prefill 节点启动脚本 (PCP8)", Filename: "02_start_prefill.sh", Format: "bash", SortOrder: 20,
			Content: `#!/usr/bin/env bash
set -euo pipefail
# docker run --rm -it --name dsv4pro_p --net=host --shm-size={{SHM_SIZE}} -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} {{PREFILL_IMAGE_URI}} bash
vllm serve "{{PREFILL_WEIGHT_DIR}}" \
  --served-model-name "deepseek-v4-pro" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --data-parallel-size 2 --data-parallel-size-local 1 \
  --data-parallel-address "{{PREFILL_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --tensor-parallel-size 1 --prefill-context-parallel-size 8 \
  --max-model-len {{MAX_MODEL_LEN}} --kv-cache-dtype fp8 \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2","kv_role":"kv_producer","kv_port":26010}'
`,
		},
		{
			BaselineID: blID, Category: "startup_decode", Title: "03. Decode 节点启动脚本 (DP8/EP8)", Filename: "03_start_decode.sh", Format: "bash", SortOrder: 30,
			Content: `#!/usr/bin/env bash
set -euo pipefail
vllm serve "{{DECODE_WEIGHT_DIR}}" \
  --served-model-name "deepseek-v4-pro" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --data-parallel-size 8 --tensor-parallel-size 1 \
  --data-parallel-address "{{DECODE_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --max-model-len {{MAX_MODEL_LEN}} --kv-cache-dtype fp8 \
  --compilation-config '{"cudagraph_mode":"FULL_DECODE_ONLY"}' \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2","kv_role":"kv_consumer","kv_port":27010}'
`,
		},
		{
			BaselineID: blID, Category: "smoke_test", Title: "05. Proxy Demo 验证脚本 (自定义 Proxy)", Filename: "05_smoke_test.sh", Format: "bash", SortOrder: 50,
			Description: "客户自定义 Proxy（MindIE Motor）模式下提供的端到端验证 Demo。",
			Content: `#!/usr/bin/env bash
set -euo pipefail
# 通过自定义 Proxy 编排接口验证 P/D 联通性
curl -sS "http://{{PROXY_HOST_IP}}:{{PROXY_PORT}}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-pro","messages":[{"role":"user","content":"验证 DeepSeek-V4-Pro 1P1D"}],"max_tokens":64}'
echo ""
`,
		},
	}
	for i := range items {
		_, _ = repo.CreateDeliverable(&items[i])
	}
}

func seedGLM53PDDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	items := []model.Deliverable{
		{
			BaselineID: blID, Category: "env_config", Title: "01. 集群环境变量配置", Filename: "01_cluster_env.sh", Format: "bash", SortOrder: 10,
			Content: `#!/usr/bin/env bash
export PREFILL_HOST_IP="{{PREFILL_HOST_IP}}"
export DECODE_HOST_IP="{{DECODE_HOST_IP}}"
export NIC_NAME="{{NIC_NAME}}"
export ASCEND_RT_VISIBLE_DEVICES="{{VISIBLE_DEVICES}}"
export SHM_SIZE="{{SHM_SIZE}}"
export VLLM_USE_V2_MODEL_RUNNER=1
export HCCL_SOCKET_IFNAME="${NIC_NAME}"
export GLOO_SOCKET_IFNAME="${NIC_NAME}"
`,
		},
		{
			BaselineID: blID, Category: "startup_prefill", Title: "02. Prefill 启动脚本 (TP1/PCP8)", Filename: "02_start_prefill.sh", Format: "bash", SortOrder: 20,
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"
vllm serve "{{PREFILL_WEIGHT_DIR}}" \
  --served-model-name "glm-5.3-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --tensor-parallel-size 1 --prefill-context-parallel-size 8 \
  --mamba-ssm-cache-dtype bfloat16 --kv-cache-dtype fp8 \
  --max-model-len {{MAX_MODEL_LEN}} \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2","kv_role":"kv_producer","kv_port":26010}'
`,
		},
		{
			BaselineID: blID, Category: "startup_decode", Title: "03. Decode 启动脚本 (DP8 + MTP)", Filename: "03_start_decode.sh", Format: "bash", SortOrder: 30,
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"
vllm serve "{{DECODE_WEIGHT_DIR}}" \
  --served-model-name "glm-5.3-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --data-parallel-size 8 --tensor-parallel-size 1 \
  --data-parallel-address "{{DECODE_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --kv-cache-dtype fp8 --max-model-len {{MAX_MODEL_LEN}} \
  --speculative-config '{"method":"mtp","num_speculative_tokens":3}' \
  --compilation-config '{"cudagraph_mode":"FULL_DECODE_ONLY"}' \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2","kv_role":"kv_consumer","kv_port":27010}'
`,
		},
		{
			BaselineID: blID, Category: "proxy_router", Title: "04. PD Proxy 路由启动脚本", Filename: "04_start_proxy.sh", Format: "bash", SortOrder: 40,
			Content: `#!/usr/bin/env bash
set -euo pipefail
python3 /vllm-workspace/vllm-ascend/examples/disaggregated_prefill_v1/load_balance_proxy_server_example.py \
  --host 0.0.0.0 --port {{PROXY_PORT}} \
  --prefiller-hosts "{{PREFILL_HOST_IP}}" --prefiller-ports {{SERVICE_PORT}} \
  --decoder-hosts "{{DECODE_HOST_IP}}" --decoder-ports {{SERVICE_PORT}}
`,
		},
	}
	for i := range items {
		_, _ = repo.CreateDeliverable(&items[i])
	}
}

func seedHY41PDDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	items := []model.Deliverable{
		{
			BaselineID: blID, Category: "env_config", Title: "01. HIXL 与 UB 环境变量", Filename: "01_cluster_env.sh", Format: "bash", SortOrder: 10,
			Content: `#!/usr/bin/env bash
export PREFILL_HOST_IP="{{PREFILL_HOST_IP}}"
export DECODE_HOST_IP="{{DECODE_HOST_IP}}"
export ASCEND_RT_VISIBLE_DEVICES="{{VISIBLE_DEVICES}}"
export SHM_SIZE="{{SHM_SIZE}}"
export ASCEND_LOCAL_COMM_RES='{"version":"1.3"}'
export VLLM_USE_V2_MODEL_RUNNER=1
`,
		},
		{
			BaselineID: blID, Category: "kv_pool", Title: "meta.conf (Memcache MetaService)", Filename: "meta.conf", Format: "ini", SortOrder: 15,
			Content: `ock.mmc.meta_service_url = tcp://{{META_SERVICE_IP}}:50381
ock.mmc.meta_service.config_store_url = tcp://{{META_SERVICE_IP}}:50382
ock.mmc.meta_service.metrics_url = http://{{META_SERVICE_IP}}:50383
ock.mmc.log_level = info
`,
		},
		{
			BaselineID: blID, Category: "kv_pool", Title: "mmc-local.conf (DRAM 池化)", Filename: "mmc-local.conf", Format: "ini", SortOrder: 16,
			Content: `ock.mmc.meta_service_url = tcp://{{META_SERVICE_IP}}:50381
ock.mmc.local_service.config_store_url = tcp://{{META_SERVICE_IP}}:50382
ock.mmc.local_service.protocol = device_urma
ock.mmc.local_service.world_size = 64
ock.mmc.local_service.dram.size = 32GB
ock.mmc.local_service.max.dram.size = 512GB
ock.mmc.local_service.storage.enabled = false
`,
		},
		{
			BaselineID: blID, Category: "startup_prefill", Title: "02. Prefill 启动脚本 (W4A4 + DP4)", Filename: "02_start_prefill.sh", Format: "bash", SortOrder: 20,
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"
# 异构权重：Prefill 挂载 W4A4 + BF16 Engram 权重
vllm serve "{{PREFILL_WEIGHT_DIR}}" \
  --served-model-name "hy4.1-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --quantization ascend --dtype bfloat16 --kv-cache-dtype fp8 \
  --data-parallel-size 4 --tensor-parallel-size 1 \
  --data-parallel-address "{{PREFILL_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --engram-config '{"cpu_offload":true,"dp_shared_memory":true}' \
  --max-model-len {{MAX_MODEL_LEN}}
`,
		},
		{
			BaselineID: blID, Category: "startup_decode", Title: "03. Decode 启动脚本 (W4A8 + DP8 + DFly5)", Filename: "03_start_decode.sh", Format: "bash", SortOrder: 30,
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"
# 异构权重：Decode 挂载 W4A8 + INT8(g16) Engram + DFly 5-token 草稿权重
vllm serve "{{DECODE_WEIGHT_DIR}}" \
  --served-model-name "hy4.1-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --quantization ascend --dtype bfloat16 --kv-cache-dtype fp8 \
  --data-parallel-size 8 --tensor-parallel-size 1 \
  --data-parallel-address "{{DECODE_HOST_IP}}" --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --engram-config '{"cpu_offload":true,"dp_shared_memory":true}' \
  --speculative-config '{"method":"dfly","num_speculative_tokens":5}' \
  --compilation-config '{"cudagraph_mode":"FULL_DECODE_ONLY"}' \
  --max-model-len {{MAX_MODEL_LEN}}
`,
		},
	}
	for i := range items {
		_, _ = repo.CreateDeliverable(&items[i])
	}
}

func seedColocatedDeliverables(repo *repository.Repository, blID int64, b model.ScenarioBaseline) {
	items := []model.Deliverable{
		{
			BaselineID: blID, Category: "env_config", Title: "01. 节点环境变量配置", Filename: "01_cluster_env.sh", Format: "bash", SortOrder: 10,
			Content: `#!/usr/bin/env bash
export PREFILL_HOST_IP="{{PREFILL_HOST_IP}}"
export NIC_NAME="{{NIC_NAME}}"
export WEIGHT_DIR="{{WEIGHT_DIR}}"
export ASCEND_RT_VISIBLE_DEVICES="{{VISIBLE_DEVICES}}"
export SHM_SIZE="{{SHM_SIZE}}"
export VLLM_USE_V2_MODEL_RUNNER=1
export PYTORCH_NPU_ALLOC_CONF="expandable_segments:True"
`,
		},
		{
			BaselineID: blID, Category: "startup_colocated", Title: "02. 推理服务启动脚本 (PD混合)", Filename: "02_start_service.sh", Format: "bash", SortOrder: 20,
			Content: `#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/01_cluster_env.sh"

# docker run --rm -it --name svc_colocated --net=host --shm-size={{SHM_SIZE}} \
#   -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} \
#   -v /usr/local/Ascend/driver:/usr/local/Ascend/driver \
#   -v "${WEIGHT_DIR}:${WEIGHT_DIR}" {{IMAGE_URI}} bash

vllm serve "${WEIGHT_DIR}" \
  --served-model-name "` + b.ModelCode + `" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --max-model-len {{MAX_MODEL_LEN}} \
  --kv-cache-dtype ` + b.KVCacheDtype + ` \
  --gpu-memory-utilization 0.90
`,
		},
	}
	for i := range items {
		_, _ = repo.CreateDeliverable(&items[i])
	}
}
