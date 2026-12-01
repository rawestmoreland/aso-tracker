package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Markdown is the report as plain Markdown, meant to be pasted into an LLM
// (e.g. to plan App Store metadata changes). Like the email, it is built from
// the resolved view, so every figure comes from the data, not model text.
// The snapshot, when given, adds a table of every tracked keyword and the
// competitor scoreboard; pass nil when only the stored view is available.
func renderMarkdown(v view, s *Snapshot) string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }

	w("# The Weekly Climb: %s (%s)\n", v.AppName, v.Week)
	w("> Weekly App Store keyword-ranking report for **%s**. Ranks are positions in App Store search results "+
		"for each keyword in one storefront (country); #1 is the top result and \"200+\" means not in the top 200. "+
		"Changes compare today with the start of the report week; ▲ means the app moved up. "+
		"Visibility is a 0–100 score averaged over all tracked keywords (#1 = 100, outside the top 100 = 0).\n", v.AppName)

	w("**Mood:** %s\n", v.Mood.Label)
	w("## %s\n", mdLine(v.Headline))
	w("%s\n", v.Intro)

	w("## Scoreboard\n")
	w("| Metric | Value | Change vs. last week |")
	w("|---|---|---|")
	for _, t := range v.Tiles {
		w("| %s (%s) | %s | %s |", cell(t.Label), cell(t.Sub), cell(t.Value), cell(t.Delta.Text))
	}
	b.WriteString("\n")
	if v.ScoreNote != "" {
		w("%s\n", v.ScoreNote)
	}

	if len(v.Countries) > 0 {
		w("## By country\n")
		w("| Country | Keywords | Visibility | Change | Top 10 | Top 3 |")
		w("|---|---|---|---|---|---|")
		for _, c := range v.Countries {
			w("| %s | %d | %.1f | %s | %d | %d |", c.Country, c.Keywords, c.Visibility, cell(c.Change.Text), c.Top10, c.Top3)
		}
		b.WriteString("\n")
	}

	if len(v.Highlights) > 0 {
		w("## Highlights\n")
		for _, h := range v.Highlights {
			w("### %s (%s)\n", mdLine(h.Title), h.Kind)
			w("%s\n", h.Body)
			if h.Row != nil {
				w("- %s\n", rowLine(*h.Row))
			}
		}
	}

	for _, sec := range []sectionView{v.Climbers, v.Fallers} {
		if len(sec.Rows) == 0 {
			continue
		}
		w("## %s\n", sec.Title)
		if sec.Intro != "" {
			w("%s\n", sec.Intro)
		}
		w("| Keyword | Country | Rank | Change | Detail | Note |")
		w("|---|---|---|---|---|---|")
		for _, r := range sec.Rows {
			w("| %s | %s | %s | %s | %s | %s |", cell(r.Term), r.Country, r.Rank, cell(r.Change.Text), cell(r.Detail), cell(r.Comment))
		}
		b.WriteString("\n")
	}

	if v.RivalTitle != "" || v.RivalBody != "" || len(v.Callouts) > 0 {
		title := v.RivalTitle
		if title == "" {
			title = "Competitors"
		}
		w("## %s\n", mdLine(title))
		if v.RivalBody != "" {
			w("%s\n", v.RivalBody)
		}
		for _, c := range v.Callouts {
			line := fmt.Sprintf("- **%s:** %s", mdLine(c.App), mdLine(c.Note))
			if c.Row != nil {
				line += " (" + rowLine(*c.Row) + ")"
			}
			w("%s", line)
		}
		if len(v.Callouts) > 0 {
			b.WriteString("\n")
		}
	}

	if len(v.Quests) > 0 {
		w("## Recommended actions\n")
		for _, q := range v.Quests {
			w("### %d. %s\n", q.N, mdLine(q.Title))
			w("- **Impact:** %s", q.Impact)
			w("- **Effort:** %s", q.Effort)
			w("- **Why:** %s", mdLine(q.Why))
			w("- **How:** %s", mdLine(q.How))
			if len(q.Rows) > 0 {
				w("- **Keywords:**")
				for _, r := range q.Rows {
					w("  - %s", rowLine(r))
				}
			}
			b.WriteString("\n")
		}
	}

	if s != nil {
		writeRivalTable(&b, s)
		writeKeywordTable(&b, s)
	}

	if v.SignOff != "" {
		w("---\n\n%s\n", v.SignOff)
	}
	w("_%s_", v.Footer)
	return b.String()
}

