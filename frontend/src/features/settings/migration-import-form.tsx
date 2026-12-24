import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Button } from "../../components/ui/button"
import { Input } from "../../components/ui/input"
import { useMigration } from "./use-migration"

const MIN_PASSPHRASE_LENGTH = 12
const entryStateKeys = {
  ready: "migration.state.ready",
  duplicate: "migration.state.duplicate",
  conflict: "migration.state.conflict",
  unsupported: "migration.state.unsupported",
  imported: "migration.state.imported",
  failed: "migration.state.failed",
} as const

export function MigrationImportForm() {
  const { t, i18n } = useTranslation()
  const { selectFile, preview, apply } = useMigration()
  const [path, setPath] = useState("")
  const [passphrase, setPassphrase] = useState("")
  const [error, setError] = useState("")
  const language = i18n.resolvedLanguage === "zh" ? "zh" : "en"
  const busy = selectFile.isPending || preview.isPending || apply.isPending

  const changePath = (value: string) => {
    setPath(value)
    setError("")
    preview.reset()
    apply.reset()
  }

  const errorMessage = (raw?: string) => {
    if (!raw) return ""
    if (raw.includes("invalid_passphrase")) return t("migration.import.invalidPassphrase")
    if (raw.includes("unsupported_version")) return t("migration.import.unsupportedVersion")
    if (raw.includes("invalid_package")) return t("migration.import.wrongPassphrase")
    if (raw.includes("unavailable")) return t("migration.import.failed")
    return t("migration.import.error")
  }

  const runPreview = () => {
    if (path.trim() === "" || passphrase.trim().length < MIN_PASSPHRASE_LENGTH) {
      setError(
        path.trim() === "" ? t("migration.import.fileRequired") : t("migration.export.tooShort"),
      )
      return
    }
    setError("")
    apply.reset()
    preview.mutate(
      { path: path.trim(), passphrase },
      { onError: (failure) => setError(errorMessage(failure.message)) },
    )
  }

  const runImport = () => {
    const previewData = preview.data
    if (!previewData) return
    apply.mutate(
      { path: previewData.path, passphrase },
      { onError: (failure) => setError(errorMessage(failure.message)) },
    )
  }

  const previewData = preview.data
  const result = apply.data

  return (
    <div className="space-y-3">
      <div>
        <h3 className="text-sm font-medium">{t("migration.import.title")}</h3>
        <p className="text-muted-foreground text-xs">{t("migration.import.description")}</p>
      </div>
      <div className="space-y-2">
        <label className="text-xs" htmlFor="migration-import-file">
          {t("migration.import.file")}
        </label>
        <div className="flex flex-wrap gap-2">
          <Input
            id="migration-import-file"
            className="min-w-0 flex-1 font-mono text-xs"
            value={path}
            disabled={busy}
            placeholder={t("migration.import.placeholder")}
            onChange={(event) => changePath(event.target.value)}
          />
          <Button
            variant="outline"
            size="sm"
            disabled={busy}
            onClick={() =>
              selectFile.mutate(language, {
                onSuccess: (selected) => {
                  if (selected) changePath(selected)
                },
                onError: () => setError(t("migration.import.error")),
              })
            }
          >
            {t("migration.import.browse")}
          </Button>
        </div>
      </div>
      <div className="space-y-1">
        <label className="text-xs" htmlFor="migration-import-passphrase">
          {t("migration.import.passphrase")}
        </label>
        <Input
          id="migration-import-passphrase"
          type="password"
          autoComplete="off"
          value={passphrase}
          disabled={busy}
          placeholder={t("migration.export.placeholder")}
          onChange={(event) => {
            setPassphrase(event.target.value)
            setError("")
            preview.reset()
            apply.reset()
          }}
        />
      </div>
      <div className="flex flex-wrap gap-2">
        <Button size="sm" variant="outline" disabled={busy} onClick={runPreview}>
          {preview.isPending ? t("migration.import.reading") : t("migration.import.preview")}
        </Button>
      </div>
      {previewData ? (
        <div className="space-y-2">
          <p role="status" className="text-xs">
            {t("migration.import.summary", {
              ready: previewData.ready,
              duplicate: previewData.duplicate,
              conflict: previewData.conflict,
              unsupported: previewData.unsupported,
            })}
          </p>
          {previewData.includesHistory ? (
            <p className="text-muted-foreground text-xs">
              {previewData.targetHasHistory
                ? t("migration.import.historySkippedTarget")
                : t("migration.import.history")}
            </p>
          ) : null}
          {!previewData.includesRequestContents ? (
            <p className="text-muted-foreground text-xs">{t("migration.import.noContents")}</p>
          ) : null}
          {previewData.accounts.length > 0 ? (
            <ul
              className="max-h-64 space-y-2 overflow-y-auto rounded-lg border p-3 text-xs"
              aria-label={t("migration.import.entries")}
            >
              {previewData.accounts.map((entry) => (
                <li key={entry.index} className="flex flex-wrap justify-between gap-x-3 gap-y-1">
                  <span className="min-w-0 break-all">
                    {entry.name}{" "}
                    <span className="text-muted-foreground">({entry.providerName})</span>
                  </span>
                  <span className="text-muted-foreground">
                    {entry.converted ? `${t("migration.converted")} · ` : ""}
                    {t(
                      entryStateKeys[entry.state as keyof typeof entryStateKeys] ??
                        "migration.state.unsupported",
                    )}
                  </span>
                </li>
              ))}
            </ul>
          ) : null}
          <Button size="sm" disabled={busy} onClick={runImport}>
            {apply.isPending ? t("migration.import.importing") : t("migration.import.confirm")}
          </Button>
        </div>
      ) : null}
      {result ? (
        <div className="space-y-1 text-xs" role="status">
          <p>
            {t("migration.import.result", {
              imported: result.imported,
              skipped: result.skipped,
              failed: result.failed,
            })}
          </p>
          <p className="text-muted-foreground">
            {result.historyImported
              ? t("migration.import.historyResult")
              : t("migration.import.historySkipped")}
            {" · "}
            {result.contentsImported
              ? t("migration.import.contentsResult")
              : t("migration.import.contentsSkipped")}
          </p>
        </div>
      ) : null}
      {error || preview.isError || apply.isError ? (
        <p role="alert" className="text-destructive text-xs">
          {error ||
            errorMessage(preview.error?.message) ||
            errorMessage(apply.error?.message) ||
            t("migration.import.error")}
        </p>
      ) : null}
    </div>
  )
}
