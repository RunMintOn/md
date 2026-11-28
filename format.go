package main

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// formatCommand is a Markdown marker the Format menu adds or removes.
type formatCommand int

const (
	formatBold formatCommand = iota
	formatItalic
	formatStrike
	formatCode
	formatLink
	formatHeading1
	formatHeading2
	formatHeading3
	formatHeading4
	formatHeading5
	formatHeading6
	formatParagraph
	formatBullet
	formatNumbered
	formatTask
	formatQuote
)

// format applies a Markdown marker to the selection, in the views whose
// source is editable. The buffer change is one step of undo.
func (a *application) format(cmd formatCommand) {
	t := a.active
	if t == nil || t.doc == nil {
		return
	}
	if !t.doc.isMarkdown() {
		a.error(errors.New("Formatting applies to Markdown documents."))
		return
	}
	if t.mode == previewMode {
		a.error(errors.New("Switch to Source, Mixed or Split to format."))
		return
	}
	st := &t.doc.source
	var changed bool
	switch cmd {
	case formatBold:
		changed = toggleInline(st, "**")
	case formatItalic:
		changed = toggleInline(st, "*")
	case formatStrike:
		changed = toggleInline(st, "~~")
	case formatCode:
		changed = toggleInline(st, "`")
	case formatLink:
		changed = insertLink(st)
	case formatHeading1, formatHeading2, formatHeading3, formatHeading4, formatHeading5, formatHeading6:
		changed = toggleHeading(st, int(cmd-formatHeading1)+1)
	case formatParagraph:
		changed = clearHeading(st)
	case formatBullet:
		changed = toggleLineStyle(st, bulletStyle)
	case formatNumbered:
		changed = toggleLineStyle(st, numberedStyle)
	case formatTask:
		changed = toggleLineStyle(st, taskStyle)
	case formatQuote:
		changed = toggleLineStyle(st, quoteStyle)
	}
	if changed {
		a.update()
	}
}

// toggleInline wraps each selection in mark, or takes the mark off when it
// is already there. An empty selection gets the pair with the caret between.
func toggleInline(st *editor.State, mark string) bool {
	snap := st.Buffer.Snapshot()
	var edits []editor.Edit
	var next []editor.Selection
	for _, s := range st.Selections() {
		from, to := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
		if from < 0 || to > snap.Len() {
			continue
		}
		if from == to {
			edits = append(edits, editor.Edit{Start: from, End: from, Text: mark + mark})
			at := from + len(mark)
			next = append(next, editor.Selection{Anchor: at, Head: at})
			continue
		}
		wrapped := from >= len(mark) && to+len(mark) <= snap.Len() &&
			snap.Slice(from-len(mark), from) == mark && snap.Slice(to, to+len(mark)) == mark
		if wrapped {
			edits = append(edits,
				editor.Edit{Start: from - len(mark), End: from},
				editor.Edit{Start: to, End: to + len(mark)})
			next = append(next, editor.Selection{Anchor: from - len(mark), Head: to - len(mark)})
			continue
		}
		edits = append(edits,
			editor.Edit{Start: from, End: from, Text: mark},
			editor.Edit{Start: to, End: to, Text: mark})
		next = append(next, editor.Selection{Anchor: from + len(mark), Head: to + len(mark)})
	}
	if len(edits) == 0 {
		return false
	}
	st.Buffer.Edit(edits...)
	st.SetSelections(next...)
	return true
}

var urlPattern = regexp.MustCompile(`^(?:https?|ftp)://\S+$`)

// insertLink turns the selection into a link and selects the part to type
// next: the address for text, the text for an address.
func insertLink(st *editor.State) bool {
	snap := st.Buffer.Snapshot()
	s := st.Selection()
	from, to := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
	if from < 0 || to > snap.Len() {
		return false
	}
	label, target := "text", "url"
	if from != to && urlPattern.MatchString(snap.Slice(from, to)) {
		target = snap.Slice(from, to)
	}
	if from != to && target == "url" {
		label = snap.Slice(from, to)
	}
	value := "[" + label + "](" + target + ")"
	st.Buffer.Edit(editor.Edit{Start: from, End: to, Text: value})
	start, size := from+1+len(label)+2, len(target)
	if label == "text" {
		start, size = from+1, len(label)
	}
	st.SetSelections(editor.Selection{Anchor: start, Head: start + size})
	return true
}

// lineStyle is a marker that starts a line, such as a heading or a list.
type lineStyle struct {
	matches func(body string) bool
	strip   func(body string) string
	apply   func(indent, body string) string
}

var (
	headingPattern  = regexp.MustCompile(`^#{1,6}\s+`)
	numberedPattern = regexp.MustCompile(`^\d+[.)]\s+`)
)

func hasPrefixAny(body string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(body, p) {
			return true
		}
	}
	return false
}

var bulletStyle = lineStyle{
	matches: func(body string) bool { return hasPrefixAny(body, "- ", "* ", "+ ") },
	strip:   func(body string) string { return body[2:] },
	apply:   func(indent, body string) string { return indent + "- " + body },
}

var numberedStyle = lineStyle{
	matches: func(body string) bool { return numberedPattern.MatchString(body) },
	strip:   func(body string) string { return numberedPattern.ReplaceAllString(body, "") },
	apply:   func(indent, body string) string { return indent + "1. " + body },
}

