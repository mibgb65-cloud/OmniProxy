import { AppService } from "../../bindings/omniproxy/internal/transport/wails"

export type CodexGatewayMode = "official" | "all"

export async function getCodexGatewayMode(): Promise<CodexGatewayMode> {
  const mode = await AppService.GetCodexGatewayMode()
  if (mode !== "official" && mode !== "all") throw new Error("gateway: invalid_codex_mode")
  return mode
}

export const setCodexGatewayMode = (mode: CodexGatewayMode) => AppService.SetCodexGatewayMode(mode)

export const getCodexSettings = () => AppService.GetCodexSettings()
export const setCodexAccountRotationMode = (mode: string) =>
  AppService.SetCodexAccountRotationMode(mode)
export const setCodexWebSocketEnabled = (enabled: boolean) =>
  AppService.SetCodexWebSocketEnabled(enabled)
export const setCodexQuotaAutoActivation = (enabled: boolean) =>
  AppService.SetCodexQuotaAutoActivation(enabled)
export const getCodexQuotaActivationStatus = () => AppService.GetCodexQuotaActivationStatus()
export type CodexActivationStatus = Awaited<ReturnType<typeof getCodexQuotaActivationStatus>>
