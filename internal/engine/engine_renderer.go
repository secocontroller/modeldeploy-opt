package engine

import (
	"fmt"
	"sort"
	"strings"

	"modbaselib/internal/model"
)

// EngineRenderer renders a role startup script from a semantic RecipeV2Role.
type EngineRenderer interface {
	RenderStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string
}

// RenderRoleStartScript dispatches rendering by role.Engine.Type.
// If ScriptOverride is set and no explicit renderer override is requested, callers can choose the script file.
func RenderRoleStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string {
	switch strings.ToLower(strings.TrimSpace(role.Engine.Type)) {
	case "sglang":
		return SGLangRenderer{}.RenderStartScript(roleKey, role, recipe)
	case "mindie":
		return MindIERenderer{}.RenderStartScript(roleKey, role, recipe)
	case "vllm":
		return VLLMRenderer{}.RenderStartScript(roleKey, role, recipe)
	default:
		return CustomRenderer{}.RenderStartScript(roleKey, role, recipe)
	}
}

func writeMergedEnvExports(sb *strings.Builder, globalEnv, roleEnv map[string]string) {
	merged := map[string]string{}
	for k, v := range globalEnv {
		merged[k] = v
	}
	for k, v := range roleEnv {
		merged[k] = v
	}
	if len(merged) == 0 {
		return
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(sb, "export %s=%q\n", k, merged[k])
	}
	sb.WriteByte('\n')
}

func recipeServedModelName(recipe *model.RecipeV2) string {
	if recipe != nil && strings.TrimSpace(recipe.Target.Model.ServedName) != "" {
		return strings.TrimSpace(recipe.Target.Model.ServedName)
	}
	if recipe != nil && strings.TrimSpace(recipe.Target.Model.Name) != "" {
		return strings.ToLower(strings.TrimSpace(recipe.Target.Model.Name))
	}
	return "model"
}

func recipeWeightDir(role model.RecipeV2Role) string {
	if role.Container.WeightRef != "" {
		return "${WEIGHT_DIR}"
	}
	return "${WEIGHT_DIR}"
}

func recipeHealthPort(role model.RecipeV2Role) string {
	if role.Healthcheck != nil && strings.TrimSpace(role.Healthcheck.Port) != "" {
		return strings.TrimSpace(role.Healthcheck.Port)
	}
	if role.Kind == "proxy" {
		return "${PROXY_PORT}"
	}
	return "${SERVICE_PORT}"
}

// VLLMRenderer translates semantic RecipeV2Role fields into a vLLM serve command.
type VLLMRenderer struct{}

