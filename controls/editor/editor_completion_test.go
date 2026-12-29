package editor

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// testCompletionProvider returns a CompletionProvider offering candidates
// (exact Text/Label match) whose name is case-insensitively prefixed by the
// identifier characters immediately before the cursor — a minimal stand-in for
// a host's language-aware provider over the same Editor/provider contract.
func testCompletionProvider(candidates ...string) CompletionProvider {
	return func(req CompletionRequest) ([]CompletionItem, int) {
		lines, row, col := req.Lines, req.Row, req.Col
		if row >= len(lines) {
			return nil, col
		}
		line := lines[row]
		c := core.Clamp(col, 0, len(line))
		start := c
		for start > 0 && core.IsWordRune(line[start-1]) {
			start--
		}
		prefix := strings.ToLower(string(line[start:c]))
		var items []CompletionItem
		for _, cand := range candidates {
			if strings.HasPrefix(strings.ToLower(cand), prefix) {
				items = append(items, CompletionItem{Text: cand, Label: cand})
			}
		}
		return items, start
	}
}

func typeString(e *Editor, s string) {
	for _, r := range s {
		e.HandleKey(tuikittest.Rune(r, tcell.ModNone))
	}
}

func TestEditorCompletionTriggersOnTyping(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers", "Orders", "Products"))

	typeString(e, "Cu")
	if !e.OverlayActive() {
		t.Fatal("expected completion popup open after typing \"Cu\"")
	}
	if len(e.completionItems) != 1 || e.completionItems[0].Text != "Customers" {
		t.Fatalf("completionItems = %+v, want [Customers]", e.completionItems)
	}
}

func TestEditorCompletionNoMatchStaysClosed(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, "Zz")
	if e.OverlayActive() {
		t.Fatal("expected no popup when nothing matches the typed prefix")
	}
}

func TestEditorCompletionCommitReplacesPrefixAndUndoRestores(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, "Cu")
	if !e.OverlayActive() {
		t.Fatal("expected popup open before commit")
	}

	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected popup closed after commit")
	}
	if got := e.Text(); got != "Customers" {
		t.Fatalf("Text() after commit = %q, want %q", got, "Customers")
	}
	if e.cursorCol != len("Customers") {
		t.Fatalf("cursorCol after commit = %d, want %d", e.cursorCol, len("Customers"))
	}

	// A single Ctrl+Z must restore the typed prefix, not the undo entry from
	// before typing began.
	e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
	if got := e.Text(); got != "Cu" {
		t.Fatalf("Text() after undo = %q, want %q", got, "Cu")
	}
}

func TestEditorCompletionTabAlsoCommits(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Products"))

	typeString(e, "Pro")
	e.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
	if got := e.Text(); got != "Products" {
		t.Fatalf("Text() after Tab commit = %q, want %q", got, "Products")
	}
}

func TestEditorCompletionAppendsSeparator(t *testing.T) {
	for _, tt := range []struct{ initial, want string }{
		{"", "SELECT x"},
		{" FROM t", "SELECT xFROM t"},
	} {
		t.Run(tt.initial, func(t *testing.T) {
			e := newTestEditor(tt.initial)
			e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
				return []CompletionItem{{Text: "SELECT", Label: "SELECT", AppendSpace: true}}, 0
			})
			typeString(e, "sel")
			e.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
			e.HandleKey(tuikittest.Rune('x', tcell.ModNone))
			if got := e.Text(); got != tt.want {
				t.Fatalf("Text() = %q, want %q", got, tt.want)
			}
			e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
			e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
			if got := e.Text(); got != "sel"+tt.initial {
				t.Fatalf("undo Text() = %q, want original prefix and suffix", got)
			}
		})
	}
}

