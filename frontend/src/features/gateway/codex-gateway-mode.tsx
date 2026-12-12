import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useId } from "react"
import { useTranslation } from "react-i18next"
import { Button } from "../../components/ui/button"
import { Card, CardContent } from "../../components/ui/card"
import { getCodexGatewayMode, setCodexGatewayMode } from "../../services/codex-settings"

const queryKey = ["codex-gateway-mode"] as const

export function CodexGatewayMode({ editing }: { editing: boolean }) {
  const { t } = useTranslation()
  const id = useId()
  const client = useQueryClient()
  const mode = useQuery({ queryKey, queryFn: getCodexGatewayMode })
  const save = useMutation({
    mutationKey: queryKey,
    mutationFn: setCodexGatewayMode,
    onSuccess: async (_, value) => {
      await client.cancelQueries({ queryKey })
      client.setQueryData(queryKey, value)
      // 先取刷新后的配置版本，再读目录。只改模型列表时配置版本可能保持不变。
      await client.invalidateQueries({ queryKey: ["agent-clients"] })
      await client.invalidateQueries({ queryKey: ["agent-configured-models", "codex"] })
    },
  })
  return (
    <Card className="min-w-0">
      <CardContent className="space-y-3">
        <fieldset
          className="space-y-3 disabled:opacity-60"
          disabled={editing || !mode.isSuccess || mode.isFetching || save.isPending}
          aria-describedby={id}
        >
          <legend className="text-base font-semibold">{t("agents.codexMode.title")}</legend>
          <div className="bg-muted grid grid-cols-2 gap-1 rounded-lg p-1">
            {(["official", "all"] as const).map((value) => (
              <label
                key={value}
                className="text-muted-foreground has-checked:bg-background has-checked:text-foreground has-focus-visible:ring-ring flex min-h-9 cursor-pointer items-center justify-center rounded-md px-2 text-sm font-medium has-checked:shadow-sm has-focus-visible:ring-2 has-disabled:cursor-default"
              >
                <input
                  className="sr-only"
                  type="radio"
                  name={id}
                  value={value}
                  checked={mode.data === value}
                  onChange={() => save.mutate(value)}
                />
                {t(`agents.codexMode.${value}`)}
              </label>
            ))}
          </div>
        </fieldset>
        <div id={id} aria-live="polite" className="text-muted-foreground text-xs leading-5">
          {mode.isError ? (
            <div role="alert" className="flex flex-wrap items-center justify-between gap-2">
              {t("subscription.settings.loadFailed")}
              <Button size="sm" variant="outline" onClick={() => void mode.refetch()}>
                {t("agents.codexMode.retry")}
              </Button>
            </div>
          ) : mode.isPending ? (
            t("agents.loading")
          ) : save.isPending ? (
            t("subscription.settings.saving")
          ) : (
            t(`agents.codexMode.${mode.data}Hint`)
          )}
        </div>
        {save.isError ? (
          <p role="alert" className="text-destructive text-sm">
            {t("subscription.settings.saveFailed")}
          </p>
        ) : null}
      </CardContent>
    </Card>
  )
}
