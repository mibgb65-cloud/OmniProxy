package wails

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// bindMigrationDialogs installs native save/open dialogs for migration packages.
func (s *AppService) bindMigrationDialogs(app *application.App, window application.Window) {
	s.selectMigrationExport = func(language string) (string, error) {
		title := "Export OmniProxy migration package"
		if language == "zh" {
			title = "导出 OmniProxy 迁移包"
		}
		path, err := app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{Title: title}).
			SetFilename("omniproxy-migration-"+time.Now().Format("20060102-150405")+".omnimigrate").
			AddFilter("OmniProxy migration package", "*.omnimigrate").AllowsOtherFileTypes(false).
			CanCreateDirectories(true).AttachToWindow(window).PromptForSingleSelection()
		if err != nil && err.Error() == "cancelled by user" {
			return "", nil
		}
		return path, err
	}
	s.selectMigrationImport = func(language string) (string, error) {
		title := "Import OmniProxy migration package"
		if language == "zh" {
			title = "导入 OmniProxy 迁移包"
		}
		path, err := app.Dialog.OpenFile().SetTitle(title).
			AddFilter("OmniProxy migration package", "*.omnimigrate").
			CanChooseFiles(true).CanChooseDirectories(false).AllowsOtherFileTypes(false).
			AttachToWindow(window).PromptForSingleSelection()
		if err != nil && err.Error() == "cancelled by user" {
			return "", nil
		}
		return path, err
	}
}