func TestEditorCompletionPositionsCursorInCall(t *testing.T) {
	for _, tt := range []struct {
		suffix, text, want string
		offset             int
		replaceAfter       int
	}{
		{"", "AVG()", "AVG(x)", -1, 0},
		{"()", "AVG", "AVG(x)", 1, 0},
		{"\n()", "AVG", "AVG\n(x)", 2, 0},
		{"", "Føø()", "Føø(x)", -1, 0},
		{" SETS", "GROUPING SETS()", "GROUPING SETS(x)", -1, 5},
		{" /*ø*/\nSETS keep", "GROUPING /*ø*/\nSETS()", "GROUPING /*ø*/\nSETS(x) keep", -1, len([]rune(" /*ø*/\nSETS"))},
		{" tail", "AVG()", "AVG(x)", -1, 1000},
		{"()", "AVG", "AVG(x)", 1, -5},
	} {
		t.Run(tt.suffix, func(t *testing.T) {
			e := newTestEditor(tt.suffix)
			e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
				return []CompletionItem{{Text: tt.text, Label: "AVG", CursorOffset: tt.offset, ReplaceAfter: tt.replaceAfter}}, 0
			})
			typeString(e, "av")
			e.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
			typeString(e, "x")
			if got := e.Text(); got != tt.want {
				t.Fatalf("Text() = %q, want %q", got, tt.want)
			}
			e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
			e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
			if got := e.Text(); got != "av"+tt.suffix {
				t.Fatalf("undo Text() = %q, want original prefix and suffix", got)
			}
		})
	}
}

func TestEditorCompletionReplacesBeforePrefixAcrossLines(t *testing.T) {
	for _, tt := range []struct {
		before, suffix, text, want string
		remove                     int
	}{
		{"keep cols ", " tail", "F(cols)", "keep F(cols) tail", len("cols ")},
		{"keep\nøø,\n xx ", " tail", "F(øø,\n xx)", "keep\nF(øø,\n xx) tail", len([]rune("øø,\n xx "))},
		{"old\ntext ", " tail", "F()", "F() tail", 1000},
		{"keep ", " tail", "F()", "keep F() tail", -1},
	} {
		for _, accept := range []tcell.Key{tcell.KeyTab, tcell.KeyEnter} {
			t.Run(tt.before, func(t *testing.T) {
				e := newTestEditor(tt.before + tt.suffix)
				e.HandleKey(tuikittest.Key(tcell.KeyEnd, tcell.ModCtrl))
				for range []rune(tt.suffix) {
					e.HandleKey(tuikittest.Key(tcell.KeyLeft, tcell.ModNone))
				}
				e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
					return []CompletionItem{{Text: tt.text, ReplaceBefore: tt.remove}}, DefaultWordStart(req.Lines[req.Row], req.Col)
				})
				typeString(e, "ro")
				e.HandleKey(tuikittest.Key(accept, tcell.ModNone))
				if got := e.Text(); got != tt.want {
					t.Fatalf("Text() = %q, want %q", got, tt.want)
				}
				typeString(e, "x")
				e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
				e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
				if got := e.Text(); got != tt.before+"ro"+tt.suffix {
					t.Fatalf("undo Text() = %q", got)
				}
				e.HandleKey(tuikittest.Key(tcell.KeyCtrlY, tcell.ModNone))
				if got := e.Text(); got != tt.want {
					t.Fatalf("redo Text() = %q, want %q", got, tt.want)
				}
			})
		}
	}
}

func TestEditorCompletionEscapeDismissesAndSuppresses(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, "Cu")
	if !e.OverlayActive() {
		t.Fatal("expected popup open")
	}

	e.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected popup closed after Escape")
	}

	// Still on the same token: must stay suppressed.
	typeString(e, "s")
	if e.OverlayActive() {
		t.Fatal("expected popup to stay suppressed while still on the same token")
	}

	// Moving to a new token clears the suppression.
	typeString(e, " C")
	if !e.OverlayActive() {
		t.Fatal("expected popup to reopen once the cursor left the suppressed token")
	}
}

func TestEditorCompletionSpaceNeverOpensFromClosedState(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, " ")
	if e.OverlayActive() {
		t.Fatal("expected a bare space to never open the popup from closed")
	}

	// A non-blank character right after still opens it.
	typeString(e, "C")
	if !e.OverlayActive() {
		t.Fatal("expected popup to open once a non-blank character was typed")
	}
}

func TestEditorCompletionEnterNeverOpensOnBlankLine(t *testing.T) {
	e := newTestEditor("Cu")
	e.SetCompletionProvider(testCompletionProvider("Customers"))
	e.cursorCol = len("Cu")

	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected Enter's blank new line to never open the popup")
	}
}

func TestEditorCompletionDotAloneDoesNotOpen(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("objects"))

	typeString(e, "sys")
	e.closeCompletion() // in case typing opened it; test the dot from closed
	typeString(e, ".")
	if e.OverlayActive() {
		t.Fatal("expected '.' alone to not open the popup — only a started word (letter or '[') may")
	}

	// The next word's first letter opens it.
	typeString(e, "o")
	if !e.OverlayActive() {
		t.Fatal("expected popup open once a word started after the '.'")
	}
}

