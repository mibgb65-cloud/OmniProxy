import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Button } from "../../components/ui/button"
import { Input } from "../../components/ui/input"
import { formatBytes } from "../../lib/format"
import { useMigration } from "./use-migration"

const MIN_PASSPHRASE_LENGTH = 12

export function MigrationExportForm() {
  const { t, i18n } = useTranslation()
  const { exportPackage } = useMigration()
  const [passphrase, setPassphrase] = useState("")
  const [confirmation, setConfirmation] = useState("")
  const [includeContents, setIncludeContents] = useState(false)
  const [error, setError] = useState("")
  const language = i18n.resolvedLanguage === "zh" ? "zh" : "en"

  const submit = () => {
    if (passphrase.trim().length < MIN_PASSPHRASE_LENGTH) {
      setError(t("migration.export.tooShort"))
      return
    }
    if (passphrase !== confirmation) {
      setError(t("migration.export.mismatch"))
      return
    }
    setError("")
    exportPackage.mutate(
      { passphrase, includeRequestContents: includeContents, language },
      {
        onSuccess: () => {
          setPassphrase("")
          setConfirmation("")
        },
      },
    )
  }

  return (
    <div className="space-y-3">
      <div>
        <h3 className="text-sm font-medium">{t("migration.export.title")}</h3>
        <p className="text-muted-foreground text-xs">{t("migration.export.description")}</p>
      </div>
      <div className="grid gap-2 sm:grid-cols-2">
        <div className="space-y-1">
          <label className="text-xs" htmlFor="migration-export-passphrase">
            {t("migration.export.passphrase")}
          </label>
          <Input
            id="migration-export-passphrase"
            type="password"
            autoComplete="new-password"
            value={passphrase}
            disabled={exportPackage.isPending}
            placeholder={t("migration.export.placeholder")}
            onChange={(event) => {
              setPassphrase(event.target.value)
              setError("")
              exportPackage.reset()
            }}
          />
        </div>
        <div className="space-y-1">
          <label className="text-xs" htmlFor="migration-export-confirm">
            {t("migration.export.confirm")}
          </label>
          <Input
            id="migration-export-confirm"
            type="password"
            autoComplete="new-password"
            value={confirmation}
            disabled={exportPackage.isPending}
            onChange={(event) => {
              setConfirmation(event.target.value)
              setError("")
              exportPackage.reset()
            }}
          />
        </div>
      </div>
      <label className="flex items-center gap-2 text-xs">
        <input
          type="checkbox"
          checked={includeContents}
          disabled={exportPackage.isPending}
          onChange={(event) => setIncludeContents(event.target.checked)}
        />
        {t("migration.export.includeContents")}
      </label>
      <div className="flex flex-wrap items-center gap-3">
        <Button size="sm" disabled={exportPackage.isPending} onClick={submit}>
          {exportPackage.isPending ? t("migration.export.exporting") : t("migration.export.submit")}
        </Button>
        {exportPackage.data && !exportPackage.data.cancelled ? (
          <p role="status" className="text-muted-foreground text-xs">
            {t("migration.export.result", {
              accounts: exportPackage.data.accounts,
              records: exportPackage.data.requestRecords,
              bytes: formatBytes(exportPackage.data.bytes),
            })}
            {exportPackage.data.skippedAccounts > 0
              ? ` ${t("migration.export.skipped", { count: exportPackage.data.skippedAccounts })}`
              : ""}
          </p>
        ) : null}
      </div>
      {error || exportPackage.isError ? (
        <p role="alert" className="text-destructive text-xs">
          {error || t("migration.export.error")}
        </p>
      ) : null}
    </div>
  )
}
