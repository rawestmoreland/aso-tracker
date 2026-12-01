package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Stores a Markdown copy of each report (reports.markdown) so the web page can
// offer "Copy Markdown" for pasting into an LLM. public_reports exposes it next
// to the view; it holds the same facts the view already shows, plus the full
// keyword table.
//
// Existing reports are backfilled at startup by report.BackfillMarkdown (not
// here: the report package's tests run these migrations, so importing it would
// be a cycle).
func init() {
	m.Register(func(app core.App) error {
		reports, err := app.FindCollectionByNameOrId("reports")
		if err != nil {
			return err
		}
		reports.Fields.Add(&core.TextField{Name: "markdown", Max: 1 << 20})
		if err := app.Save(reports); err != nil {
			return err
		}

		v, err := app.FindCollectionByNameOrId("public_reports")
		if err != nil {
			return err
		}
		v.ViewQuery = "SELECT id, slug, subject, created, view, markdown FROM reports"
		return app.Save(v)
	}, func(app core.App) error {
		if v, err := app.FindCollectionByNameOrId("public_reports"); err == nil {
			v.ViewQuery = "SELECT id, slug, subject, created, view FROM reports"
			if err := app.Save(v); err != nil {
				return err
			}
		}
		reports, err := app.FindCollectionByNameOrId("reports")
		if err != nil {
			return nil
		}
		reports.Fields.RemoveByName("markdown")
		return app.Save(reports)
	})
}
