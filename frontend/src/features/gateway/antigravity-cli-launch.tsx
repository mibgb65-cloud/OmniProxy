import { useMutation } from "@tanstack/react-query"
import { Loader2, Terminal } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "../../components/ui/button"
import { launchAntigravityCLI } from "../../services/agents"

export function AntigravityCLILaunch() {
  const { t, i18n } = useTranslation()
  const launch = useMutation({
    mutationFn: () => launchAntigravityCLI(!i18n.resolvedLanguage?.startsWith("zh")),
  })
  const code = String(launch.error?.message ?? launch.error)
    .split("\n", 1)[0]
    ?.replace("agent: ", "")
  const errorKey =
    code === "agy_unavailable"
      ? "agents.antigravityCLIMissing"
      : code === "agy_gateway_stopped"
        ? "agents.antigravityCLIGatewayStopped"
        : code === "no_models"
          ? "agents.antigravityCLINoModels"
          : "agents.antigravityCLILaunchFailed"
  return (
    <div className="flex min-w-0 flex-col gap-2 rounded-xl border p-3">
      <h4 className="text-sm font-medium">{t("agents.antigravityCLITitle")}</h4>
      <p className="text-muted-foreground text-xs leading-5">{t("agents.antigravityCLINote")}</p>
      <Button
        size="sm"
        variant="outline"
        className="w-full"
        disabled={launch.isPending}
        onClick={() => launch.mutate()}
      >
        {launch.isPending ? (
          <Loader2 className="motion-safe:animate-spin" aria-hidden="true" />
        ) : (
          <Terminal aria-hidden="true" />
        )}
        {t("agents.antigravityCLILaunch")}
      </Button>
      {launch.isError ? (
        <p role="alert" className="text-destructive text-xs">
          {t(errorKey)}
        </p>
      ) : launch.data ? (
        <p role="status" className="text-muted-foreground text-xs">
          {t("agents.antigravityCLIOpened")}
        </p>
      ) : null}
    </div>
  )
}
