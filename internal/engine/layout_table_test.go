package engine

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestTableColumnsAndCells(t *testing.T) {
	ly := build(`<table><tr><th>Name</th><th>Value</th></tr><tr><td>alpha</td><td>1</td></tr></table>`, 40)
	var texts []string
	for _, f := range ly.Frags {
		if f.Kind == FragText {
			texts = append(texts, f.Text)
		}
	}
	joined := strings.Join(texts, " ")
	for _, want := range []string{"Name", "Value", "alpha"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
}

func TestTableBordersUseBoxGlyphs(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	var top, mid, bottom string
	vertical := false
	for _, f := range ly.Frags {
		if f.Kind != FragRule {
			continue
		}
		if f.W == 1 && f.Text == "│" {
			vertical = true
			continue
		}
		if f.H != 1 || f.Text == "" {
			continue
		}
		switch {
		case strings.HasPrefix(f.Text, "┌"):
			top = f.Text
		case strings.HasPrefix(f.Text, "├"):
			mid = f.Text
		case strings.HasPrefix(f.Text, "└"):
			bottom = f.Text
		}
	}
	if top != "┌───┬───┐" {
		t.Fatalf("top rule = %q", top)
	}
	if mid != "├───┼───┤" {
		t.Fatalf("middle rule = %q", mid)
	}
	if bottom != "└───┴───┘" {
		t.Fatalf("bottom rule = %q", bottom)
	}
	if !vertical {
		t.Fatal("no vertical border rules")
	}
}

func TestTableBorderColspanJunctions(t *testing.T) {
	ly := buildStyled(`<table><tr><td colspan="2">wide</td></tr><tr><td>a</td><td>b</td></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	var top, mid, bottom string
	for _, f := range ly.Frags {
		if f.Kind != FragRule || f.H != 1 || f.Text == "" {
			continue
		}
		switch {
		case strings.HasPrefix(f.Text, "┌"):
			top = f.Text
		case strings.HasPrefix(f.Text, "├"):
			mid = f.Text
		case strings.HasPrefix(f.Text, "└"):
			bottom = f.Text
		}
	}
	if strings.ContainsRune(top, '┬') || strings.ContainsRune(top, '┼') {
		t.Fatalf("top rule kept a colspan boundary: %q", top)
	}
	if !strings.ContainsRune(mid, '┬') {
		t.Fatalf("separator below colspan = %q, want a ┬ junction", mid)
	}
	if !strings.ContainsRune(bottom, '┴') {
		t.Fatalf("bottom rule = %q, want a ┴ junction", bottom)
	}
}

func TestTableBorderGlyphsAreNotText(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	const glyphs = "┌┬┐├┼┤└┴┘─│"
	for _, f := range ly.Frags {
		if f.Kind != FragText {
			continue
		}
		for _, r := range f.Text {
			if strings.ContainsRune(glyphs, r) {
				t.Fatalf("border glyph %q leaked into page text %q", r, f.Text)
			}
		}
	}
}

func TestTableBorderRulesPaintGlyphs(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	g := NewGrid(40, 8, RGB(0, 0, 0), RGB(255, 255, 255))
	PaintLayout(g, ly, 0, 0, 8, nil, RGB(0, 0, 0))
	joined := strings.Join(gridLines(g, false), "\n")
	for _, want := range []string{"┌", "┬", "│", "├", "┼", "└", "┴", "┘"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("painted table is missing %q:\n%s", want, joined)
		}
	}
}

func buildStyled(src, css string, width int) *Layout {
	return BuildLayout(ParseHTML(src), ParseStylesheet(css), width)
}

func TestBlockDisplayTableKeepsColumns(t *testing.T) {
	ly := buildStyled(`<table><tr><td>left</td><td>right</td></tr></table>`,
		`table{display:block} td,th{border:1px solid #999}`, 40)
	left, right := textFrag(ly, "left"), textFrag(ly, "right")
	if left == nil || right == nil {
		t.Fatal("cell text missing")
	}
	if left.Y != right.Y {
		t.Fatalf("cells stacked at y=%d and %d, want one row", left.Y, right.Y)
	}
	if right.X <= left.X {
		t.Fatalf("right cell at x=%d is not beside left cell at x=%d", right.X, left.X)
	}
}

func TestTableDeclaredWidthAppliedOnce(t *testing.T) {
	for _, decl := range []string{`width="50%"`, `style="width:50%"`} {
		src := `<table ` + decl + `><tr><td>alpha</td><td>beta</td></tr></table>`
		ly := buildStyled(src, `table,td{border:1px solid #999}`, 40)
		var top *Frag
		for i := range ly.Frags {
			if f := &ly.Frags[i]; f.Kind == FragRule && f.H == 1 && strings.HasPrefix(f.Text, "┌") {
				top = f
				break
			}
		}
		if top == nil {
			t.Fatalf("%s: no table top rule", decl)
		}
		// Half of the 40-column content box, not a quarter of it: the width
		// must not be resolved again against the already-halved target.
		if top.W < 16 || top.W > 22 {
			t.Fatalf("%s: table width = %d, want about 20", decl, top.W)
		}
	}
}

func TestTableWithoutBordersHasNoRules(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`table,td,th{border:0}`, 40)
	for _, f := range ly.Frags {
		if f.Kind == FragRule {
			t.Fatalf("borderless table drew a rule: %+v", f)
		}
	}
	a, c := textFrag(ly, "a"), textFrag(ly, "c")
	if a == nil || c == nil {
		t.Fatal("cell text missing")
	}
	if c.Y != a.Y+1 {
		t.Fatalf("borderless rows at y=%d and %d, want consecutive rows", a.Y, c.Y)
	}
}

func TestTableHorizontalBordersOnly(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`table,td,th{border:0} td{border-bottom:1px solid #999}`, 40)
	horiz, vert := 0, 0
	for _, f := range ly.Frags {
		if f.Kind != FragRule {
			continue
		}
		switch {
		case f.W == 1:
			vert++
		case f.H == 1:
			horiz++
			if strings.Trim(f.Text, "─") != "" {
				t.Fatalf("horizontal-only rule = %q", f.Text)
			}
		}
	}
	if horiz != 2 {
		t.Fatalf("horizontal rules = %d, want 2 (row separator and bottom)", horiz)
	}
	if vert != 0 {
		t.Fatalf("vertical rules = %d, want 0", vert)
	}
	a, c := textFrag(ly, "a"), textFrag(ly, "c")
	if a == nil || c == nil {
		t.Fatal("cell text missing")
	}
	if c.Y != a.Y+2 {
		t.Fatalf("rows at y=%d and %d, want one rule row between", a.Y, c.Y)
	}
}

func TestTableVerticalBordersOnly(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`table,td,th{border:0} td{border-right:1px solid #999}`, 40)
	horiz, vert := 0, 0
	for _, f := range ly.Frags {
		if f.Kind != FragRule {
			continue
		}
		switch {
		case f.W == 1:
			vert++
		case f.H == 1:
			horiz++
		}
	}
	if horiz != 0 {
		t.Fatalf("horizontal rules = %d, want 0", horiz)
	}
	if vert == 0 {
		t.Fatal("vertical borders were not drawn")
	}
	a, c := textFrag(ly, "a"), textFrag(ly, "c")
	if a == nil || c == nil {
		t.Fatal("cell text missing")
	}
	if c.Y != a.Y+1 {
		t.Fatalf("vertical-only rows at y=%d and %d, want no rule row", a.Y, c.Y)
	}
}

