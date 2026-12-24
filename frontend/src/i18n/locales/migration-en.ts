export const migrationEn = {
  "migration.title": "Move to a new computer",
  "migration.description":
    "Import the migration package on the new computer to keep accounts, sign-ins and settings without logging in again.",
  "migration.security":
    "The package is encrypted with a passphrase and contains credentials equivalent to plaintext. Use a strong passphrase, delete the package after importing, and avoid using the same subscription accounts on both computers at once.",
  "migration.export.title": "Export package (old computer)",
  "migration.export.description":
    "Exports account credentials, all settings and usage history. Logs, caches and applied client configurations are not included.",
  "migration.export.passphrase": "Migration passphrase",
  "migration.export.confirm": "Confirm passphrase",
  "migration.export.placeholder": "At least 12 characters",
  "migration.export.includeContents": "Include saved request bodies (larger; off by default)",
  "migration.export.submit": "Export package",
  "migration.export.exporting": "Exporting…",
  "migration.export.mismatch": "The passphrases do not match.",
  "migration.export.tooShort": "The passphrase needs at least 12 characters.",
  "migration.export.result":
    "Exported {{accounts}} accounts and {{records}} request records ({{bytes}}).",
  "migration.export.skipped": "{{count}} accounts had unreadable credentials and were left out.",
  "migration.export.error":
    "Export failed. Check that the destination folder is writable and try again.",
  "migration.import.title": "Import package (new computer)",
  "migration.import.description":
    "Preview before confirming. Import merges data and skips duplicate accounts without overwriting existing ones.",
  "migration.import.file": "Migration package",
  "migration.import.passphrase": "Package passphrase",
  "migration.import.placeholder": "Choose or enter a .omnimigrate file path",
  "migration.import.browse": "Choose file",
  "migration.import.preview": "Preview package",
  "migration.import.reading": "Reading…",
  "migration.import.confirm": "Import package",
  "migration.import.importing": "Importing…",
  "migration.import.summary":
    "{{ready}} ready, {{duplicate}} duplicate skipped, {{conflict}} conflict skipped, {{unsupported}} unsupported.",
  "migration.import.history": "Includes usage and request history.",
  "migration.import.historySkippedTarget":
    "This computer already has usage history, so history will be skipped during import.",
  "migration.import.noContents": "The package does not include saved request bodies.",
  "migration.import.result":
    "Imported {{imported}} accounts, skipped {{skipped}}, failed {{failed}}.",
  "migration.import.entries": "Account import preview",
  "migration.import.error": "Unable to read or import the package. Check the file and passphrase.",
  "migration.import.wrongPassphrase": "The passphrase is wrong or the package is damaged.",
  "migration.import.invalidPassphrase": "The passphrase needs at least 12 characters.",
  "migration.import.unsupportedVersion":
    "The package is newer than this app. Update OmniProxy first.",
  "migration.import.fileRequired": "Choose a migration package file.",
  "migration.import.failed": "Import failed. Changes were rolled back; please try again.",
  "migration.import.historyResult": "Usage history imported",
  "migration.import.historySkipped": "Usage history not imported",
  "migration.import.contentsResult": "Request bodies imported",
  "migration.import.contentsSkipped": "Request bodies not imported",
  "migration.converted": "Converted to gateway-managed sign-in",
  "migration.state.ready": "Ready",
  "migration.state.duplicate": "Already present; skipped",
  "migration.state.conflict": "Account ID conflict; skipped",
  "migration.state.unsupported": "Unsupported; skipped",
  "migration.state.imported": "Imported",
  "migration.state.failed": "Failed",
}
