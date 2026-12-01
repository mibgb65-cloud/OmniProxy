import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, it, vi } from "vitest"
import { I18nProvider } from "../../i18n/provider"
import { launchAntigravityCLI } from "../../services/agents"
import { useUIStore } from "../../stores/ui-store"
import { AntigravityCLILaunch } from "./antigravity-cli-launch"

vi.mock("../../services/agents", () => ({ launchAntigravityCLI: vi.fn() }))

it("只在用户点击后调用启动绑定，并保留取消与网关未启动两种结果", async () => {
  useUIStore.setState({ language: "zh" })
  vi.mocked(launchAntigravityCLI)
    .mockResolvedValueOnce(false)
    .mockRejectedValueOnce(new Error("agent: agy_gateway_stopped"))
  const user = userEvent.setup()
  render(
    <I18nProvider>
      <QueryClientProvider client={new QueryClient()}>
        <AntigravityCLILaunch />
      </QueryClientProvider>
    </I18nProvider>,
  )
  expect(launchAntigravityCLI).not.toHaveBeenCalled()
  const button = screen.getByRole("button", { name: "选择目录并启动 CLI" })
  await user.click(button)
  expect(launchAntigravityCLI).toHaveBeenCalledWith(false)
  expect(screen.queryByRole("status")).not.toBeInTheDocument()
  await user.click(button)
  expect(await screen.findByRole("alert")).toHaveTextContent("请先启动本地网关。")
})
