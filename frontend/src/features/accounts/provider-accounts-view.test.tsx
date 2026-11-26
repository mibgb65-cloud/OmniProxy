import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterContextProvider,
} from "@tanstack/react-router"
import { render, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import type { ReactNode } from "react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { I18nProvider } from "../../i18n/provider"
import {
  listAccounts,
  deleteAccount,
  listProviders,
  getAccountKeyPreview,
  copyAccountKey,
  setAccountEnabled,
  type AccountItem,
  type ProviderConfiguration,
} from "../../services/omniproxy"
import { useUIStore } from "../../stores/ui-store"
import { ProviderAccountsView } from "./provider-accounts-view"
import { readAccountBalance } from "../../services/balance"
import { readGoogleResources, openGoogleConsole } from "../../services/google"
import {
  readGoogleSubscriptionModels,
  readGoogleSubscriptionQuota,
} from "../../services/google-subscription"
import { readAccountTokenUsage } from "../../services/activity"

vi.mock("../../services/activity", async (original) => ({
  ...(await original<typeof import("../../services/activity")>()),
  readAccountTokenUsage: vi.fn(),
}))

vi.mock("../../services/google", () => ({
  readGoogleResources: vi.fn(),
  openGoogleConsole: vi.fn(),
  setGoogleProject: vi.fn(),
  googleError: () => "failed",
}))

vi.mock("../../services/google-subscription", () => ({
  readGoogleSubscriptionQuota: vi.fn(),
  readCachedGoogleSubscriptionQuota: vi.fn(async () => null),
  readGoogleSubscriptionModels: vi.fn(async () => []),
}))

vi.mock("../../services/balance", () => ({
  readAccountBalance: vi.fn(async () => ({
    available: true,
    entries: [{ currency: "CNY", total: "110.00", granted: "10.00", toppedUp: "100.00" }],
    fetchedAt: "2026-10-09T00:00:00Z",
  })),
  balanceError: () => "query_failed",
}))

vi.mock("../../services/omniproxy", () => ({
  listProviders: vi.fn(),
  listAccounts: vi.fn(),
  createAccount: vi.fn(),
  createAccounts: vi.fn(),
  updateAccount: vi.fn(),
  setAccountEnabled: vi.fn(),
  deleteAccount: vi.fn(),
  getAccountKeyPreview: vi.fn(),
  copyAccountKey: vi.fn(),
}))

const provider: ProviderConfiguration = {
  id: "builtin_deepseek",
  kind: "deepseek",
  source: "builtin",
  name: "DeepSeek",
  baseUrl: "",
  enabled: true,
  proxyMode: "inherit",
  createdAt: "2026-09-28T00:00:00Z",
  updatedAt: "2026-09-28T00:00:00Z",
}
const account: AccountItem = {
  id: "acct_0123456789abcdef0123456789abcdef",
  providerId: provider.id,
  name: "主账号",
  enabled: true,
  createdAt: "2026-09-28T01:00:00Z",
  updatedAt: "2026-09-28T02:00:00Z",
}

function renderPage(providerId: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const rootRoute = createRootRoute()
  const accountsRoute = createRoute({ getParentRoute: () => rootRoute, path: "/accounts" })
  const detailsRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: "/accounts/$providerId",
  })
  const router = createRouter({
    routeTree: rootRoute.addChildren([accountsRoute, detailsRoute]),
    history: createMemoryHistory({ initialEntries: [`/accounts/${providerId}`] }),
  })
  function Wrapper({ children }: { children: ReactNode }) {
    return (
      <I18nProvider>
        <QueryClientProvider client={client}>
          <RouterContextProvider router={router}>{children}</RouterContextProvider>
        </QueryClientProvider>
      </I18nProvider>
    )
  }
  return {
    ...render(<ProviderAccountsView providerId={providerId} />, { wrapper: Wrapper }),
    client,
  }
}

function googleSubscriptionAccount(id: string, name: string): AccountItem {
  return {
    ...account,
    id,
    name,
    providerId: "builtin_google",
    authMethod: "subscription_login",
    authState: "authenticated",
    authPlan: "g1-pro-tier",
    authAccountId: id,
    authEmail: `${id}@example.invalid`,
  }
}

/** 额度分组名按上游顺序给出；extra 模拟部分账号多出的额度分组。 */
function googleQuotaGroups(extra: string[] = []) {
  return {
    fetchedAt: "2026-11-19T01:30:00Z",
    groups: ["Gemini Models", "Claude and GPT models", ...extra].map((name) => ({
      name,
      buckets: [],
    })),
  }
}