func TestEditorCompletionDigitDoesNotOpen(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, "5")
	if e.OverlayActive() {
		t.Fatal("expected a digit (numeric literal) to not open the popup")
	}
}

// The default trigger opens on a word that starts with a letter or '_' and
// nowhere else; a host language's sigils are its own (SetCompletionTrigger).
func TestEditorCompletionDefaultTrigger(t *testing.T) {
	for _, tc := range []struct {
		typed string
		open  bool
	}{
		{"C", true}, {"_", true}, {"é", true}, {"[", false}, {"#", false}, {"@", false}, {"5", false},
	} {
		e := newTestEditor("")
		e.SetCompletionProvider(testCompletionProvider("Customers", "_x", "éa", "staging"))
		typeString(e, tc.typed)
		if got := e.OverlayActive(); got != tc.open {
			t.Errorf("typing %q: popup open = %v, want %v", tc.typed, got, tc.open)
		}
	}
}

// SetCompletionTrigger replaces the gate a typed character passes, asked with
// the line and the cursor just after the character; nil restores the default.
func TestEditorCompletionCustomTrigger(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("staging"))
	var gotLine string
	var gotCol int
	e.SetCompletionTrigger(func(line []rune, col int) bool {
		gotLine, gotCol = string(line), col
		return line[col-1] == '$'
	})
	typeString(e, "$")
	if !e.OverlayActive() {
		t.Fatal("expected the custom trigger to open the popup on '$'")
	}
	if gotLine != "$" || gotCol != 1 {
		t.Errorf("trigger asked (%q, %d), want (\"$\", 1)", gotLine, gotCol)
	}

	e.SetText("")
	e.SetCompletionTrigger(nil)
	typeString(e, "$")
	if e.OverlayActive() {
		t.Error("with the default trigger restored, '$' opened the popup")
	}
}

// SetWordStart's rule decides the token Escape suppressed the popup on: with a
// rule that counts '-' as part of a word, typing past a '-' stays on the same
// token, where the default rule starts a new one and reopens.
func TestEditorCompletionWordStartRuleScopesSuppression(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rule     func([]rune, int) int
		reopened bool
	}{
		{"default", nil, true},
		{"dash continues a word", func(line []rune, col int) int {
			start := col
			for start > 0 && (line[start-1] == '-' || isDefaultWordRune(line[start-1])) {
				start--
			}
			return start
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTestEditor("")
			e.SetWordStart(tc.rule)
			e.SetCompletionProvider(testCompletionProvider("Customers", "Cu-Customers"))
			typeString(e, "Cu")
			e.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))
			typeString(e, "-C")
			if got := e.OverlayActive(); got != tc.reopened {
				t.Errorf("after Escape then \"-C\": popup open = %v, want %v", got, tc.reopened)
			}
		})
	}
}

func TestDefaultWordStart(t *testing.T) {
	for _, tc := range []struct {
		line string
		col  int
		want int
	}{
		{"SELECT abc", 10, 7},
		{"x.a_b", 5, 2},
		{"12ab", 4, 2},
		{"123", 3, 3},
		{"a b ", 4, 4},
		{"", 0, 0},
		{"été", 3, 0},
	} {
		if got := DefaultWordStart([]rune(tc.line), tc.col); got != tc.want {
			t.Errorf("DefaultWordStart(%q, %d) = %d, want %d", tc.line, tc.col, got, tc.want)
		}
	}
}

func TestEditorCompletionDeleteBackspaceUndoNeverOpenFromClosed(t *testing.T) {
	e := newTestEditor("Cu X")
	e.SetCompletionProvider(testCompletionProvider("Customers"))
	e.cursorCol = 2

	e.HandleKey(tuikittest.Key(tcell.KeyDelete, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected Delete to never open the popup from closed")
	}
	e.HandleKey(tuikittest.Key(tcell.KeyBackspace2, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected Backspace to never open the popup from closed")
	}
	e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected undo to never open the popup from closed")
	}
}

func TestEditorCompletionModifiedKeysNotHijackedWhileOpen(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Aaa", "Aab", "Aac"))

	typeString(e, "Aa")
	if !e.OverlayActive() || e.completionSel != 0 {
		t.Fatalf("popup open = %v sel = %d, want open at 0", e.OverlayActive(), e.completionSel)
	}
	// Ctrl+Up/Down belong to the host (panel resize) or the editor (word
	// ops), never to popup selection.
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModCtrl))
	if e.completionSel != 0 {
		t.Fatalf("completionSel after Ctrl+Down = %d, want 0 (modified keys must fall through)", e.completionSel)
	}
}

