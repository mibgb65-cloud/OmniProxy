package activity

import (
	"context"
	"database/sql"

	"omniproxy/internal/core/tokenprice"
)

// modelCostRate 是留存明细折算出的单模型实际费率，单位为 USD／百万 Token。
// 输入费率已包含缓存命中折扣与长上下文分档；输出费率已包含长上下文分档。
type modelCostRate struct {
	input, output float64
}

// modelCostIndex 用留存请求明细把累计 Token 折算成成本。
//
// 累计用量表（usage_provider_models）只有 Token 与请求数，没有缓存读取量和逐请求
// 长上下文分档，无法对历史逐请求重算；因此用留存明细里每个模型的实际折算费率外推。
// 没有留存样本的模型按发布商官方标准价、同提供商（或全局）的缓存命中比例，以及同提供商
// 同分档阈值的留存长上下文占比折算。这是估算，不是账单。
type modelCostIndex struct {
	rates       map[string]modelCostRate
	providerHit map[string]float64
	// providerTiers 记录同提供商、同官方分档阈值的留存 Token 中长上下文占比。
	providerTiers map[string]map[int64]*tierShare
	globalHit     float64
}

// tierShare 是某个发布商分档阈值下，留存明细中长上下文 Token 的占比。
type tierShare struct {
	longInput, longOutput   float64
	totalInput, totalOutput float64
}

func (s *tierShare) add(input, output int64, long bool) {
	s.totalInput += float64(input)
	s.totalOutput += float64(output)
	if long {
		s.longInput += float64(input)
		s.longOutput += float64(output)
	}
}

// shares 返回长上下文输入／输出 Token 占比；nil 表示没有该阈值的留存样本。
func (s *tierShare) shares() (inputShare, outputShare float64) {
	if s == nil {
		return 0, 0
	}
	if s.totalInput > 0 {
		inputShare = cacheHitRatio(s.longInput, s.totalInput)
	}
	if s.totalOutput > 0 {
		outputShare = cacheHitRatio(s.longOutput, s.totalOutput)
	}
	return inputShare, outputShare
}

// modelCostSampleLimit 限制成本费率采样行数。保留明细上限可达 100 万条，
// 用量页会周期性读取；费率只需要近期样本，因此按时间倒序取有限行，避免整表扫描。
const modelCostSampleLimit = 20000

// modelCostIndex 只读留存请求明细，不写数据库。
func (s *Service) modelCostIndex(ctx context.Context) (modelCostIndex, error) {
	index := modelCostIndex{
		rates:         map[string]modelCostRate{},
		providerHit:   map[string]float64{},
		providerTiers: map[string]map[int64]*tierShare{},
	}
	rows, err := s.db.QueryContext(ctx, `SELECT model,provider_id,input_tokens,output_tokens,cached_input_tokens FROM request_records WHERE input_tokens>0 OR output_tokens>0 ORDER BY started_at DESC,id DESC LIMIT ?`, modelCostSampleLimit)
	if err != nil {
		return modelCostIndex{}, ErrUnavailable
	}
	defer rows.Close()
	type accumulator struct {
		inputTokens, outputTokens, inputCost, outputCost float64
		fallbackInput, fallbackOutput                    float64
	}
	details := map[string]*accumulator{}
	providerKnownInput := map[string]float64{}
	providerCachedInput := map[string]float64{}
	var knownInput, cachedInput float64
	for rows.Next() {
		var model, providerID string
		var input, output int64
		var cached sql.NullInt64
		if rows.Scan(&model, &providerID, &input, &output, &cached) != nil {
			return modelCostIndex{}, ErrUnavailable
		}
		price, ok := tokenprice.Lookup(model)
		if !ok {
			continue
		}
		if price.LongContext != nil {
			byThreshold := index.providerTiers[providerID]
			if byThreshold == nil {
				byThreshold = map[int64]*tierShare{}
				index.providerTiers[providerID] = byThreshold
			}
			share := byThreshold[price.LongContext.FromInput]
			if share == nil {
				share = &tierShare{}
				byThreshold[price.LongContext.FromInput] = share
			}
			share.add(input, output, input >= price.LongContext.FromInput)
		}
		cacheMiss, cacheHit, outputRate := price.UnitRates(input)
		inputCost := float64(input) * cacheMiss / 1e6
		if cached.Valid {
			hit := cached.Int64
			if hit < 0 {
				hit = 0
			}
			if hit > input {
				hit = input
			}
			inputCost = (float64(input-hit)*cacheMiss + float64(hit)*cacheHit) / 1e6
			knownInput += float64(input)
			cachedInput += float64(hit)
			providerKnownInput[providerID] += float64(input)
			providerCachedInput[providerID] += float64(hit)
		}
		entry := details[model]
		if entry == nil {
			entry = &accumulator{fallbackInput: price.Input, fallbackOutput: price.Output}
			details[model] = entry
		}
		entry.inputTokens += float64(input)
		entry.outputTokens += float64(output)
		entry.inputCost += inputCost
		entry.outputCost += float64(output) * outputRate / 1e6
	}
	if rows.Err() != nil {
		return modelCostIndex{}, ErrUnavailable
	}
	for model, entry := range details {
		rate := modelCostRate{input: entry.fallbackInput, output: entry.fallbackOutput}
		if entry.inputTokens > 0 {
			rate.input = entry.inputCost / entry.inputTokens * 1e6
		}
		if entry.outputTokens > 0 {
			rate.output = entry.outputCost / entry.outputTokens * 1e6
		}
		index.rates[model] = rate
	}
	for provider, known := range providerKnownInput {
		if known > 0 {
			index.providerHit[provider] = cacheHitRatio(providerCachedInput[provider], known)
		}
	}
	index.globalHit = cacheHitRatio(cachedInput, knownInput)
	return index, nil
}

// estimate 返回单模型累计 Token 的成本估算；没有官方价或没有 Token 时返回未知。
func (index modelCostIndex) estimate(model, providerID string, input, output int64) (float64, bool) {
	if input <= 0 && output <= 0 {
		return 0, false
	}
	if rate, ok := index.rates[model]; ok {
		return (float64(input)*rate.input + float64(output)*rate.output) / 1e6, true
	}
	price, ok := tokenprice.Lookup(model)
	if !ok {
		return 0, false
	}
	hit, ok := index.providerHit[providerID]
	if !ok {
		hit = index.globalHit
	}
	shortInput := (1-hit)*price.Input + hit*price.CachedInput
	value := (float64(input)*shortInput + float64(output)*price.Output) / 1e6
	if long := price.LongContext; long != nil {
		// 同提供商、同阈值的留存样本决定长上下文 Token 占比；没有样本时按短上下文计。
		inputShare, outputShare := index.providerTiers[providerID][long.FromInput].shares()
		if inputShare > 0 || outputShare > 0 {
			longInput := (1-hit)*long.Input + hit*long.CachedInput
			totalInputRate := (1-inputShare)*shortInput + inputShare*longInput
			totalOutputRate := (1-outputShare)*price.Output + outputShare*long.Output
			value = (float64(input)*totalInputRate + float64(output)*totalOutputRate) / 1e6
		}
	}
	return value, true
}

func cacheHitRatio(cached, total float64) float64 {
	if total <= 0 {
		return 0
	}
	value := cached / total
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