describe("ProviderAccountsView", () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    useUIStore.setState({ language: "zh", accountView: "cards" })
    vi.mocked(listProviders).mockResolvedValue([provider])
    vi.mocked(listAccounts).mockResolvedValue([account])
    vi.mocked(deleteAccount).mockResolvedValue(undefined)
    vi.mocked(getAccountKeyPreview).mockResolvedValue("sk-t••••••••1234")
    vi.mocked(copyAccountKey).mockResolvedValue(undefined)
    vi.mocked(readGoogleSubscriptionModels).mockResolvedValue([])
  })

  it("shows account metadata and live DeepSeek balance", async () => {
    renderPage(provider.id)
    expect(await screen.findByRole("heading", { name: "DeepSeek 账号" })).toBeInTheDocument()
    expect(screen.getByRole("heading", { name: "主账号" })).toBeInTheDocument()
    expect(await screen.findByText("¥110.00")).toBeInTheDocument()
    expect(screen.getByText("赠送余额")).toBeInTheDocument()
    expect(screen.getByText("充值余额")).toBeInTheDocument()
    expect(screen.queryByText("待接入")).not.toBeInTheDocument()
    expect(screen.getByRole("button", { name: "切换账号“主账号”的启用状态" })).toHaveAttribute(
      "aria-pressed",
      "true",
    )
    expect(screen.getByRole("button", { name: "添加账号" })).toBeInTheDocument()
    const deleteButton = screen.getByRole("button", { name: "删除账号“主账号”" })
    expect(deleteButton.textContent).toBe("")
    expect(deleteButton).not.toHaveAttribute("title")
    expect(screen.getByRole("link", { name: "返回账号" })).toHaveAttribute("href", "/accounts")
  })

  it("hides the stale balance notice for HowToFix, whose balance is live", async () => {
    const howtofix = { ...provider, id: "builtin_howtofix", kind: "howtofix", name: "HowToFix" }
    vi.mocked(listProviders).mockResolvedValue([howtofix])
    vi.mocked(listAccounts).mockResolvedValue([{ ...account, providerId: howtofix.id }])
    renderPage(howtofix.id)
    expect(await screen.findByRole("heading", { name: "HowToFix 账号" })).toBeInTheDocument()
    expect(
      screen.queryByText("余额查询和密钥有效性检测尚未接入；下方仅显示已保存的账号信息。"),
    ).not.toBeInTheDocument()
  })

  it("keeps the balance notice for providers without a balance query", async () => {
    const atria = { ...provider, id: "builtin_atria", kind: "atria", name: "Atria" }
    vi.mocked(listProviders).mockResolvedValue([atria])
    vi.mocked(listAccounts).mockResolvedValue([{ ...account, providerId: atria.id }])
    renderPage(atria.id)
    expect(
      await screen.findByText("余额查询和密钥有效性检测尚未接入；下方仅显示已保存的账号信息。"),
    ).toBeInTheDocument()
  })

  it("labels River usage as retained local tokens instead of an unavailable balance", async () => {
    const river = { ...provider, id: "builtin_river", kind: "river", name: "River" }
    vi.mocked(listProviders).mockResolvedValue([river])
    vi.mocked(listAccounts).mockResolvedValue([{ ...account, providerId: river.id }])
    vi.mocked(readAccountTokenUsage).mockResolvedValue({
      inputTokens: "1000",
      outputTokens: "20",
      cachedInputTokens: "0",
      requests: 1,
      incompleteRequests: 0,
      pendingRequests: 0,
      unknownCacheRequests: 0,
    })
    renderPage(river.id)
    expect(await screen.findByText("1K")).toBeInTheDocument()
    expect(screen.getByText(/仅统计本机留存的代理请求/)).toBeInTheDocument()
    expect(screen.queryByText("待接入")).not.toBeInTheDocument()
    expect(readAccountBalance).not.toHaveBeenCalled()
  })

  it("embeds shared Google resources in the matching key cards and list rows", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const keys: AccountItem[] = ["key-a", "key-b"].map((id) => ({
      ...account,
      id,
      name: id,
      providerId: google.id,
      authMethod: "api_key",
    }))
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValue(keys)
    vi.mocked(readGoogleResources).mockResolvedValue([
      {
        id: "project:shared-project",
        projectId: "shared-project",
        accountIds: keys.map((item) => item.id),
        verified: false,
        officialRemaining: null,
        observations: [],
      },
    ])
    const user = userEvent.setup()
    renderPage(google.id)
    await screen.findAllByText("shared-project")
    const regions = screen.getAllByRole("region", { name: "Gemini 项目资源" })
    expect(regions).toHaveLength(2)
    for (const [index, region] of regions.entries()) {
      expect(within(region).getAllByRole("button", { name: /绑定项目：/ })).toHaveLength(1)
      expect(
        within(region).getByRole("button", { name: `绑定项目：${keys[index].name}` }),
      ).toBeInTheDocument()
      expect(region.closest('[data-slot="card"]')).toContainElement(
        screen.getByRole("heading", { name: keys[index].name }),
      )
    }
    expect(readGoogleResources).toHaveBeenCalledTimes(1)
    await user.click(within(regions[0]).getByRole("button", { name: "官方用量／限流" }))
    expect(openGoogleConsole).toHaveBeenCalledWith("usage")
    await user.click(screen.getByRole("radio", { name: "列表展示" }))
    const table = screen.getByRole("table")
    expect(within(table).getAllByRole("region", { name: "Gemini 项目资源" })).toHaveLength(2)
    expect(readGoogleResources).toHaveBeenCalledTimes(1)
  })

  it("groups Google subscription accounts by the quota groups they report", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const plain = googleSubscriptionAccount("acct-plain", "普通 Pro")
    const argon = googleSubscriptionAccount("acct-argon", "含 Argon")
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValue([plain, argon])
    vi.mocked(readGoogleSubscriptionQuota).mockImplementation(async (id: string) =>
      id === argon.id ? googleQuotaGroups(["Gemini 4 Argon"]) : googleQuotaGroups(),
    )
    const user = userEvent.setup()
    renderPage(google.id)

    const argonTitle = "Gemini 模型 · 第三方模型（Claude / GPT） · Gemini 4 Argon"
    const plainTitle = "Gemini 模型 · 第三方模型（Claude / GPT）"
    const argonSection = await screen.findByRole("region", { name: argonTitle })
    expect(
      within(argonSection).getByRole("heading", { name: "acct-argon@example.invalid" }),
    ).toBeInTheDocument()
    expect(
      within(argonSection).queryByRole("heading", { name: "acct-plain@example.invalid" }),
    ).not.toBeInTheDocument()
    expect(within(argonSection).getByText("1 个账号")).toBeInTheDocument()

    const plainSection = screen.getByRole("region", { name: plainTitle })
    expect(
      within(plainSection).getByRole("heading", { name: "acct-plain@example.invalid" }),
    ).toBeInTheDocument()
    expect(
      within(plainSection).queryByRole("heading", { name: "acct-argon@example.invalid" }),
    ).not.toBeInTheDocument()

    // 分组更多的账号排在前面；卡片标题是 h3、额度分组是 h4，h2 只属于分区标题。
    expect(screen.getAllByRole("heading", { level: 2 }).map((node) => node.textContent)).toEqual([
      argonTitle,
      plainTitle,
    ])
    expect(screen.getByText(/按账号实际返回的额度分组分区/)).toBeInTheDocument()

    await user.click(screen.getByRole("radio", { name: "列表展示" }))
    const tables = screen.getAllByRole("table")
    expect(tables).toHaveLength(2)
    expect(
      within(tables[0]).getByRole("rowheader", { name: /acct-argon@example.invalid/ }),
    ).toBeInTheDocument()
    expect(
      within(tables[1]).getByRole("rowheader", { name: /acct-plain@example.invalid/ }),
    ).toBeInTheDocument()
  })

  it("groups mixed Google tiers in the same order for cards and list even without quota data", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const items = [
      ["free-a", "free-tier"],
      ["ultra-a", "g1-ultra-tier"],
      ["pro", "g1-pro-tier"],
      ["ultra-b", "ULTRA 20x"],
      ["lite", "g1-ultra-lite-tier"],
      ["free-b", "g1-free-tier"],
    ].map(([id, authPlan]) => ({ ...googleSubscriptionAccount(id, id), authPlan }))
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValue(items)
    vi.mocked(readGoogleSubscriptionQuota).mockRejectedValue(new Error("quota unavailable"))
    const user = userEvent.setup()
    renderPage(google.id)
    await screen.findByRole("region", { name: "Ultra 20x" })
    const order = ["Ultra 20x", "Ultra 5x", "Pro", "Free"]
    const assertGroups = () => {
      const regions = screen
        .getAllByRole("region")
        .filter((region) => order.includes(region.getAttribute("aria-label") ?? ""))
      expect(regions.map((region) => region.getAttribute("aria-label"))).toEqual(order)
      expect(within(regions[0]).getByText("ultra-a@example.invalid")).toBeInTheDocument()
      expect(within(regions[0]).getByText("ultra-b@example.invalid")).toBeInTheDocument()
      expect(within(regions[3]).getByText("free-a@example.invalid")).toBeInTheDocument()
      expect(within(regions[3]).getByText("free-b@example.invalid")).toBeInTheDocument()
    }
    assertGroups()
    await user.click(screen.getByRole("radio", { name: "列表展示" }))
    assertGroups()
    expect(screen.getAllByRole("table")).toHaveLength(4)
  })

  it("reflects the saved Google account switch even while the list reload is pending", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const subscription = googleSubscriptionAccount("acct-google", "google")
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValueOnce([subscription])
    vi.mocked(readGoogleSubscriptionQuota).mockResolvedValue(googleQuotaGroups())
    const user = userEvent.setup()
    renderPage(google.id)
    const button = await screen.findByRole("button", {
      name: "切换账号“acct-google@example.invalid”的启用状态",
    })
    vi.mocked(listAccounts).mockImplementation(() => new Promise(() => {}))
    vi.mocked(setAccountEnabled).mockImplementation(async (_id, enabled) => ({
      ...subscription,
      enabled,
    }))
    await user.click(button)
    await waitFor(() => expect(button).toHaveAttribute("aria-pressed", "false"))
    expect(screen.getByText("已停用")).toBeInTheDocument()
    await user.click(button)
    await waitFor(() => expect(button).toHaveAttribute("aria-pressed", "true"))
    expect(vi.mocked(setAccountEnabled).mock.calls).toEqual([
      [subscription.id, false],
      [subscription.id, true],
    ])
  })

  it("keeps the plain grid when every Google account reports the same groups", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const left = googleSubscriptionAccount("acct-left", "左 Pro")
    const right = googleSubscriptionAccount("acct-right", "右 Pro")
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValue([left, right])
    vi.mocked(readGoogleSubscriptionQuota).mockResolvedValue(googleQuotaGroups())
    renderPage(google.id)
    await screen.findByRole("heading", { name: "acct-left@example.invalid" })
    await waitFor(() => expect(readGoogleSubscriptionQuota).toHaveBeenCalledTimes(2))
    expect(screen.queryByText(/按账号实际返回的额度分组分区/)).not.toBeInTheDocument()
    expect(screen.queryAllByRole("heading", { level: 2 })).toHaveLength(0)
    expect(screen.queryAllByRole("table")).toHaveLength(0)
  })

  it("keeps unreadable Google quota in its own unknown section", async () => {
    const google = { ...provider, id: "builtin_google", kind: "google", name: "Google" }
    const known = googleSubscriptionAccount("acct-known", "可读")
    const unreadable = googleSubscriptionAccount("acct-unreadable", "读不到")
    vi.mocked(listProviders).mockResolvedValue([google])
    vi.mocked(listAccounts).mockResolvedValue([known, unreadable])
    vi.mocked(readGoogleSubscriptionQuota).mockImplementation(async (id: string) => {
      if (id === unreadable.id) throw new Error("google_subscription: upstream_unavailable")
      return googleQuotaGroups()
    })
    renderPage(google.id)
    const unknown = await screen.findByRole("region", { name: "额度分组未知" })
    expect(within(unknown).getByText(/额度尚未获取/)).toBeInTheDocument()
    expect(
      within(unknown).getByRole("heading", { name: "acct-unreadable@example.invalid" }),
    ).toBeInTheDocument()
    const grouped = screen.getByRole("region", { name: "Gemini 模型 · 第三方模型（Claude / GPT）" })
    expect(
      within(grouped).getByRole("heading", { name: "acct-known@example.invalid" }),
    ).toBeInTheDocument()
    expect(screen.getAllByRole("heading", { level: 2 }).map((node) => node.textContent)).toEqual([
      "Gemini 模型 · 第三方模型（Claude / GPT）",
      "额度分组未知",
    ])
  })

  it("handles a deleted or unknown provider ID", async () => {
    renderPage("missing-provider")
    expect(await screen.findByRole("alert")).toHaveTextContent("未找到该提供商")
    expect(screen.queryByText("主账号")).not.toBeInTheDocument()
  })

  it.each(["cards", "list"] as const)(
    "shows a regional MiMo Token Plan with unknown credits in %s mode",
    async (accountView) => {
      useUIStore.setState({ accountView })
      vi.mocked(listProviders).mockResolvedValue([
        { ...provider, id: "builtin_mimo", kind: "mimo", name: "MiMo" },
      ])
      vi.mocked(listAccounts).mockResolvedValue([
        {
          ...account,
          providerId: "builtin_mimo",
          authMethod: "api_key",
          mimo: { region: "sgp", billingMode: "token_plan", version: 1 },
        },
      ])
      renderPage("builtin_mimo")
      expect(await screen.findByText("Token Plan · 新加坡")).toBeInTheDocument()
      expect(screen.getByText("Token Plan 套餐额度")).toBeInTheDocument()
      expect(screen.queryByText("充值余额")).not.toBeInTheDocument()
      expect(readAccountBalance).not.toHaveBeenCalled()
      expect(screen.getByRole("button", { name: "查看官方套餐" })).toBeEnabled()
    },
  )

  it.each(["cards", "list"] as const)(
    "shows Kimi's official cash and voucher balances in %s mode",
    async (accountView) => {
      useUIStore.setState({ accountView })
      vi.mocked(listProviders).mockResolvedValue([
        { ...provider, id: "builtin_kimi", kind: "kimi", name: "Kimi" },
      ])
      vi.mocked(listAccounts).mockResolvedValue([
        {
          ...account,
          providerId: "builtin_kimi",
          authMethod: "api_key",
          kimi: { region: "global", version: 1 },
        },
      ])
      vi.mocked(readAccountBalance).mockResolvedValueOnce({
        available: true,
        entries: null,
        fetchedAt: "2026-10-15T00:00:00Z",
        kimi: {
          currency: "USD",
          available: "1.000000000000000001",
          voucher: "1.000000000000000001",
          cash: "-3.00001",
        },
      })
      renderPage("builtin_kimi")
      expect(await screen.findByText("US$1.000000000000000001")).toBeInTheDocument()
      expect(screen.getByText("现金余额")).toBeInTheDocument()
      expect(screen.getByText("代金券余额")).toBeInTheDocument()
      expect(screen.getByText("-3.00001")).toBeInTheDocument()
      expect(screen.queryByText("充值余额")).not.toBeInTheDocument()
      expect(screen.queryByText("待接入")).not.toBeInTheDocument()
    },
  )

  it("opens a themed confirmation and cancels without deleting, restoring focus", async () => {
    const user = userEvent.setup()
    renderPage(provider.id)
    const removeButton = await screen.findByRole("button", { name: "删除账号“主账号”" })
    await user.click(removeButton)
    const dialog = screen.getByRole("alertdialog", { name: "删除账号" })
    expect(dialog).toHaveTextContent("确定删除“主账号”及其已保存的密钥吗？")
    const cancel = within(dialog).getByRole("button", { name: "取消" })
    expect(cancel).toHaveFocus()
    await user.click(cancel)
    expect(deleteAccount).not.toHaveBeenCalled()
    await waitFor(() => expect(removeButton).toHaveFocus())
    await user.click(removeButton)
    await user.keyboard("{Escape}")
    await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument())
    expect(deleteAccount).not.toHaveBeenCalled()
  })

  it("keeps deletion pending until the backend completes and blocks cancellation", async () => {
    let complete!: () => void
    vi.mocked(deleteAccount).mockImplementationOnce(
      () =>
        new Promise<void>((resolve) => {
          complete = resolve
        }),
    )
    const user = userEvent.setup()
    renderPage(provider.id)
    await user.click(await screen.findByRole("button", { name: "删除账号“主账号”" }))
    await user.click(screen.getByRole("button", { name: "确认删除" }))
    expect(screen.getByRole("button", { name: "正在删除…" })).toBeDisabled()
    expect(screen.getByRole("button", { name: "取消" })).toBeDisabled()
    await user.keyboard("{Escape}")
    expect(screen.getByRole("alertdialog")).toBeInTheDocument()
    vi.mocked(listAccounts).mockResolvedValue([])
    complete()
    await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument())
    expect(deleteAccount).toHaveBeenCalledExactlyOnceWith(account.id)
  })

  it("keeps the confirmation open with an error and allows a retry", async () => {
    vi.mocked(deleteAccount).mockRejectedValueOnce(new Error("storage unavailable"))
    const user = userEvent.setup()
    renderPage(provider.id)
    await user.click(await screen.findByRole("button", { name: "删除账号“主账号”" }))
    await user.click(screen.getByRole("button", { name: "确认删除" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("删除失败")
    expect(screen.getByRole("alertdialog")).toBeInTheDocument()
    vi.mocked(listAccounts).mockResolvedValue([])
    await user.click(screen.getByRole("button", { name: "确认删除" }))
    await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument())
    expect(deleteAccount).toHaveBeenCalledTimes(2)
  })

  it("switches views without changing accounts and remembers the selected mode", async () => {
    const user = userEvent.setup()
    renderPage(provider.id)
    await screen.findByRole("heading", { name: "主账号" })
    expect(screen.getByRole("radio", { name: "卡片展示" })).toBeChecked()
    await user.click(screen.getByRole("radio", { name: "列表展示" }))
    const table = screen.getByRole("table", { name: "账号信息列表" })
    expect(within(table).getByRole("rowheader", { name: /主账号/ })).toBeInTheDocument()
    expect(within(table).getByRole("columnheader", { name: "认证信息" })).toBeInTheDocument()
    expect(await within(table).findByText("sk-t••••••••1234")).toBeInTheDocument()
    expect(useUIStore.getState().accountView).toBe("list")
    expect(JSON.parse(localStorage.getItem("omniproxy-ui-state")!).state.accountView).toBe("list")
    await user.click(screen.getByRole("radio", { name: "卡片展示" }))
    expect(screen.queryByRole("table")).not.toBeInTheDocument()
    expect(screen.getByRole("heading", { name: "主账号" })).toBeInTheDocument()
    expect(deleteAccount).not.toHaveBeenCalled()
    expect(setAccountEnabled).not.toHaveBeenCalled()
  })

  it("keeps account controls and deletion confirmation working in list mode", async () => {
    useUIStore.setState({ accountView: "list" })
    const user = userEvent.setup()
    renderPage(provider.id)
    await screen.findByRole("table")
    vi.mocked(setAccountEnabled).mockResolvedValue({ ...account, enabled: false })
    vi.mocked(listAccounts).mockResolvedValue([{ ...account, enabled: false }])
    await user.click(screen.getByRole("button", { name: "切换账号“主账号”的启用状态" }))
    await waitFor(() => expect(setAccountEnabled).toHaveBeenCalledWith(account.id, false))
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "切换账号“主账号”的启用状态" })).toHaveAttribute(
        "aria-pressed",
        "false",
      ),
    )
    await user.click(screen.getByRole("button", { name: "删除账号“主账号”" }))
    const dialog = screen.getByRole("alertdialog", { name: "删除账号" })
    await user.click(within(dialog).getByRole("button", { name: "取消" }))
    expect(deleteAccount).not.toHaveBeenCalled()
  })

  it("copies through the desktop binding without receiving a full key", async () => {
    const user = userEvent.setup()
    const { client } = renderPage(provider.id)
    await screen.findByText("sk-t••••••••1234")
    await user.click(screen.getByRole("button", { name: "复制账号“主账号”的 API Key" }))
    await waitFor(() => expect(copyAccountKey).toHaveBeenCalledExactlyOnceWith(account.id))
    expect(await screen.findByRole("button", { name: "已复制" })).toBeInTheDocument()
    expect(client.getQueryData(["account-key-preview", account.id])).toBe("sk-t••••••••1234")
  })

  it("shows key-read and clipboard failures without exposing key contents", async () => {
    vi.mocked(getAccountKeyPreview).mockRejectedValueOnce(new Error("unavailable"))
    const user = userEvent.setup()
    renderPage(provider.id)
    expect(await screen.findByText("读取失败")).toBeInTheDocument()
    await user.click(screen.getByRole("button", { name: "重新读取密钥信息" }))
    await screen.findByText("sk-t••••••••1234")
    vi.mocked(copyAccountKey).mockRejectedValueOnce(new Error("clipboard unavailable"))
    await user.click(screen.getByRole("button", { name: "复制账号“主账号”的 API Key" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("复制失败")
  })
})