func TestEditorCompletionClosesOnSetTextAndFocusLoss(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	typeString(e, "Cu")
	if !e.OverlayActive() {
		t.Fatal("expected popup open")
	}
	e.SetText("SELECT 1")
	if e.OverlayActive() {
		t.Fatal("expected SetText to close the popup")
	}

	typeString(e, " Cu")
	if !e.OverlayActive() {
		t.Fatal("expected popup open again")
	}
	e.Focus(false)
	if e.OverlayActive() {
		t.Fatal("expected losing focus to close the popup")
	}
}

func TestEditorCompletionCtrlSpaceOpensEvenAfterSpace(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers", "Orders"))

	typeString(e, " ")
	if e.OverlayActive() {
		t.Fatal("expected a bare space to not open the popup")
	}
	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if !e.OverlayActive() {
		t.Fatal("expected explicit Ctrl+Space to open the popup regardless of the blank-char gate")
	}
}

func TestEditorCompletionNeverOpensFromPureNavigation(t *testing.T) {
	e := newTestEditor("Customers")
	e.SetCompletionProvider(testCompletionProvider("Customers", "Orders"))
	e.cursorCol = len("Customers")

	for _, k := range []tcell.Key{
		tcell.KeyLeft, tcell.KeyLeft, tcell.KeyRight,
		tcell.KeyHome, tcell.KeyEnd, tcell.KeyUp, tcell.KeyDown,
	} {
		e.HandleKey(tuikittest.Key(k, tcell.ModNone))
		if e.OverlayActive() {
			t.Fatalf("key %v: unexpectedly opened completion from a closed state", k)
		}
	}
}

func TestEditorCompletionReadOnlyNeverOpens(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))
	e.SetReadOnly(true)

	typeString(e, "C")
	if e.OverlayActive() {
		t.Fatal("expected no completion popup in a read-only editor")
	}
}

func TestEditorCompletionCtrlSpaceSingleMatchAutoCommits(t *testing.T) {
	e := newTestEditor("Cu")
	e.SetCompletionProvider(testCompletionProvider("Customers"))
	e.cursorCol = 2

	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if e.OverlayActive() {
		t.Fatal("expected popup NOT to open when Ctrl+Space finds exactly one match")
	}
	if got := e.Text(); got != "Customers" {
		t.Fatalf("Text() = %q, want %q (auto-committed)", got, "Customers")
	}
}

// A Reopen candidate, a qualifier such as "dbo.", asks the provider again once
// committed, by Enter or by Ctrl+Space's single match, so the names after it
// show at once; a plain commit leaves the popup closed.
func TestEditorCompletionReopenAfterCommit(t *testing.T) {
	provider := func(req CompletionRequest) ([]CompletionItem, int) {
		line := string(req.Lines[req.Row][:req.Col])
		if strings.HasSuffix(line, "dbo.") {
			return []CompletionItem{{Text: "Orders", Label: "Orders"}}, req.Col
		}
		start := strings.LastIndexByte(line, ' ') + 1
		return []CompletionItem{{Text: "dbo.", Label: "dbo", Reopen: true}, {Text: "dbx", Label: "dbx"}}, start
	}
	for _, tt := range []struct {
		name string
		key  func(e *Editor)
		pick int
		open bool
	}{
		{"enter", func(e *Editor) { e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone)) }, 0, true},
		{"plain", func(e *Editor) { e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone)) }, 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEditor("")
			e.SetCompletionProvider(provider)
			typeString(e, "FROM d")
			e.completionSel = tt.pick
			tt.key(e)
			if e.OverlayActive() != tt.open {
				t.Fatalf("open = %v after committing %q, want %v", e.OverlayActive(), e.Text(), tt.open)
			}
			if tt.open && (len(e.completionItems) != 1 || e.completionItems[0].Text != "Orders") {
				t.Fatalf("items = %+v, want [Orders]", e.completionItems)
			}
		})
	}
	e := newTestEditor("FROM db")
	e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
		if strings.HasSuffix(string(req.Lines[req.Row][:req.Col]), ".") {
			return []CompletionItem{{Text: "Orders", Label: "Orders"}}, req.Col
		}
		return []CompletionItem{{Text: "dbo.", Label: "dbo", Reopen: true}}, 5
	})
	e.cursorCol = 7
	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if e.Text() != "FROM dbo." || !e.OverlayActive() {
		t.Fatalf("Ctrl+Space single match: text %q, open %v; want \"FROM dbo.\" and the popup open", e.Text(), e.OverlayActive())
	}
}

