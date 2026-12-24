import { AppService } from "../../bindings/omniproxy/internal/transport/wails"
import type { ExportInput as MigrationExportInput } from "../../bindings/omniproxy/internal/application/migration"
export type {
  AccountEntry as MigrationAccountEntry,
  ExportInput as MigrationExportInput,
  ExportResult as MigrationExportResult,
  Preview as MigrationPreview,
  Result as MigrationResult,
  TableCount as MigrationTableCount,
} from "../../bindings/omniproxy/internal/application/migration"

export function exportMigration(input: MigrationExportInput) {
  return AppService.ExportMigration(input)
}

export function selectMigrationFile(language: string) {
  return AppService.SelectMigrationFile(language)
}

export async function previewMigrationPackage(path: string, passphrase: string) {
  const result = await AppService.PreviewMigrationPackage(path, passphrase)
  return { ...result, accounts: result.accounts ?? [], tables: result.tables ?? [] }
}

export async function importMigrationPackage(path: string, passphrase: string) {
  const result = await AppService.ImportMigrationPackage(path, passphrase)
  return { ...result, accounts: result.accounts ?? [], tables: result.tables ?? [] }
}
