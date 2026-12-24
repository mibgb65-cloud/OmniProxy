import { useMutation, useQueryClient } from "@tanstack/react-query"
import type { MigrationExportInput } from "../../services/migration"
import {
  exportMigration,
  importMigrationPackage,
  previewMigrationPackage,
  selectMigrationFile,
} from "../../services/migration"

export function useMigration() {
  const client = useQueryClient()
  // Wrapping keeps the call signatures exact: TanStack Query passes an extra
  // context argument to mutationFn that the service layer must not see.
  const exportPackage = useMutation({
    mutationFn: (input: MigrationExportInput) => exportMigration(input),
  })
  const selectFile = useMutation({
    mutationFn: (language: string) => selectMigrationFile(language),
  })
  const preview = useMutation({
    mutationFn: ({ path, passphrase }: { path: string; passphrase: string }) =>
      previewMigrationPackage(path, passphrase),
  })
  const apply = useMutation({
    mutationFn: ({ path, passphrase }: { path: string; passphrase: string }) =>
      importMigrationPackage(path, passphrase),
    onSuccess: async () => {
      await client.invalidateQueries()
    },
  })
  return { exportPackage, selectFile, preview, apply }
}