// With no word started, Ctrl+Space is a request to see the list: it must open
// the popup even over a single candidate rather than insert it unseen.
func TestEditorCompletionCtrlSpaceWithNoWordOpensOverSingleMatch(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers"))

	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if !e.OverlayActive() {
		t.Fatal("expected Ctrl+Space on an empty word to open the popup")
	}
	if got := e.Text(); got != "" {
		t.Fatalf("Text() = %q, want nothing inserted", got)
	}
}

// substringCompletionProvider is testCompletionProvider matching anywhere in a
// candidate, marking a match not at the start Partial — the contract a
// host provider such as goSSMS's keeps.
func substringCompletionProvider(candidates ...string) CompletionProvider {
	return func(req CompletionRequest) ([]CompletionItem, int) {
		line := req.Lines[req.Row]
		c := core.Clamp(req.Col, 0, len(line))
		start := c
		for start > 0 && core.IsWordRune(line[start-1]) {
			start--
		}
		frag := strings.ToLower(string(line[start:c]))
		var items []CompletionItem
		for _, cand := range candidates {
			if i := strings.Index(strings.ToLower(cand), frag); i >= 0 {
				items = append(items, CompletionItem{Text: cand, Label: cand, Partial: i > 0})
			}
		}
		return items, start
	}
}

