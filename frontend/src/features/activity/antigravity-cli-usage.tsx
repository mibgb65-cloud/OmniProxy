import { useTranslation } from "react-i18next"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../../components/ui/card"
import { formatTokens, type ClientUsage } from "../../services/activity"

export function AntigravityCLIUsage({ usage }: { usage: ClientUsage }) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage ?? "zh"
  const format = (value: string | number) => formatTokens(String(value), language)
  const { total, cache } = usage
  const input = usage.inputKnown > 0 ? format(total.inputTokens) : "—"
  const output = usage.outputKnown > 0 ? format(total.outputTokens) : "—"
  const tokens = usage.inputKnown > 0 || usage.outputKnown > 0 ? format(total.totalTokens) : "—"
  const cached = cache.knownRequests > 0 ? format(cache.cachedInputTokens) : "—"
  const complete = `${format(total.completeUsage)} / ${format(total.requests)}`
  const metrics = [
    ["activity.agyRequests", format(total.requests)],
    ["activity.agyTotal", tokens],
    ["activity.agyInput", input],
    ["activity.agyOutput", output],
    ["activity.agyCached", cached],
    ["activity.agyComplete", complete],
  ] as const

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("agents.antigravityCLITitle")}</CardTitle>
        <CardDescription>{t("activity.agyUsageScope")}</CardDescription>
      </CardHeader>
      <CardContent>
        <dl className="grid grid-cols-2 gap-4 sm:grid-cols-3 xl:grid-cols-6">
          {metrics.map(([label, value]) => (
            <div key={label} className="min-w-0">
              <dt className="text-muted-foreground text-xs">{t(label)}</dt>
              <dd className="mt-1 font-mono text-lg font-semibold wrap-anywhere tabular-nums">
                {value}
              </dd>
            </div>
          ))}
        </dl>
      </CardContent>
    </Card>
  )
}