func (VLLMRenderer) RenderStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string {
	var sb strings.Builder
	sb.WriteString("#!/usr/bin/env bash\nset -euo pipefail\n")
	sb.WriteString(fmt.Sprintf("# Rendered by AscendRecipe VLLMRenderer (role=%s, kind=%s)\n\n", roleKey, role.Kind))
	var gEnv map[string]string
	if recipe != nil {
		gEnv = recipe.Env
	}
	writeMergedEnvExports(&sb, gEnv, role.Env)

	entrypoint := strings.TrimSpace(role.Engine.Entrypoint)
	if entrypoint == "" {
		entrypoint = "vllm serve"
	}
	flags := []string{
		fmt.Sprintf("%q", recipeWeightDir(role)),
		fmt.Sprintf("--served-model-name %q", recipeServedModelName(recipe)),
		"--host 0.0.0.0",
		fmt.Sprintf("--port %s", recipeHealthPort(role)),
	}
	if p := role.Parallelism; p != nil {
		if p.TP > 0 {
			flags = append(flags, fmt.Sprintf("--tensor-parallel-size %d", p.TP))
		}
		if p.DP > 1 {
			flags = append(flags, fmt.Sprintf("--data-parallel-size %d", p.DP))
			flags = append(flags, fmt.Sprintf("--data-parallel-size-local %d", p.DP))
			if role.Placement.MasterHost != "" {
				flags = append(flags, fmt.Sprintf("--data-parallel-address %q", role.Placement.MasterHost))
			}
			if role.Placement.RPCPort != "" {
				flags = append(flags, fmt.Sprintf("--data-parallel-rpc-port %s", role.Placement.RPCPort))
			}
		}
		if p.PP > 1 {
			flags = append(flags, fmt.Sprintf("--pipeline-parallel-size %d", p.PP))
		}
		if p.EP > 1 {
			flags = append(flags, "--enable-expert-parallel")
		}
	}
	if s := role.Scheduler; s != nil {
		if s.MaxModelLen > 0 {
			flags = append(flags, fmt.Sprintf("--max-model-len %d", s.MaxModelLen))
		}
		if s.MaxNumSeqs > 0 {
			flags = append(flags, fmt.Sprintf("--max-num-seqs %d", s.MaxNumSeqs))
		}
		if s.MaxNumBatchedTokens > 0 {
			flags = append(flags, fmt.Sprintf("--max-num-batched-tokens %d", s.MaxNumBatchedTokens))
		}
		if s.GPUMemoryUtilization > 0 {
			flags = append(flags, fmt.Sprintf("--gpu-memory-utilization %.2f", s.GPUMemoryUtilization))
		}
	}
	if f := role.Features; f != nil {
		if f.Quantization != "" && !strings.EqualFold(f.Quantization, "BF16") && !strings.EqualFold(f.Quantization, "FP16") {
			flags = append(flags, fmt.Sprintf("--quantization %q", strings.ToLower(f.Quantization)))
		}
		if f.KVCacheDtype != "" {
			flags = append(flags, fmt.Sprintf("--kv-cache-dtype %q", strings.ToLower(f.KVCacheDtype)))
		}
		if f.EnablePrefixCache {
			flags = append(flags, "--enable-prefix-caching")
		}
		if f.ChunkedPrefill != nil && f.ChunkedPrefill.Enabled {
			flags = append(flags, "--enable-chunked-prefill")
			if f.ChunkedPrefill.Threshold > 0 {
				flags = append(flags, fmt.Sprintf("--long-prefill-token-threshold %d", f.ChunkedPrefill.Threshold))
			}
		}
		if f.SpeculativeDecode != nil && f.SpeculativeDecode.Enabled && f.SpeculativeDecode.NumTokens > 0 {
			method := f.SpeculativeDecode.Method
			if method == "" {
				method = "mtp"
			}
			flags = append(flags, fmt.Sprintf("--speculative-config '{\"method\":\"%s\",\"num_speculative_tokens\":%d}'", method, f.SpeculativeDecode.NumTokens))
		}
	}
	for _, a := range role.Engine.Args {
		flags = append(flags, quoteShellArgIfNeeded(a))
	}
	sb.WriteString(entrypoint)
	for _, fl := range flags {
		sb.WriteString(" \\\n  ")
		sb.WriteString(fl)
	}
	sb.WriteByte('\n')
	return sb.String()
}

// SGLangRenderer translates semantic RecipeV2Role fields into a sglang.launch_server command.
type SGLangRenderer struct{}

func (SGLangRenderer) RenderStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string {
	var sb strings.Builder
	sb.WriteString("#!/usr/bin/env bash\nset -euo pipefail\n")
	sb.WriteString(fmt.Sprintf("# Rendered by AscendRecipe SGLangRenderer (role=%s, kind=%s)\n\n", roleKey, role.Kind))
	var gEnv map[string]string
	if recipe != nil {
		gEnv = recipe.Env
	}
	writeMergedEnvExports(&sb, gEnv, role.Env)

	entrypoint := strings.TrimSpace(role.Engine.Entrypoint)
	if entrypoint == "" {
		entrypoint = "python3 -m sglang.launch_server"
	}
	flags := []string{
		fmt.Sprintf("--model-path %q", recipeWeightDir(role)),
		fmt.Sprintf("--served-model-name %q", recipeServedModelName(recipe)),
		"--host 0.0.0.0",
		fmt.Sprintf("--port %s", recipeHealthPort(role)),
	}
	if p := role.Parallelism; p != nil {
		if p.TP > 0 {
			flags = append(flags, fmt.Sprintf("--tp-size %d", p.TP))
		}
		if p.DP > 1 {
			flags = append(flags, fmt.Sprintf("--dp-size %d", p.DP))
		}
		if p.EP > 1 {
			flags = append(flags, fmt.Sprintf("--ep-size %d", p.EP))
		}
	}
	if s := role.Scheduler; s != nil {
		if s.MaxModelLen > 0 {
			flags = append(flags, fmt.Sprintf("--context-length %d", s.MaxModelLen))
		}
		if s.MaxNumSeqs > 0 {
			flags = append(flags, fmt.Sprintf("--max-running-requests %d", s.MaxNumSeqs))
		}
		if s.GPUMemoryUtilization > 0 {
			flags = append(flags, fmt.Sprintf("--mem-fraction-static %.2f", s.GPUMemoryUtilization))
		}
	}
	if f := role.Features; f != nil {
		if f.Quantization != "" && !strings.EqualFold(f.Quantization, "BF16") && !strings.EqualFold(f.Quantization, "FP16") {
			flags = append(flags, fmt.Sprintf("--quantization %q", strings.ToLower(f.Quantization)))
		}
		if f.EnablePrefixCache {
			flags = append(flags, "--enable-radix-cache")
		} else {
			flags = append(flags, "--disable-radix-cache")
		}
	}
	for _, a := range role.Engine.Args {
		flags = append(flags, quoteShellArgIfNeeded(a))
	}
	sb.WriteString(entrypoint)
	for _, fl := range flags {
		sb.WriteString(" \\\n  ")
		sb.WriteString(fl)
	}
	sb.WriteByte('\n')
	return sb.String()
}

