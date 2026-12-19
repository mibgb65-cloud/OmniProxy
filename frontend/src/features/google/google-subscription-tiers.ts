import type { AccountItem } from "../../services/omniproxy"

export const googleSubscriptionTiers = {
  "g1-ultra-tier": "Ultra 20x",
  "g1-ultra-lite-tier": "Ultra 5x",
  "g1-pro-tier": "Pro",
  "g1-free-tier": "Free",
} as const

export type GoogleSubscriptionTier = keyof typeof googleSubscriptionTiers

// 已实测的官方套餐标识展示名；不进入路由档位偏好列表，也不改变分区排序。
const extraPlanLabels: Record<string, string> = {
  "ws-gemini-teams-standard-tier": "Gemini Teams Standard",
}

// 使用明确的档位标识，不根据共同的「Google AI Ultra」名称猜测倍数。
export function googleSubscriptionTier(plan?: string): GoogleSubscriptionTier | undefined {
  switch (plan?.trim().toLowerCase()) {
    case "g1-ultra-tier":
    case "ultra 20x":
      return "g1-ultra-tier"
    case "g1-ultra-lite-tier":
    case "ultra 5x":
      return "g1-ultra-lite-tier"
    case "g1-pro-tier":
    case "pro":
      return "g1-pro-tier"
    case "g1-free-tier":
    case "free-tier":
    case "free":
      return "g1-free-tier"
  }
}

export function googleSubscriptionPlanLabel(plan?: string): string | undefined {
  const raw = plan?.trim()
  if (!raw) return undefined
  const tier = googleSubscriptionTier(raw)
  if (tier) return googleSubscriptionTiers[tier]
  return extraPlanLabels[raw.toLowerCase()]
}

export type GoogleAccountTierSection = {
  key: string
  label?: string
  kind: "plan" | "unknown" | "apiKey"
  accounts: AccountItem[]
}

export function buildGoogleAccountTierSections(
  accounts: AccountItem[],
): GoogleAccountTierSection[] {
  const sections = new Map<string, GoogleAccountTierSection>()
  for (const account of accounts) {
    const subscription = account.authMethod === "subscription_login"
    const raw = subscription ? account.authPlan?.trim() : undefined
    const tier = googleSubscriptionTier(raw)
    const key = tier ?? (raw ? `other:${raw.toLowerCase()}` : subscription ? "unknown" : "apiKey")
    const section = sections.get(key) ?? {
      key,
      label: raw ? (googleSubscriptionPlanLabel(raw) ?? raw) : undefined,
      kind: raw ? "plan" : subscription ? "unknown" : "apiKey",
      accounts: [],
    }
    section.accounts.push(account)
    sections.set(key, section)
  }
  const known = Object.keys(googleSubscriptionTiers)
  const rank = (section: GoogleAccountTierSection) => {
    if (section.kind === "apiKey") return known.length + 2
    if (section.kind === "unknown") return known.length + 1
    const index = known.indexOf(section.key)
    return index < 0 ? known.length : index
  }
  return [...sections.values()].sort((a, b) => rank(a) - rank(b))
}
