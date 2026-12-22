package hooks

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"ganigeorgiev.com/bugstage/bugstage/ui"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

const ExtraUIExtensionsKey = "bugstageUIExtensions"

// UIExtensions registers the BugStage UI extensions routes to the ServeEvent.Router.
// This is pretty much the same as the builtin PocketBase UI extension bindings.
func UIExtensions(app core.App) {
	if ui.DistDirFS == nil {
		return
	}

	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Priority: 999,
		Func: func(se *core.ServeEvent) error {
			extensions, ok := se.Extra[ExtraUIExtensionsKey].([]core.UIExtension)
			if !ok && se.Extra[ExtraUIExtensionsKey] != nil {
				se.App.Logger().Warn("[BugStage UI extensions] core/ServeEvent.Extra extensions value is not []core.UIExtension")
			}

			uiGroup := se.Router.Group("/@extensions")

			// register static extension routes
			for _, ext := range extensions {
				if ext.Name == "" || ext.FS == nil {
					se.App.Logger().Debug("Invalid UI extension configuration", slog.Any("extension", ext))
					continue
				}

				uiGroup.GET("/"+ext.Name+"/{path...}", apis.Static(ext.FS, false))
			}

			// combine all extensions main.js in one file
			//
			// note: don't cache in memory to allow previewing changes without restart
			uiGroup.GET("/extensions.js", func(re *core.RequestEvent) error {
				buf := new(bytes.Buffer)

				for _, ext := range extensions {
					err := copyExtensionMainjs(buf, ext)
					if err != nil {
						return re.InternalServerError("An error occurred while generating the main.js extension file", err)
					}
				}

				return re.Stream(200, "text/javascript", buf)
			}).Bind(apis.SkipSuccessActivityLog())

			return se.Next()
		},
	})
}

func copyExtensionMainjs(buf *bytes.Buffer, ext core.UIExtension) error {
	f, err := ext.FS.Open("main.js")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // nothing to copy
		}

		return fmt.Errorf("[BugStage UI extension %q] main.js open error: %w", ext.Name, err)
	}
	defer f.Close()

	// wrap in a self-executing function to avoid scope and concatenation issues
	// (the await/async is for top-level await)
	_, _ = buf.WriteString("await (async function(){")

	_, err = io.Copy(buf, f)
	if err != nil {
		return fmt.Errorf("[BugStage UI extension %q] main.js copy error: %w", ext.Name, err)
	}

	_, _ = buf.WriteString("})();")

	return nil
}