// MindIERenderer translates semantic RecipeV2Role fields into a MindIE service startup script.
type MindIERenderer struct{}

func (MindIERenderer) RenderStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string {
	var sb strings.Builder
	sb.WriteString("#!/usr/bin/env bash\nset -euo pipefail\n")
	sb.WriteString(fmt.Sprintf("# Rendered by AscendRecipe MindIERenderer (role=%s, kind=%s)\n\n", roleKey, role.Kind))
	var gEnv map[string]string
	if recipe != nil {
		gEnv = recipe.Env
	}
	writeMergedEnvExports(&sb, gEnv, role.Env)

	worldSize := role.Placement.NPUsPerNode * maxInt(role.Placement.NodesPerReplica, 1)
	if worldSize <= 0 {
		worldSize = 8
	}
	fmt.Fprintf(&sb, "export MINDIE_WORLD_SIZE=%d\n", worldSize)
	fmt.Fprintf(&sb, "export MINDIE_MODEL_PATH=%q\n", recipeWeightDir(role))
	fmt.Fprintf(&sb, "export MINDIE_MODEL_NAME=%q\n", recipeServedModelName(recipe))
	fmt.Fprintf(&sb, "export MINDIE_PORT=%s\n", recipeHealthPort(role))
	if p := role.Parallelism; p != nil {
		if p.TP > 0 {
			fmt.Fprintf(&sb, "export MINDIE_TP_SIZE=%d\n", p.TP)
		}
		if p.DP > 0 {
			fmt.Fprintf(&sb, "export MINDIE_DP_SIZE=%d\n", p.DP)
		}
	}
	sb.WriteByte('\n')
	entrypoint := strings.TrimSpace(role.Engine.Entrypoint)
	if entrypoint == "" {
		entrypoint = "mindieservice_daemon"
	}
	sb.WriteString(entrypoint)
	for _, a := range role.Engine.Args {
		sb.WriteString(" \\\n  ")
		sb.WriteString(quoteShellArgIfNeeded(a))
	}
	sb.WriteByte('\n')
	return sb.String()
}

// CustomRenderer emits a minimal bash wrapper invoking role.Engine.Entrypoint + ordered Args.
type CustomRenderer struct{}

func (CustomRenderer) RenderStartScript(roleKey string, role model.RecipeV2Role, recipe *model.RecipeV2) string {
	var sb strings.Builder
	sb.WriteString("#!/usr/bin/env bash\nset -euo pipefail\n")
	sb.WriteString(fmt.Sprintf("# Rendered by AscendRecipe CustomRenderer (role=%s, kind=%s)\n\n", roleKey, role.Kind))
	var gEnv map[string]string
	if recipe != nil {
		gEnv = recipe.Env
	}
	writeMergedEnvExports(&sb, gEnv, role.Env)
	ep := strings.TrimSpace(role.Engine.Entrypoint)
	if ep == "" {
		ep = "echo '[WARN] No entrypoint configured'"
	}
	sb.WriteString(ep)
	for _, a := range role.Engine.Args {
		sb.WriteString(" \\\n  ")
		sb.WriteString(quoteShellArgIfNeeded(a))
	}
	sb.WriteByte('\n')
	return sb.String()
}

func quoteShellArgIfNeeded(arg string) string {
	if strings.HasPrefix(arg, "-") {
		return arg
	}
	if strings.ContainsAny(arg, " \t\n'\"{}$") {
		return shellSingleQuote(arg)
	}
	return arg
}
