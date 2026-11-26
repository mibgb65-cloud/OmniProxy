import { useId } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { SelectField } from "../../components/ui/select-field"
import { AccountSettingsPopover } from "./account-settings-popover"
import { googleSubscriptionTiers } from "../google/google-subscription-tiers"
import {
  getGoogleSettings,
  setGoogleAccountRotationMode,
  setGooglePreferredSubscriptionTier,
} from "../../services/google-settings"

export function GoogleAccountSettings() {
  const { t } = useTranslation()
  const id = useId()
  const client = useQueryClient()
  const settings = useQuery({
    queryKey: ["google-settings"],
    queryFn: getGoogleSettings,
    retry: false,
  })
  const save = useMutation({
    mutationKey: ["google-settings"],
    mutationFn: (change: { mode: "queue" | "balanced" } | { tier: string }) =>
      "mode" in change
        ? setGoogleAccountRotationMode(change.mode)
        : setGooglePreferredSubscriptionTier(change.tier),
    onSuccess: async (data) => {
      await client.cancelQueries({ queryKey: ["google-settings"] })
      client.setQueryData(["google-settings"], data)
    },
  })
  const disabled = !settings.isSuccess || settings.isFetching || save.isPending
  return (
    <AccountSettingsPopover
      title={t("google.settings.title")}
      closeLabel={t("google.settings.close")}
    >
      <fieldset
        disabled={disabled}
        className="mt-4 space-y-3 rounded-lg border p-3 disabled:opacity-60"
      >
        <legend className="sr-only">{t("subscription.rotation.title")}</legend>
        <h3 aria-hidden="true" className="text-sm font-semibold">
          {t("subscription.rotation.title")}
        </h3>
        <div className="grid grid-cols-2 gap-2">
          {(["queue", "balanced"] as const).map((mode) => (
            <label
              key={mode}
              className="has-checked:border-primary has-checked:bg-primary/5 focus-within:ring-ring/50 flex min-h-11 cursor-pointer items-center justify-center rounded-lg border p-2 text-sm focus-within:ring-2"
            >
              <input
                type="radio"
                name={id}
                value={mode}
                checked={settings.data?.accountRotationMode === mode}
                onChange={() => save.mutate({ mode })}
                className="sr-only"
              />
              {t(`subscription.rotation.${mode}`)}
            </label>
          ))}
        </div>
        <p className="text-muted-foreground text-xs leading-5">
          {t(
            settings.data?.accountRotationMode === "balanced"
              ? "google.rotation.balancedDescription"
              : "google.rotation.queueDescription",
          )}
        </p>
        <p className="text-muted-foreground text-xs leading-5">
          {t("google.rotation.failureHint")}
        </p>
      </fieldset>
      <div className="mt-3 space-y-2 rounded-lg border p-3">
        <label htmlFor={`${id}-tier`} className="text-sm font-semibold">
          {t("google.tier.preference")}
        </label>
        <SelectField
          id={`${id}-tier`}
          aria-describedby={`${id}-tier-hint`}
          value={settings.data?.preferredSubscriptionTier ?? ""}
          disabled={disabled}
          placeholder={t("google.tier.loading")}
          options={[
            { value: "none", label: t("google.tier.noPreference") },
            ...Object.entries(googleSubscriptionTiers).map(([value, label]) => ({ value, label })),
          ]}
          onValueChange={(tier) => save.mutate({ tier })}
        />
        <p id={`${id}-tier-hint`} className="text-muted-foreground text-xs leading-5">
          {t("google.tier.hint")}
        </p>
      </div>
      {settings.isError || save.isError ? (
        <p role="alert" className="text-destructive mt-3 text-sm">
          {t(settings.isError ? "google.settings.loadFailed" : "subscription.settings.saveFailed")}
        </p>
      ) : null}
      {save.isPending ? (
        <p role="status" className="mt-3 text-sm">
          {t("subscription.settings.saving")}
        </p>
      ) : null}
    </AccountSettingsPopover>
  )
}
