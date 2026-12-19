import { describe, expect, it } from "vitest"
import type { AccountItem } from "../../services/omniproxy"
import {
  buildGoogleAccountTierSections,
  googleSubscriptionPlanLabel,
} from "./google-subscription-tiers"

function subscription(id: string, authPlan: string): AccountItem {
  return {
    id,
    providerId: "builtin_google",
    name: id,
    enabled: true,
    authMethod: "subscription_login",
    authState: "authenticated",
    authPlan,
    createdAt: "2026-12-19T00:00:00Z",
    updatedAt: "2026-12-19T00:00:00Z",
  }
}

describe("Google subscription tier labels", () => {
  it("maps the verified workspace tier id to its official name", () => {
    expect(googleSubscriptionPlanLabel("ws-gemini-teams-standard-tier")).toBe(
      "Gemini Teams Standard",
    )
    expect(googleSubscriptionPlanLabel(" g1-pro-tier ")).toBe("Pro")
    expect(googleSubscriptionPlanLabel("unknown-tier")).toBeUndefined()
  })

  it("uses the readable label for workspace tier sections without adding a routing preference", () => {
    const sections = buildGoogleAccountTierSections([
      subscription("ws", "ws-gemini-teams-standard-tier"),
      subscription("pro", "g1-pro-tier"),
    ])
    expect(sections.map((section) => section.label)).toEqual(["Pro", "Gemini Teams Standard"])
  })
})
