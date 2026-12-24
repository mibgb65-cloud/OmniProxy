import { useTranslation } from "react-i18next"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../../components/ui/card"
import { MigrationExportForm } from "./migration-export-form"
import { MigrationImportForm } from "./migration-import-form"

export function MigrationCard() {
  const { t } = useTranslation()
  return (
    <Card className="min-w-0 gap-4 rounded-2xl py-4 shadow-none">
      <CardHeader className="px-5">
        <CardTitle className="text-base">{t("migration.title")}</CardTitle>
        <CardDescription>{t("migration.description")}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-5 px-5 text-sm">
        <p className="text-muted-foreground text-xs">{t("migration.security")}</p>
        <MigrationExportForm />
        <div className="border-t pt-4">
          <MigrationImportForm />
        </div>
      </CardContent>
    </Card>
  )
}