func TestTableOuterBorderOnly(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr><tr><td>c</td><td>d</td></tr></table>`,
		`table{border:1px solid #999} td,th{border:0}`, 40)
	horiz, vert := 0, 0
	for _, f := range ly.Frags {
		if f.Kind != FragRule {
			continue
		}
		switch {
		case f.W == 1:
			vert++
		case f.H == 1:
			horiz++
			for _, r := range f.Text {
				if r == '┬' || r == '┼' || r == '┴' || r == '├' || r == '┤' {
					t.Fatalf("outer-only top/bottom rule has an internal junction: %q", f.Text)
				}
			}
		}
	}
	if horiz != 2 {
		t.Fatalf("outer rules = %d, want top and bottom", horiz)
	}
	if vert != 4 {
		t.Fatalf("outer vertical rules = %d, want 2 per row", vert)
	}
	a, c := textFrag(ly, "a"), textFrag(ly, "c")
	if a == nil || c == nil {
		t.Fatal("cell text missing")
	}
	if c.Y != a.Y+1 {
		t.Fatalf("outer-only rows at y=%d and %d, want no internal rule row", a.Y, c.Y)
	}
}

func TestTableBorderColoursComeFromCells(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr></table>`,
		`table,td,th{border:0} td{border:1px solid #999}`, 40)
	want := RGB(0x99, 0x99, 0x99)
	found := false
	for _, f := range ly.Frags {
		if f.Kind != FragRule {
			continue
		}
		found = true
		if f.Color != want {
			t.Fatalf("rule colour = %+v, want %+v", f.Color, want)
		}
	}
	if !found {
		t.Fatal("no rules for cell borders")
	}
}

func TestTableBorderStyleNoneWinsOverWidth(t *testing.T) {
	ly := buildStyled(`<table><tr><td>a</td><td>b</td></tr></table>`,
		`table,td,th{border:0} td{border:1px solid #999;border-style:none}`, 40)
	for _, f := range ly.Frags {
		if f.Kind == FragRule {
			t.Fatalf("border-style:none still drew a rule: %+v", f)
		}
	}
}

func TestTableWidthDeclarationWithoutBorders(t *testing.T) {
	ly := buildStyled(`<table style="width:100%"><tr><td>a</td><td>b</td></tr></table>`,
		`table,td,th{border:0}`, 40)
	b := textFrag(ly, "b")
	if b == nil {
		t.Fatal("second cell text missing")
	}
	if b.X <= 20 {
		t.Fatalf("second column starts at x=%d, want the borderless table to fill width 100%%", b.X)
	}
	for _, f := range ly.Frags {
		if f.Kind == FragRule {
			t.Fatalf("borderless width:100%% table drew a rule: %+v", f)
		}
	}
}

func TestTableCellPercentageWidthAndNowrap(t *testing.T) {
	ly := build(`<table><tr><td width="25%"></td><td>search</td><td width="25%" nowrap><a href="/x">Advanced search</a></td></tr></table>`, 60)
	linkLines := map[int]bool{}
	var linkText string
	for _, f := range ly.Frags {
		if f.Kind != FragText || f.Link == nil || f.Link.Href != "/x" {
			continue
		}
		linkLines[f.Y] = true
		linkText += f.Text
	}
	if len(linkLines) != 1 {
		t.Fatalf("legacy nowrap cell wrapped over %d lines", len(linkLines))
	}
	if !strings.Contains(linkText, "Advanced") {
		t.Fatalf("advanced link text missing: %q", linkText)
	}
}

func TestTableCellWidthDoesNotClampContent(t *testing.T) {
	ly := build(`<table><tr><td width="10%">abcdefgh</td><td>zzzzzzzzzzzzzzzzzzzz</td></tr></table>`, 60)
	for _, f := range ly.Frags {
		if f.Kind == FragText && f.Text == "abcdefgh" {
			return
		}
	}
	t.Fatal("cell content was wrapped by its own width hint")
}

func TestTableCenteredByCenterTag(t *testing.T) {
	left := build(`<table><tr><td>Name</td><td>Value</td></tr></table>`, 40)
	center := build(`<center><table><tr><td>Name</td><td>Value</td></tr></table></center>`, 40)
	leftX, centerX := -1, -1
	for _, f := range left.Frags {
		if f.Kind == FragText && f.Text == "Name" {
			leftX = f.X
		}
	}
	for _, f := range center.Frags {
		if f.Kind == FragText && f.Text == "Name" {
			centerX = f.X
		}
	}
	if leftX < 0 || centerX < 0 {
		t.Fatalf("left=%d center=%d", leftX, centerX)
	}
	if centerX <= leftX {
		t.Fatalf("centered table at %d should be right of left-aligned %d", centerX, leftX)
	}
}

func TestHiddenInputDoesNotWidenTableCell(t *testing.T) {
	plain := build(`<table><tr><td>ab</td></tr></table>`, 40)
	hidden := build(`<table><tr><td><input type="hidden" name="x" value="long-value">ab</td></tr></table>`, 40)
	tableWidth := func(ly *Layout) int {
		for _, f := range ly.Frags {
			if f.Kind == FragRule && f.H == 1 && f.W > 1 {
				return f.W
			}
		}
		return 0
	}
	if pw, hw := tableWidth(plain), tableWidth(hidden); pw != hw {
		t.Fatalf("hidden input changed table width: plain=%d hidden=%d", pw, hw)
	}
}

func TestTableCellVerticalAlign(t *testing.T) {
	table := func(align string) *Layout {
		return build(`<table><tr><td style="`+align+`">short</td>`+
			`<td>top<br>middle<br>bottom</td></tr></table>`, 40)
	}
	shortY := func(ly *Layout) int {
		f := textFrag(ly, "short")
		if f == nil {
			t.Fatal("short cell text missing")
		}
		return f.Y
	}
	if got, want := shortY(table("")), textFrag(table(""), "middle").Y; got != want {
		t.Errorf("default vertical-align Y=%d, want middle Y=%d", got, want)
	}
	if got, want := shortY(table("vertical-align:top")), textFrag(table(""), "top").Y; got != want {
		t.Errorf("vertical-align:top Y=%d, want top line Y=%d", got, want)
	}
	if got, want := shortY(table("vertical-align:bottom")), textFrag(table(""), "bottom").Y; got != want {
		t.Errorf("vertical-align:bottom Y=%d, want bottom line Y=%d", got, want)
	}
}

func TestTableCellBackgroundNotShifted(t *testing.T) {
	ly := build(`<table><tr><td style="background:#ff0000;vertical-align:bottom">short</td>`+
		`<td>top<br>middle<br>bottom</td></tr></table>`, 40)
	top := textFrag(ly, "top")
	if top == nil {
		t.Fatal("reference text missing")
	}
	for _, f := range ly.Frags {
		if f.Kind == FragFill && f.Color == RGB(0xff, 0, 0) {
			if f.Y != top.Y {
				t.Fatalf("cell background Y=%d, want cell top %d", f.Y, top.Y)
			}
			return
		}
	}
	t.Fatal("cell background fill missing")
}

func firstTableRuleWidth(ly *Layout) int {
	width := 0
	for _, f := range ly.Frags {
		if f.Kind == FragRule && f.H == 1 && f.W > width {
			width = f.W
		}
	}
	return width
}

func TestTableWidthDeclaration(t *testing.T) {
	ly := buildStyled(`<table style="width:100%"><tr><td>a</td><td>b</td></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	if got := firstTableRuleWidth(ly); got != 40 {
		t.Fatalf("width:100%% table = %d, want 40", got)
	}
}

func TestTablePercentageColumnsFit(t *testing.T) {
	ly := buildStyled(`<table style="width:100%"><tr><th style="width:70%">A</th><th style="width:70%">B</th></tr></table>`,
		`td,th{border:1px solid #999}`, 40)
	if got := firstTableRuleWidth(ly); got != 40 {
		t.Fatalf("overflowing percentage table = %d, want 40", got)
	}
}

func TestTableRowspanKeepsFollowingCellsInTheirColumns(t *testing.T) {
	ly := buildStyled(`<table><tr><td rowspan="2">alpha</td><td>ready</td></tr><tr><td>queued</td></tr></table>`,
		`td{border:0;padding:0}`, 40)
	alpha, ready, queued := textFrag(ly, "alpha"), textFrag(ly, "ready"), textFrag(ly, "queued")
	if alpha == nil || ready == nil || queued == nil {
		t.Fatalf("cell text missing: alpha=%v ready=%v queued=%v", alpha, ready, queued)
	}
	if alpha.Y != ready.Y {
		t.Fatalf("first row starts at y=%d and y=%d", alpha.Y, ready.Y)
	}
	if queued.Y <= alpha.Y {
		t.Fatalf("second row starts at y=%d, not below %d", queued.Y, alpha.Y)
	}
	if queued.X != ready.X {
		t.Fatalf("queued cell x=%d, want the second column at x=%d", queued.X, ready.X)
	}
	if alpha.X == queued.X {
		t.Fatalf("rowspan cell and following row share x=%d", alpha.X)
	}
}

func TestTableRowspanGrowsRowHeightAndBackground(t *testing.T) {
	ly := buildStyled(`<table><tr><td class="fill" rowspan="2">alpha</td><td>ready</td></tr><tr><td>queued</td></tr></table>`,
		`td{border:0;padding:0}.fill{background:#eeddcc}`, 20)
	fill := RGB(0xee, 0xdd, 0xcc)
	found := false
	for _, f := range ly.Frags {
		if f.Kind == FragFill && f.Color == fill && f.H >= 2 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("rowspan background did not cover both rows")
	}
}

func TestTableRowspanStopsAtRowGroup(t *testing.T) {
	ly := buildStyled(`<table><tbody><tr><td rowspan="5">alpha</td><td>ready</td></tr></tbody><tbody><tr><td>beta</td></tr></tbody></table>`,
		`td{border:0;padding:0}`, 40)
	alpha, beta := textFrag(ly, "alpha"), textFrag(ly, "beta")
	if alpha == nil || beta == nil {
		t.Fatalf("cell text missing: alpha=%v beta=%v", alpha, beta)
	}
	if beta.X != alpha.X {
		t.Fatalf("beta column x=%d, want first column x=%d after the group stop", beta.X, alpha.X)
	}
	if beta.Y <= alpha.Y {
		t.Fatalf("beta row y=%d did not follow alpha y=%d", beta.Y, alpha.Y)
	}
}

func TestTableRowspanSuppressesInternalBorder(t *testing.T) {
	ly := buildStyled(`<table><tr><td rowspan="2">alpha</td></tr><tr><td>beta</td></tr></table>`,
		`td{border:1px solid #999;padding:0}`, 20)
	alpha := textFrag(ly, "alpha")
	if alpha == nil {
		t.Fatal("rowspan text missing")
	}
	for _, f := range ly.Frags {
		if f.Kind != FragRule || f.H != 1 || f.W <= 1 {
			continue
		}
		if f.Y == alpha.Y+1 && f.X <= alpha.X && f.X+f.W > alpha.X {
			t.Fatalf("internal border crossed the rowspan cell: %+v", f)
		}
	}
}

func TestCenterCentersFixedWidthTable(t *testing.T) {
	root := ParseHTML(`<center><table style="width:40px"><tr><td>cell</td></tr></table></center>`)
	ly := BuildLayout(root, nil, 80)
	table := root.FindFirst("table")
	if table == nil {
		t.Fatal("table missing")
	}
	box := ly.Boxes[table]
	left := box.X
	right := 79 - (box.X + box.W)
	if left < 2 || right < 2 || left-right < -1 || left-right > 1 {
		t.Fatalf("centered table box = %+v, gaps %d/%d", box, left, right)
	}
}

func TestWideTableClearsRightFloat(t *testing.T) {
	var headers []string
	var cells []string
	for i := 1; i <= 14; i++ {
		headers = append(headers, "<th>Col"+fmt.Sprintf("%02d", i)+"</th>")
		cells = append(cells, "<td>"+strconv.Itoa(i)+"</td>")
	}
	ly := buildStyled(`
		<div style="float:right;width:30ch">side</div>
		<table><tr><th>Label</th>`+strings.Join(headers, "")+`</tr>
		<tr><td>Data</td>`+strings.Join(cells, "")+`</tr></table>`, ``, 100)
	sideY, labelY := -1, -1
	for _, f := range ly.Frags {
		if f.Kind != FragText {
			continue
		}
		if f.Text == "side" {
			sideY = f.Y
		}
		if f.Text == "Label" {
			labelY = f.Y
		}
	}
	if sideY < 0 || labelY < 0 {
		t.Fatalf("missing float or table text: side=%d label=%d", sideY, labelY)
	}
	if labelY <= sideY {
		t.Fatalf("table at y=%d beside float at y=%d; want below the float", labelY, sideY)
	}
}
