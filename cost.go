package xai

import xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"

const usdPerTick = 1e-10

func CostUSDFromUsage(usage *xaipb.SamplingUsage) *float64 {
	if usage == nil || usage.CostInUsdTicks == nil {
		return nil
	}
	cost := float64(usage.GetCostInUsdTicks()) * usdPerTick
	return &cost
}

func serverSideToolUsage(usage *xaipb.SamplingUsage) map[string]int {
	counts := make(map[string]int)
	if usage == nil {
		return counts
	}
	for _, tool := range usage.GetServerSideToolsUsed() {
		counts[tool.String()]++
	}
	return counts
}
