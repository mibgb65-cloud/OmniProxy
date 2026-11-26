package gateway

import (
	"context"
	"strconv"
	"strings"
	"time"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	"omniproxy/internal/core/proxy"
)

// SetGoogleSettings 只在启动前安装设置读取器；每次请求读取持久化值以支持热切换。
func (s *Service) SetGoogleSettings(read func(context.Context) (GoogleSettings, error)) {
	s.googleSettings = read
}

// Google AI Ultra 两档的显示名称相同，只接受能明确区分两档的标识。
func googleSubscriptionTier(plan string) string {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "g1-ultra-tier", "ultra 20x":
		return "g1-ultra-tier"
	case "g1-ultra-lite-tier", "ultra 5x":
		return "g1-ultra-lite-tier"
	case "g1-pro-tier", "pro":
		return "g1-pro-tier"
	case "g1-free-tier", "free-tier", "free":
		return "g1-free-tier"
	default:
		return ""
	}
}

// rotateGoogleAccounts 只重排同池的 Google 订阅候选，不新增重试，也不改变显式固定账号。
//
// Google 订阅账号用同一份官方额度，均衡模式按账号健康状态平分新请求；没有可用账号时
// 仍返回冷却错误，不向已耗尽账号发送探测消息。
func (s *Service) rotateGoogleAccounts(ctx context.Context, initial target, request proxy.Request) ([]proxy.AccountCandidate, error) {
	candidates := request.Candidates
	if request.FixedAccount || s.googleSettings == nil {
		return candidates, nil
	}
	settings, err := s.googleSettings(ctx)
	if err != nil || !validGoogleSettings(settings) {
		return nil, proxy.Failure("configuration_unavailable", 503)
	}
	if settings.AccountRotationMode == "queue" && settings.PreferredSubscriptionTier == noPreferredGoogleTier || len(candidates) < 2 {
		return candidates, nil
	}
	items, err := s.accounts.List(ctx)
	if err != nil {
		return nil, proxy.Failure("configuration_unavailable", 503)
	}
	saved := make(map[string]account.Item, len(items))
	for _, item := range items {
		saved[item.ID] = item
	}
	var eligible, preferredEligible []int
	var preferred, fallback []int
	var unique []proxy.AccountCandidate
	seen := map[string]bool{}
	var wait time.Duration
	config := provider.Configuration{ID: initial.snapshot.ProviderID, Name: initial.snapshot.ProviderName, Kind: initial.kind}
	for _, candidate := range candidates {
		if seen[candidate.AccountID] {
			continue
		}
		seen[candidate.AccountID] = true
		item, ok := saved[candidate.AccountID]
		if !ok || !item.Enabled || item.ProviderID != config.ID || item.AuthMethod != account.AuthSubscription ||
			item.AuthState != "authenticated" || candidate.UpdatedAt != "" && item.UpdatedAt != candidate.UpdatedAt {
			return nil, proxy.Failure("route_configuration_changed", 503)
		}
		current := initial
		current.accountID, current.updatedAt, current.snapshot = item.ID, item.UpdatedAt, snapshotTarget(config, item)
		if !sameTargetPool(initial, current) {
			return nil, proxy.Failure("route_configuration_changed", 503)
		}
		index := len(unique)
		unique = append(unique, candidate)
		matches := googleSubscriptionTier(item.AuthPlan) == settings.PreferredSubscriptionTier
		if matches {
			preferred = append(preferred, index)
		} else {
			fallback = append(fallback, index)
		}
		if delay := s.failover.wait(item.ID, item.UpdatedAt, request.Model); delay > 0 {
			if wait == 0 || delay < wait {
				wait = delay
			}
			continue
		}
		// 已观察到的额度耗尽同样不参与均分：不让它先撞一次再换号。
		if delay := s.googleQuotaWait(ctx, current, request.Model, s.failover.now()); delay > 0 {
			if wait == 0 || delay < wait {
				wait = delay
			}
			continue
		}
		if matches {
			preferredEligible = append(preferredEligible, index)
		} else {
			eligible = append(eligible, index)
		}
	}
	if len(preferredEligible) > 0 {
		eligible = preferredEligible
	}
	if len(eligible) == 0 {
		return nil, &proxy.Error{Code: "account_pool_cooling", StatusCode: 429, RetryAfter: strconv.Itoa(max(1, int(wait.Seconds())))}
	}
	if len(eligible) > maxHealthEntries {
		return nil, proxy.Failure("configuration_unavailable", 503)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	selected := eligible[0]
	if settings.AccountRotationMode == "balanced" {
		weights := make([]int, len(eligible))
		for i := range weights {
			weights[i] = 1
		}
		selected = s.rotation.choose(unique, eligible, weights)
	}
	ordered := []proxy.AccountCandidate{unique[selected]}
	// 首选失败时先尝试同档账号，再沿原队列走其他档位；额度／健康状态仍由重试链路复核。
	for _, group := range [][]int{preferred, fallback} {
		for _, index := range group {
			if index != selected {
				ordered = append(ordered, unique[index])
			}
		}
	}
	return ordered, nil
}