var taskStyle = lineStyle{
	matches: func(body string) bool {
		return hasPrefixAny(body, "- [ ] ", "- [x] ", "* [ ] ", "* [x] ", "+ [ ] ", "+ [x] ")
	},
	strip: func(body string) string {
		if len(body) < 6 {
			return body
		}
		return body[6:]
	},
	apply: func(indent, body string) string { return indent + "- [ ] " + body },
}

var quoteStyle = lineStyle{
	matches: func(body string) bool { return strings.HasPrefix(body, ">") },
	strip:   func(body string) string { return strings.TrimPrefix(strings.TrimPrefix(body, ">"), " ") },
	apply:   func(indent, body string) string { return indent + "> " + body },
}

// toggleLineStyle adds the marker to every selected line, or takes it off
// when all of them already carry it.
func toggleLineStyle(st *editor.State, style lineStyle) bool {
	return rewriteSelectedLines(st, style.matches, func(indent, body string, remove bool) string {
		if remove {
			return indent + style.strip(body)
		}
		return style.apply(indent, body)
	})
}

// toggleHeading sets every selected line to a level, or clears that level
// when all of them already have it.
func toggleHeading(st *editor.State, level int) bool {
	marks := strings.Repeat("#", level) + " "
	return rewriteSelectedLines(st, func(body string) bool {
		return strings.HasPrefix(body, marks)
	}, func(indent, body string, remove bool) string {
		body = headingPattern.ReplaceAllString(body, "")
		if remove {
			return indent + body
		}
		return indent + marks + body
	})
}

func clearHeading(st *editor.State) bool {
	return rewriteSelectedLines(st, func(string) bool { return false }, func(indent, body string, _ bool) string {
		return indent + headingPattern.ReplaceAllString(body, "")
	})
}

// rewriteSelectedLines reads each selected line, decides with mark whether
// all of them already carry the marker, and writes the lines back in one
// step of undo. The selection stays on the same lines.
func rewriteSelectedLines(st *editor.State, mark func(body string) bool, write func(indent, body string, remove bool) string) bool {
	snap := st.Buffer.Snapshot()
	if snap.Len() == 0 {
		return false
	}
	spans := selectedLineSpans(snap, st.Selections())
	if len(spans) == 0 {
		return false
	}
	lines := uniqueLines(spans)
	marked, filled := 0, 0
	for _, line := range lines {
		body := trimIndent(snap.Line(line))
		if body == "" {
			continue
		}
		filled++
		if mark(body) {
			marked++
		}
	}
	remove := filled > 0 && marked == filled
	var edits []editor.Edit
	for _, line := range lines {
		indent, body := splitIndent(snap.Line(line))
		if body == "" {
			continue
		}
		start, end := snap.LineStart(line), snap.LineEnd(line)
		old, next := snap.Slice(start, end), write(indent, body, remove)
		if old == next {
			continue
		}
		// Write only the bytes that differ. Replacing the whole line makes
		// undo map the selection to the end of that line, so the next format
		// lands in the middle of the text.
		head := commonPrefix(old, next)
		tail := commonSuffix(old[head:], next[head:])
		edits = append(edits, editor.Edit{
			Start: start + head, End: end - tail, Text: next[head : len(next)-tail],
		})
	}
	if len(edits) == 0 {
		return false
	}
	st.Buffer.Edit(edits...)
	after := st.Buffer.Snapshot()
	var next []editor.Selection
	for _, span := range spans {
		next = append(next, editor.Selection{
			Anchor: after.LineStart(span.first), Head: after.LineEnd(span.last),
		})
	}
	st.SetSelections(next...)
	return true
}

// commonPrefix gives the length of the start a and b share.
func commonPrefix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// commonSuffix gives the length of the end a and b share, backwards from
// the last byte, kept on a rune boundary so the edit stays valid UTF-8.
func commonSuffix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	for n > 0 && n < len(a) && !utf8.RuneStart(a[len(a)-n]) {
		n--
	}
	return n
}

func trimIndent(line string) string {
	_, body := splitIndent(line)
	return body
}

func splitIndent(line string) (string, string) {
	trimmed := strings.TrimLeft(line, " \t")
	return line[:len(line)-len(trimmed)], trimmed
}

type lineSpan struct{ first, last int }

// selectedLineSpans gives the lines each selection touches. A selection
// ending at the start of a line does not take that line.
func selectedLineSpans(snap editor.Snapshot, sels []editor.Selection) []lineSpan {
	var spans []lineSpan
	for _, s := range sels {
		from, to := min(s.Anchor, s.Head), max(s.Anchor, s.Head)
		from, to = max(0, min(from, snap.Len())), max(0, min(to, snap.Len()))
		if to > from && snap.Pos(to).Col == 0 {
			to--
		}
		spans = append(spans, lineSpan{first: snap.LineOf(from), last: snap.LineOf(to)})
	}
	slices.SortFunc(spans, func(a, b lineSpan) int { return a.first - b.first })
	var merged []lineSpan
	for _, span := range spans {
		if len(merged) > 0 && span.first <= merged[len(merged)-1].last {
			merged[len(merged)-1].last = max(merged[len(merged)-1].last, span.last)
			continue
		}
		merged = append(merged, span)
	}
	return merged
}

func uniqueLines(spans []lineSpan) []int {
	var lines []int
	for _, span := range spans {
		for line := span.first; line <= span.last; line++ {
			if len(lines) == 0 || lines[len(lines)-1] != line {
				lines = append(lines, line)
			}
		}
	}
	return lines
}
