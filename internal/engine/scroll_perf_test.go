package engine

import (
	"image"
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/frontend"
)

// scrollPerfHTML is a deterministic page large enough to scroll through. It
// mixes text and fixed-size images so both the text paint and block art are
// exercised without network access.
func scrollPerfHTML(withImages bool) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><style>
body{margin:0;font-size:16px;line-height:1}
p{margin:0}
img{display:block;width:80px;height:40px}
</style></head><body>`)
	for i := 0; i < 220; i++ {
		b.WriteString(`<p>line `)
		b.WriteString(strings.Repeat("x", 40+i%17))
		b.WriteString(`</p>`)
		if withImages && i%9 == 0 {
			b.WriteString(`<p><img src="pic.png" alt="pic"></p>`)
		}
	}
	b.WriteString(`</body></html>`)
	return b.String()
}

func scrollPerfSession(t testing.TB, withImages bool) *Session {
	t.Helper()
	u, _ := url.Parse("https://example.com/perf")
	root := ParseHTML(scrollPerfHTML(withImages))
	if withImages {
		img := image.NewNRGBA(image.Rect(0, 0, 80, 40))
		for i := range img.Pix {
			img.Pix[i] = 0xcc
		}
		for _, n := range root.FindAll(func(n *Node) bool { return n.Tag == "img" }) {
			n.Img = img
			n.ImgSrc = "pic.png"
		}
	}
	b := newTestSession(100, 35)
	b.Page = &Page{URL: u, Base: u, Root: root}
	b.URL = u
	b.color = true
	b.BigText = false
	b.emitFrames = true
	b.frontendChrome = true
	b.sessionOut = &codecSink{}
	b.rebuild()
	b.draw()
	b.emitPendingFrame()
	return b
}

func scrollPerfMove(b *Session, dir *int) {
	max := b.maxScroll()
	if max <= 0 {
		return
	}
	if *dir > 0 && b.Scroll >= max {
		*dir = -1
	} else if *dir < 0 && b.Scroll <= 0 {
		*dir = 1
	}
	b.scrollBy(*dir)
}

// TestScrollMovementDoesNotRebuild guards the hot path: moving the viewport
// must reuse the current layout and paint a viewport-sized frame. A feature
// that rebuilds the page or paints the whole document on every scroll step
// will fail here. The assertions are structural, so the result does not depend
// on CPU speed, memory, or benchmark timing.
func TestScrollMovementDoesNotRebuild(t *testing.T) {
	b := scrollPerfSession(t, true)
	layout := b.Layout
	before := b.Scroll
	dir := 1
	for i := 0; i < 60; i++ {
		scrollPerfMove(b, &dir)
		b.draw()
		b.emitPendingFrame()
	}
	if b.Layout != layout {
		t.Fatal("scrolling rebuilt the layout")
	}
	if b.Scroll == before {
		t.Fatal("the test never moved the viewport")
	}
	if got, want := b.contentGrid.H, b.contentRect().Height; got != want {
		t.Fatalf("content grid height = %d, want viewport height %d", got, want)
	}
	if len(b.frameBuf.Cells) != b.contentGrid.W*b.contentGrid.H {
		t.Fatalf("frame cells = %d, want %d", len(b.frameBuf.Cells), b.contentGrid.W*b.contentGrid.H)
	}
}

func BenchmarkScrollDraw(b *testing.B) {
	b.Run("text", func(b *testing.B) {
		s := scrollPerfSession(b, false)
		dir := 1
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			scrollPerfMove(s, &dir)
			s.draw()
			s.emitPendingFrame()
		}
	})
	b.Run("images", func(b *testing.B) {
		s := scrollPerfSession(b, true)
		dir := 1
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			scrollPerfMove(s, &dir)
			s.draw()
			s.emitPendingFrame()
		}
	})
}

// BenchmarkScrollPresent includes validated frame handoff and ANSI
// presentation to a discard writer, matching what a scroll step costs through
// the engine/front-end seam.
func BenchmarkScrollPresent(b *testing.B) {
	s := scrollPerfSession(b, true)
	sink := s.sessionOut.(*codecSink)
	p := frontend.NewPresenter(io.Discard, true)
	dir := 1
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scrollPerfMove(s, &dir)
		s.draw()
		s.emitPendingFrame()
		p.Reset()
		if err := p.Present(sink.last, 0, false); err != nil {
			b.Fatal(err)
		}
	}
}
