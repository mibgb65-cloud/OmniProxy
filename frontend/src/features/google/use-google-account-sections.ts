import { useQueries } from "@tanstack/react-query"
import type { AccountItem } from "../../services/omniproxy"
import type { GoogleSubscriptionQuota } from "../../services/google-subscription"
import { buildQuotaGroupSections } from "./google-quota-groups"
import { buildGoogleAccountTierSections } from "./google-subscription-tiers"
import { googleSubscriptionQuotaOptions } from "./use-google-subscription-quota"

/**
 * 档位来自账号元数据；每个档位内部保留额度分区。额度查询与卡片使用相同查询键，
 * 因此未刷新或读取失败只影响子分组，不会把账号移出档位，也不增加上游请求。
 */
export function useGoogleAccountSections(accounts: AccountItem[], enabled: boolean) {
  const subscriptions = accounts.filter((account) => account.authMethod === "subscription_login")
  const queries = useQueries({
    queries: enabled ? subscriptions.map((account) => googleSubscriptionQuotaOptions(account)) : [],
  })
  const quotas = new Map<string, GoogleSubscriptionQuota | undefined>()
  if (enabled)
    subscriptions.forEach((account, index) => quotas.set(account.id, queries[index]?.data))
  return enabled
    ? buildGoogleAccountTierSections(accounts).map((tier) => ({
        ...tier,
        quotaSections: buildQuotaGroupSections(tier.accounts, quotas),
      }))
    : []
}
