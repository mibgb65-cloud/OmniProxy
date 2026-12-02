import { useTranslation } from "react-i18next"
import { SelectField } from "../../components/ui/select-field"
import type { RoutingMode } from "../../services/routing"

/**
 * 路由模式选择：聚合模式把不同服务商的同名模型合并成一行，由网关切换服务商；
 * 独立模式让每个服务商的模型各自成为一行，客户端可见 ID 带 `(服务商名)`。
 */
export function RoutingModeSelect({
  mode,
  disabled,
  pending,
  onChange,
}: {
  mode: RoutingMode
  disabled: boolean
  pending: boolean
  onChange: (mode: RoutingMode) => void
}) {
  const { t } = useTranslation()
  return (
    <div className="bg-muted/40 min-w-0 space-y-2 rounded-lg border p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm font-medium">{t("routing.mode.label")}</span>
        <SelectField
          className="w-52"
          aria-label={t("routing.mode.label")}
          value={mode}
          disabled={disabled}
          onValueChange={(value) => {
            if (value === "aggregate" || value === "independent") onChange(value)
          }}
          options={[
            { value: "aggregate", label: t("routing.mode.aggregate") },
            { value: "independent", label: t("routing.mode.independent") },
          ]}
        />
      </div>
      <p className="text-muted-foreground text-xs leading-5">
        {t(mode === "independent" ? "routing.mode.independentHint" : "routing.mode.aggregateHint")}
      </p>
      {pending ? (
        <p role="status" className="text-muted-foreground text-xs">
          {t("routing.mode.saving")}
        </p>
      ) : null}
    </div>
  )
}
