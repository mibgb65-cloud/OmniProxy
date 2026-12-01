import { render, screen } from "@testing-library/react"
import { expect, it } from "vitest"
import { I18nProvider } from "../../i18n/provider"
import { useUIStore } from "../../stores/ui-store"
import { AntigravityCLIUsage } from "./antigravity-cli-usage"

it("单独显示 agy 的网关用量并把未知缓存区别于零", () => {
  useUIStore.setState({ language: "zh" })
  render(
    <I18nProvider>
      <AntigravityCLIUsage
        usage={{
          total: {
            inputTokens: "900",
            outputTokens: "100",
            totalTokens: "1000",
            requests: 2,
            completeUsage: 1,
          },
          inputKnown: 1,
          outputKnown: 1,
          cache: { cachedInputTokens: "0", knownRequests: 0 },
        }}
      />
    </I18nProvider>,
  )
  expect(screen.getByText("Antigravity CLI")).toBeInTheDocument()
  expect(screen.getByText("1,000")).toBeInTheDocument()
  expect(screen.getByText("1 / 2")).toBeInTheDocument()
  expect(screen.getByText("—")).toBeInTheDocument()
  expect(screen.getByText(/仅累计经 OmniProxy 网关的 CLI 请求/)).toBeInTheDocument()
})
