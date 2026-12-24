import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, expect, it, vi } from "vitest"
import { I18nProvider } from "../../i18n/provider"
import {
  exportMigration,
  importMigrationPackage,
  previewMigrationPackage,
  selectMigrationFile,
} from "../../services/migration"
import { MigrationCard } from "./migration-card"

vi.mock("../../services/migration", () => ({
  exportMigration: vi.fn(),
  selectMigrationFile: vi.fn(),
  previewMigrationPackage: vi.fn(),
  importMigrationPackage: vi.fn(),
}))

const preview = {
  path: "C:/pkg.omnimigrate",
  createdAt: "2026-12-24T00:00:00Z",
  appVersion: "2.5.2-test",
  formatVersion: 1,
  includesHistory: true,
  includesRequestContents: false,
  accounts: [
    {
      index: 1,
      name: "旧账号",
      providerId: "builtin_deepseek",
      providerName: "DeepSeek",
      authMethod: "api_key",
      converted: false,
      state: "ready",
    },
    {
      index: 2,
      name: "订阅账号",
      providerId: "builtin_openai",
      providerName: "OpenAI",
      authMethod: "codex_auth_json",
      converted: true,
      state: "duplicate",
    },
  ],
  ready: 1,
  duplicate: 1,
  conflict: 0,
  unsupported: 0,
  tables: [],
  targetHasHistory: false,
  historyWillImport: true,
}

function renderCard() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <I18nProvider>
      <QueryClientProvider client={client}>
        <MigrationCard />
      </QueryClientProvider>
    </I18nProvider>,
  )
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(exportMigration).mockResolvedValue({
    path: "C:/migration.omnimigrate",
    cancelled: false,
    accounts: 2,
    skippedAccounts: 1,
    requestRecords: 5,
    includesHistory: true,
    includesRequestContents: true,
    bytes: 2048,
    warnings: ["account_credential_unavailable"],
  })
  vi.mocked(selectMigrationFile).mockResolvedValue("C:/pkg.omnimigrate")
  vi.mocked(previewMigrationPackage).mockResolvedValue(preview)
  vi.mocked(importMigrationPackage).mockResolvedValue({
    accounts: [{ ...preview.accounts[0], state: "imported" }, preview.accounts[1]],
    imported: 1,
    skipped: 1,
    failed: 0,
    tables: [],
    historyImported: true,
    contentsImported: false,
    contentsSkippedReason: "not_selected",
    agentConnections: 1,
  })
})

it("校验口令后导出并展示结果与跳过提示", async () => {
  const user = userEvent.setup()
  renderCard()
  const passphrase = screen.getByLabelText("迁移口令")
  const confirm = screen.getByLabelText("确认口令")
  await user.type(passphrase, "short")
  await user.type(confirm, "short")
  await user.click(screen.getByRole("button", { name: "导出迁移包" }))
  expect(screen.getByRole("alert")).toHaveTextContent("口令至少需要 12 个字符。")
  expect(exportMigration).not.toHaveBeenCalled()

  await user.clear(passphrase)
  await user.clear(confirm)
  await user.type(passphrase, "123456789012")
  await user.type(confirm, "123456789013")
  await user.click(screen.getByRole("button", { name: "导出迁移包" }))
  expect(screen.getByRole("alert")).toHaveTextContent("两次输入的口令不一致。")
  expect(exportMigration).not.toHaveBeenCalled()

  await user.clear(confirm)
  await user.type(confirm, "123456789012")
  await user.click(screen.getByRole("checkbox", { name: /包含请求正文记录/ }))
  await user.click(screen.getByRole("button", { name: "导出迁移包" }))
  await waitFor(() =>
    expect(exportMigration).toHaveBeenCalledWith({
      passphrase: "123456789012",
      includeRequestContents: true,
      language: "zh",
    }),
  )
  expect(await screen.findByText(/已导出 2 个账号、5 条请求记录/)).toBeInTheDocument()
  expect(screen.getByText(/1 个账号的凭证无法读取/)).toBeInTheDocument()
})

it("选择文件后预览并确认导入，展示转换与跳过状态", async () => {
  const user = userEvent.setup()
  renderCard()
  await user.click(screen.getByRole("button", { name: "选择文件" }))
  expect(screen.getByLabelText<HTMLInputElement>("迁移包文件").value).toBe("C:/pkg.omnimigrate")
  expect(selectMigrationFile).toHaveBeenCalledWith("zh")
  await user.type(screen.getByLabelText("迁移包口令"), "123456789012")
  await user.click(screen.getByRole("button", { name: "预览迁移包" }))
  await waitFor(() =>
    expect(previewMigrationPackage).toHaveBeenCalledWith("C:/pkg.omnimigrate", "123456789012"),
  )
  expect(await screen.findByText(/可导入 1 个，重复跳过 1 个/)).toBeInTheDocument()
  expect(screen.getByText(/转为网关自管登录/)).toBeInTheDocument()
  expect(screen.getByText(/已有账号，跳过/)).toBeInTheDocument()
  expect(screen.getByText("迁移包不包含请求正文记录。")).toBeInTheDocument()
  expect(importMigrationPackage).not.toHaveBeenCalled()
  await user.click(screen.getByRole("button", { name: "确认导入" }))
  await waitFor(() =>
    expect(importMigrationPackage).toHaveBeenCalledWith("C:/pkg.omnimigrate", "123456789012"),
  )
  expect(await screen.findByText(/已导入 1 个账号，跳过 1 个，失败 0 个/)).toBeInTheDocument()
  expect(screen.getByText(/用量历史已导入/)).toBeInTheDocument()
})

it("口令错误显示固定提示，不泄露后端原始错误", async () => {
  const user = userEvent.setup()
  vi.mocked(previewMigrationPackage).mockRejectedValue(new Error("migration: invalid_package"))
  renderCard()
  await user.type(screen.getByLabelText("迁移包文件"), "C:/bad.omnimigrate")
  await user.type(screen.getByLabelText("迁移包口令"), "123456789012")
  await user.click(screen.getByRole("button", { name: "预览迁移包" }))
  expect(await screen.findByRole("alert")).toHaveTextContent("口令错误或迁移包已损坏。")
  expect(screen.queryByText(/invalid_package/)).not.toBeInTheDocument()
})