// A popup holding only partial matches that the user didn't ask for opens with
// nothing selected, so Enter after a keyword typed in full inserts the newline
// instead of replacing "by" with CreatedBy.
func TestEditorCompletionPartialOnlyHasNoSelectionAndEnterFallsThrough(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(substringCompletionProvider("CreatedBy", "Customers"))

	typeString(e, "by")
	if !e.OverlayActive() || e.completionSel != -1 {
		t.Fatalf("open = %v sel = %d, want open with nothing selected", e.OverlayActive(), e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if e.OverlayActive() {
		t.Fatal("expected Enter to close the popup")
	}
	if got := e.Text(); got != "by\n" {
		t.Fatalf("Text() = %q, want %q", got, "by\n")
	}
}

func TestEditorCompletionPartialOnlyDownSelectsThenCommits(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(substringCompletionProvider("CreatedBy", "Customers"))

	typeString(e, "by")
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	if e.completionSel != 0 {
		t.Fatalf("completionSel after Down = %d, want 0", e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "CreatedBy" {
		t.Fatalf("Text() = %q, want CreatedBy", got)
	}
}

func softCompletionProvider(candidates ...string) CompletionProvider {
	inner := substringCompletionProvider(candidates...)
	return func(req CompletionRequest) ([]CompletionItem, int) {
		items, from := inner(req)
		for i := range items {
			items[i].Soft = true
		}
		return items, from
	}
}

// A preselected Soft candidate (an alias that a keyword also starts with):
// Enter is a newline, Tab commits.
func TestEditorCompletionSoftEnterIsNewlineTabCommits(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(softCompletionProvider("OUTER APPLY"))
	typeString(e, "o")
	if !e.OverlayActive() || e.completionSel != 0 {
		t.Fatalf("open = %v sel = %d, want open at 0", e.OverlayActive(), e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "o\n" || e.OverlayActive() {
		t.Fatalf("Enter: Text() = %q open = %v, want %q closed", got, e.OverlayActive(), "o\n")
	}

	e = newTestEditor("")
	e.SetCompletionProvider(softCompletionProvider("OUTER APPLY"))
	typeString(e, "o")
	e.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
	if got := e.Text(); got != "OUTER APPLY" {
		t.Fatalf("Tab: Text() = %q, want OUTER APPLY", got)
	}
}

// Choosing a Soft candidate with Up/Down, or opening with Ctrl+Space, makes
// Enter commit it; typing again returns to suggestion mode.
func TestEditorCompletionSoftPickedOrExplicitCommitsOnEnter(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(softCompletionProvider("ORDER BY", "OUTER APPLY"))
	typeString(e, "o")
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "OUTER APPLY" {
		t.Fatalf("Down+Enter: Text() = %q, want OUTER APPLY", got)
	}

	e = newTestEditor("")
	e.SetCompletionProvider(softCompletionProvider("ORDER BY", "OUTER APPLY"))
	typeString(e, "o")
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	typeString(e, "u")
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "ou\n" {
		t.Fatalf("Down, type, Enter: Text() = %q, want %q", got, "ou\n")
	}

	e = newTestEditor("o")
	e.SetCompletionProvider(softCompletionProvider("ORDER BY", "OUTER APPLY"))
	e.cursorCol = 1
	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "ORDER BY" {
		t.Fatalf("Ctrl+Space+Enter: Text() = %q, want ORDER BY", got)
	}
}

// A prefix match anywhere in the list keeps the usual preselection; typing on
// until only partial matches remain drops it.
func TestEditorCompletionSelectionFollowsPrefixMatches(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(substringCompletionProvider("OrdX", "CustomerOrders"))

	typeString(e, "ord")
	if e.completionSel != 0 {
		t.Fatalf("sel after \"ord\" = %d, want 0", e.completionSel)
	}
	typeString(e, "e")
	if !e.OverlayActive() || e.completionSel != -1 {
		t.Fatalf("\"orde\": open = %v sel = %d, want open with nothing selected", e.OverlayActive(), e.completionSel)
	}
}

// Ctrl+Space marks the popup explicit: partial matches keep a selection, both
// on opening and as typing narrows the list, and a single partial match opens
// the list rather than committing unseen.
func TestEditorCompletionExplicitPartialKeepsSelection(t *testing.T) {
	e := newTestEditor("usto")
	e.SetCompletionProvider(substringCompletionProvider("CustomerOrders", "OldCustomers"))
	e.cursorCol = len("usto")

	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if !e.OverlayActive() || e.completionSel != 0 {
		t.Fatalf("open = %v sel = %d, want open at 0", e.OverlayActive(), e.completionSel)
	}
	typeString(e, "m")
	if !e.OverlayActive() || e.completionSel != 0 {
		t.Fatalf("after typing: open = %v sel = %d, want open at 0", e.OverlayActive(), e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "CustomerOrders" {
		t.Fatalf("Text() = %q, want CustomerOrders", got)
	}
}

func TestEditorCompletionCtrlSpaceMultipleMatchesOpensPopup(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers", "CustomerAddresses"))

	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if !e.OverlayActive() {
		t.Fatal("expected popup open when Ctrl+Space finds more than one match")
	}
	if len(e.completionItems) != 2 {
		t.Fatalf("completionItems = %+v, want 2 items", e.completionItems)
	}
}

func TestEditorCompletionCtrlSpaceFallsBackToContextMenuWithoutProvider(t *testing.T) {
	e := newTestEditor("")
	called := false
	e.OnRightClick = func(x, y int) { called = true }

	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if !called {
		t.Fatal("expected OnRightClick to fire for Ctrl+Space when no completion provider is set")
	}
}

func TestEditorCompletionPlaceholderNotSelectableOrCommittable(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
		return []CompletionItem{{Label: "Loading suggestions...", Placeholder: true}}, req.Col
	})

	typeString(e, "x")
	if !e.OverlayActive() {
		t.Fatal("expected popup open showing the placeholder row")
	}
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "x" {
		t.Fatalf("Text() = %q, want %q — placeholder must never commit", got, "x")
	}
}

func TestEditorCompletionRectFlipsAboveNearBottomEdge(t *testing.T) {
	e := newTestEditor("Aa\n\n\n\nAa") // 5 lines; last one ("Aa") sits on row 4
	e.SetCompletionProvider(testCompletionProvider("Aaa", "Aab", "Aac"))
	e.SetBounds(0, 0, 40, 5) // rows 0..4; no room below row 4 for a 3-row popup

	e.cursorRow, e.cursorCol = 4, 2
	e.updateCompletion()
	if !e.OverlayActive() {
		t.Fatal("expected popup open")
	}
	rect := e.completionRect()
	if rect.Y >= e.cursorRow {
		t.Fatalf("completionRect().Y = %d, want above cursor row %d (no room below)", rect.Y, e.cursorRow)
	}

	// Same popup near the top of the buffer has room below and must not flip.
	e.closeCompletion()
	e.cursorRow, e.cursorCol = 0, 2
	e.updateCompletion()
	rect = e.completionRect()
	if rect.Y <= e.cursorRow {
		t.Fatalf("completionRect().Y = %d, want below cursor row %d (room available)", rect.Y, e.cursorRow)
	}
}

// TestEditorCompletionRectReservesDetailColumn pins that Draw and
// completionRect agree on the label/detail column split, both reading
// completionColumnWidths. Two separate formulas size the rect as if detail
// existed while Draw computes detailW as 0 and never writes it, so column type
// info silently never appears.
func TestEditorCompletionRectReservesDetailColumn(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
		return []CompletionItem{
			{Text: "Id", Label: "Id", Detail: "int, not null"},
			{Text: "Name", Label: "Name", Detail: "nvarchar(50)"},
		}, req.Col
	})
	typeString(e, "x")
	if !e.OverlayActive() {
		t.Fatal("expected popup open")
	}

	labelW, detailW := e.completionColumnWidths()
	if detailW == 0 {
		t.Fatal("completionColumnWidths() detailW = 0, want > 0 for items with Detail text")
	}
	rect := e.completionRect()
	wantW := 2 + labelW + 2 + detailW
	if rect.W != wantW {
		t.Fatalf("completionRect().W = %d, want %d (2 + labelW %d + 2 + detailW %d) — Draw's row layout must reserve exactly this", rect.W, wantW, labelW, detailW)
	}
}

func TestEditorCompletionRowNavigationClamps(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Aaa", "Aab", "Aac"))

	typeString(e, "Aa")
	if len(e.completionItems) != 3 {
		t.Fatalf("completionItems = %+v, want 3 items", e.completionItems)
	}
	if e.completionSel != 0 {
		t.Fatalf("initial completionSel = %d, want 0", e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyUp, tcell.ModNone))
	if e.completionSel != 0 {
		t.Fatalf("completionSel after Up at top = %d, want 0 (clamped)", e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	e.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone))
	if e.completionSel != 2 {
		t.Fatalf("completionSel after 3x Down = %d, want 2 (clamped)", e.completionSel)
	}
	e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if got := e.Text(); got != "Aac" {
		t.Fatalf("Text() after commit = %q, want %q", got, "Aac")
	}
}

// TestEditorPasteClosesCompletionAndKeepsTextVerbatim pins Paste's deliberate
// bypass of the popup: pasted text is finished text, so it goes in as given
// and the popup — open on the prefix the paste lands after — closes rather
// than re-querying against the pasted token.
func TestEditorPasteClosesCompletionAndKeepsTextVerbatim(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Customers", "CustomerOrders"))

	typeString(e, "Cu")
	if !e.OverlayActive() {
		t.Fatal("setup: expected the popup open after typing \"Cu\"")
	}

	e.Paste("st\nFROM t")

	if e.OverlayActive() {
		t.Fatal("completion popup still open after Paste")
	}
	if got := e.Text(); got != "Cust\nFROM t" {
		t.Fatalf("Text() after Paste = %q, want %q — pasted text must go in verbatim", got, "Cust\nFROM t")
	}
}

// Nothing in Editor reads CompletionRequest.Text — it exists for a provider
// that caches across calls — so only a test can tell whether Editor fills it
// with the revision the lines belong to. A Doc that changed identity between
// keystrokes, or a Version that didn't move after an edit, sends such a
// provider back to a full rescan every time; a Version that moved without the
// text changing, or a DirtyFrom above the edited line, lets it answer from a
// stale cache. That second failure is silent and wrong, hence this test.
func TestEditorCompletionRequestCarriesTextRevision(t *testing.T) {
	e := newTestEditor("SELECT 1\nSELECT 2\n")
	var got []TextRevision
	e.SetCompletionProvider(func(req CompletionRequest) ([]CompletionItem, int) {
		got = append(got, req.Text)
		return []CompletionItem{{Text: "Customers", Label: "Customers"}}, req.Col
	})

	e.cursorRow, e.cursorCol = 2, 0
	typeString(e, "ab")
	if len(got) != 2 {
		t.Fatalf("provider called %d times, want 2", len(got))
	}
	if got[0].Doc == nil {
		t.Fatal("Text.Doc is nil, want the editor's document")
	}
	if got[0].Doc != got[1].Doc {
		t.Error("Text.Doc changed identity between keystrokes")
	}
	if got[0].Doc != any(e.doc) {
		t.Error("Text.Doc is not the editor's own document")
	}
	if got[1].Version != got[0].Version+1 {
		t.Errorf("Version went %d -> %d, want one bump per typed rune",
			got[0].Version, got[1].Version)
	}
	for i, tr := range got {
		if tr.DirtyFrom != 2 {
			t.Errorf("call %d: DirtyFrom = %d, want 2 (the edited line)", i, tr.DirtyFrom)
		}
	}

	// Cursor movement alone must leave the version where it is: a provider
	// keyed on it then reuses everything it computed for the last keystroke,
	// which is what makes arrowing around cost nothing.
	before := got[len(got)-1].Version
	got = got[:0]
	e.HandleKey(tuikittest.Key(tcell.KeyLeft, tcell.ModNone))
	if len(got) == 0 {
		t.Fatal("provider not called after cursor movement")
	}
	if v := got[0].Version; v != before {
		t.Errorf("Version = %d after a bare cursor move, want %d (text unchanged)", v, before)
	}
}

// fixedCompletionProvider offers items verbatim, replacing from the start of the
// word before the cursor: a snippet-style provider whose Text need not match
// what was typed.
func fixedCompletionProvider(items ...CompletionItem) CompletionProvider {
	return func(req CompletionRequest) ([]CompletionItem, int) {
		line := req.Lines[req.Row]
		return items, DefaultWordStart(line, core.Clamp(req.Col, 0, len(line)))
	}
}

// A completion Text holding a newline is split into document lines, as a paste
// is: spliced raw, it became one line with an embedded "\n" that row numbering,
// the highlighter and drawing disagreed with.
func TestEditorCompletionCommitSplitsNewlines(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(*Editor)
	}{
		{"single candidate (Ctrl+Space)", func(e *Editor) {
			e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
		}},
		{"selected in the popup (Enter)", func(e *Editor) {
			typeString(e, "e")
			if !e.OverlayActive() {
				t.Fatal("setup: popup not open after typing")
			}
			e.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const start = "SELECT * FROM we AND"
			e := newTestEditor(start)
			e.SetCompletionProvider(fixedCompletionProvider(CompletionItem{Text: "[weird\r\nname]", Label: "weird"}))
			e.cursorRow, e.cursorCol = 0, len("SELECT * FROM we")
			tc.do(e)
			if e.doc.Len() != 2 {
				t.Fatalf("doc.Len() = %d, want 2; Text() = %q", e.doc.Len(), e.Text())
			}
			const want = "SELECT * FROM [weird\nname] AND"
			if got := e.Text(); got != want {
				t.Fatalf("Text() = %q, want %q", got, want)
			}
			for i := range e.doc.Len() {
				if strings.ContainsAny(string(e.doc.Line(i)), "\r\n") {
					t.Fatalf("line %d = %q holds a line break", i, string(e.doc.Line(i)))
				}
			}
			if e.cursorRow != 1 || e.cursorCol != len("name]") {
				t.Fatalf("cursor = (%d,%d), want (1,%d)", e.cursorRow, e.cursorCol, len("name]"))
			}
			e.HandleKey(tuikittest.Key(tcell.KeyCtrlZ, tcell.ModNone))
			if tc.name == "single candidate (Ctrl+Space)" {
				if got := e.Text(); got != start {
					t.Fatalf("one undo left %q, want %q", got, start)
				}
			} else if got := e.Text(); got != "SELECT * FROM wee AND" {
				t.Fatalf("one undo left %q, want the typed text back", got)
			}
		})
	}
}

// A code tab in a completion Text expands to IndentWidth spaces, as a pasted
// one does.
func TestEditorCompletionCommitExpandsTabs(t *testing.T) {
	e := newTestEditor("x ab")
	e.SetIndentWidth(4)
	e.SetCompletionProvider(fixedCompletionProvider(CompletionItem{Text: "a\tb", Label: "a b"}))
	e.SetTabExpansion(quotedSpans)
	e.cursorRow, e.cursorCol = 0, 4
	e.HandleKey(tuikittest.Rune(' ', tcell.ModCtrl))
	if got := e.Text(); got != "x a    b" {
		t.Fatalf("Text() = %q, want %q", got, "x a    b")
	}
	if e.cursorCol != len("x a    b") {
		t.Fatalf("cursorCol = %d, want %d", e.cursorCol, len("x a    b"))
	}
}