func writeRivalTable(b *strings.Builder, s *Snapshot) {
	if len(s.Rivals) == 0 {
		return
	}
	w := func(format string, a ...any) { fmt.Fprintf(b, format+"\n", a...) }
	w("## Competitor scoreboard\n")
	w("| App | Keywords | Visibility | Change | Top 10 | Top 3 | Ranked (top 200) | Avg rank when ranked |")
	w("|---|---|---|---|---|---|---|---|")
	for _, o := range append([]Overview{s.Me}, s.Rivals...) {
		name := cell(o.App)
		if o.IsMine {
			name = "**" + name + "** (you)"
		}
		w("| %s | %d | %.1f | %s | %d | %d | %d | %.1f |", name, o.Keywords, o.Visibility,
			cell(visibilityChip(o.VisibilityChange).Text), o.Now.Top10, o.Now.Top3, o.Now.Ranked, o.AvgRank)
	}
	b.WriteString("\n")
}

// writeKeywordTable lists every tracked keyword, so the reader (or an LLM)
// sees the whole picture, not just the keywords the report chose to feature.
func writeKeywordTable(b *strings.Builder, s *Snapshot) {
	if len(s.Facts) == 0 {
		return
	}
	facts := make([]KeywordFact, 0, len(s.Facts))
	for _, f := range s.Facts {
		facts = append(facts, f)
	}
	sort.Slice(facts, func(i, j int) bool {
		a, c := facts[i], facts[j]
		if a.Country != c.Country {
			return a.Country < c.Country
		}
		if effective(a.Rank) != effective(c.Rank) {
			return effective(a.Rank) < effective(c.Rank)
		}
		return a.Term < c.Term
	})

	w := func(format string, a ...any) { fmt.Fprintf(b, format+"\n", a...) }
	w("## All tracked keywords\n")
	w("Every keyword tracked for %s, by country then current rank.\n", s.Mine.Name)
	w("| Keyword | Country | Rank now | Rank %d days ago | Change | Best competitor |", s.Days)
	w("|---|---|---|---|---|---|")
	for _, f := range facts {
		r := rowFor(f)
		prev := "–"
		if f.PrevRank != nil {
			prev = rankText(*f.PrevRank)
		}
		rival := "–"
		if f.BestRival != nil {
			rival = fmt.Sprintf("%s %s", cell(f.BestRival.App), rankText(f.BestRival.Rank))
		}
		w("| %s | %s | %s | %s | %s | %s |", cell(f.Term), r.Country, r.Rank, prev, cell(r.Change.Text), rival)
	}
	b.WriteString("\n")
}

// rowLine is one keyword in prose: `term` (US): #3, ▲ 9, from #12 · …
func rowLine(r rowView) string {
	s := fmt.Sprintf("`%s` (%s): %s, %s, %s", strings.ReplaceAll(r.Term, "`", "'"), r.Country, r.Rank, r.Change.Text, r.Detail)
	if r.Comment != "" {
		s += ". " + mdLine(r.Comment)
	}
	return s
}

// mdLine collapses whitespace so a value stays on its line (list item, heading).
func mdLine(s string) string { return oneLine(s) }

// cell makes a value safe inside a Markdown table cell.
func cell(s string) string { return strings.ReplaceAll(oneLine(s), "|", `\|`) }

// MarkdownFromView renders Markdown from a stored `reports.view` JSON. It is
// used to backfill reports generated before Markdown was stored; without the
// snapshot it omits the full keyword and competitor tables.
func MarkdownFromView(viewJSON []byte) (string, error) {
	var v view
	if err := json.Unmarshal(viewJSON, &v); err != nil {
		return "", err
	}
	if v.Version == 0 || v.AppName == "" {
		return "", fmt.Errorf("not a report view")
	}
	return renderMarkdown(v, nil), nil
}

// BackfillMarkdown gives reports stored before Markdown existed a copy built
// from their stored view. It only touches rows with no Markdown, so it is
// cheap to run at every startup.
func BackfillMarkdown(app core.App) error {
	var rows []struct {
		ID   string `db:"id"`
		View string `db:"view"`
	}
	err := app.DB().NewQuery("SELECT id, view FROM reports WHERE (markdown = '' OR markdown IS NULL) " +
		"AND view IS NOT NULL AND view != '' AND view != 'null'").All(&rows)
	if err != nil {
		return err
	}
	for _, r := range rows {
		md, err := MarkdownFromView([]byte(r.View))
		if err != nil {
			continue // an old or odd view; the page just won't offer a copy
		}
		if _, err := app.DB().NewQuery("UPDATE reports SET markdown = {:md} WHERE id = {:id}").
			Bind(map[string]any{"md": md, "id": r.ID}).Execute(); err != nil {
			return err
		}
	}
	return nil
}
