package engine

import (
	"context"
	"time"
)

// imageState is one deferred image batch and its progress.
type imageState struct {
	DeferredImages bool
	ImagesPaused   bool
	ImageTotal     int
	ImageDone      int
	// PendingImageRow is the topmost laid-out row of images whose decoded data
	// arrived while they sat below the viewport. Their layout is deferred until
	// the viewport approaches that row or the end of the document, so a batch
	// far down the page cannot reflow and repaint the visible frame. Zero means
	// nothing is pending.
	PendingImageRow int
	Images          ImageLoader
	ImageCh         chan ImageBatch
	ImageCancel     context.CancelFunc
}

// Deferred-image types live in the engine; the aliases keep the browser
// tests and the event loop on the same values during the migration.
type imageBatch = ImageBatch
type imageTask = ImageTask
type imageLoadResult = ImageLoadResult

// cancelDeferredImageLoad abandons a background image load.
func (b *Session) cancelDeferredImageLoad() { b.CancelDeferredImageLoad() }

// sortImageTasks orders pending images by their position relative to the
// viewport: visible first, then within one viewport, then the rest by distance.
// DOM order is preserved for equal ranks.
func (b *Session) sortImageTasks(tasks []imageTask) {
	b.SortImageTasks(tasks, b.viewportHeight())
}

// startDeferredImageLoad queues the current page's images on a background
// goroutine. The page is already laid out and visible; results arrive on
// ImageCh and are applied by the event loop.
func (b *Session) startDeferredImageLoad() {
	if b.loader == nil {
		b.Images = nil
	} else {
		b.Images = b.loader
	}
	b.StartDeferredImageLoad(b.viewportHeight())
}

// fragmentRows maps each node to the first laid-out row of its own fragments.
func (b *Session) fragmentRows(nodes []*Node) map[*Node]int {
	return b.ImageFragmentRows(nodes)
}

// imageChangeReachesViewport reports whether any changed image starts above
// the current viewport bottom, and returns the topmost laid-out row of the
// images that do not. A node with no laid-out fragment counts as reaching the
// viewport because it cannot be proven to be out of view.
func (b *Session) imageChangeReachesViewport(nodes []*Node) (bool, int) {
	return b.ImageChangeReachesViewport(nodes, b.viewportHeight())
}

// imageNeedsLayoutOnLoad reports whether decoding an image can change its box.
// A background image is paint-only, and an <img> with a definite width and
// height keeps the same cells once the bitmap arrives; those only need a
// repaint. Object-fit other than fill and an intrinsic-driven dimension need a
// layout pass.
func imageNeedsLayoutOnLoad(n *Node) bool {
	if n == nil || n.Style == nil {
		return true
	}
	if n.Tag != "img" {
		return false
	}
	st := n.Style
	if st.ObjectFit != "" && st.ObjectFit != "fill" {
		return true
	}
	fixedW := st.Width.Set && !st.Width.IsAuto()
	fixedH := st.Height.Set && !st.Height.IsAuto() && st.Height.U != UnitPercent
	return !(fixedW && fixedH)
}

// imageRebuildDelay lets a scroll burst finish before the deferred image
// layout runs, so several batches produce one rebuild instead of one each.
const imageRebuildDelay = 250 * time.Millisecond

// scheduleImageRebuild defers an image-driven layout pass in interactive
// sessions and runs it synchronously where no event loop exists.
func (b *Session) scheduleImageRebuild() {
	if b.emitFrames || b.sessionIn != nil {
		b.imageRebuildPending = true
		b.imageRebuildAt = time.Now().Add(imageRebuildDelay)
		return
	}
	b.rebuild()
}

// deferImageRebuild postpones a pending image layout while the user keeps
// scrolling, coalescing the rebuild to the idle point.
func (b *Session) deferImageRebuild() {
	if b.imageRebuildPending {
		b.imageRebuildAt = time.Now().Add(imageRebuildDelay)
	}
}

func (b *Session) flushImageRebuild() bool {
	if !b.imageRebuildPending {
		return false
	}
	b.imageRebuildPending = false
	b.rebuild()
	return true
}

// applyPendingImageLayout lays out deferred images once the viewport is about
// to show them, or once it reaches the end of the document where a taller page
// may be waiting. While every pending image is still below the fold it leaves
// the layout and the frame untouched.
func (b *Session) applyPendingImageLayout() {
	if b.PendingImageRow <= 0 || b.Layout == nil {
		return
	}
	viewH := b.viewportHeight()
	if viewH < 1 {
		viewH = 1
	}
	viewBottom := b.Scroll + viewH
	atBottom := b.Layout.Height > 0 && viewBottom >= b.Layout.Height
	if !atBottom && b.PendingImageRow >= viewBottom {
		return
	}
	b.PendingImageRow = 0
	b.scheduleImageRebuild()
}

// applyDeferredImageBatch installs background image results for the current
// page, rebuilding only when the new images can affect what the viewport shows.
// It reports whether anything changed.
func (b *Session) applyDeferredImageBatch(batch imageBatch) bool {
	if b.Page == nil || batch.Seq != b.LoadSeq || !b.DeferredImages {
		return false
	}
	if b.ImageTotal > 0 {
		b.ImageDone += len(batch.Results)
		if b.ImageDone > b.ImageTotal {
			b.ImageDone = b.ImageTotal
		}
		frac := float64(b.ImageDone) / float64(b.ImageTotal)
		b.Progress = 0.9 + 0.09*frac
	}
	changed := false
	var layoutNodes []*Node
	for _, r := range batch.Results {
		if r.Node == nil {
			continue
		}
		if b.loader == nil || ImageSource(r.Node, b.loader.ViewportPx) != r.Src {
			continue
		}
		if r.Failed {
			r.Node.ImgSrc = r.Src
			r.Node.ImgFailed = true
			continue
		}
		if r.Img != nil {
			r.Node.ImgSrc = r.Src
			r.Node.Img = r.Img
			r.Node.ImgFailed = false
			changed = true
			if imageNeedsLayoutOnLoad(r.Node) {
				layoutNodes = append(layoutNodes, r.Node)
			}
		}
	}
	if batch.Done {
		b.DeferredImages = false
		b.ImageCancel = nil
		b.finishProgress()
	}
	if changed && len(layoutNodes) > 0 {
		if reaches, top := b.imageChangeReachesViewport(layoutNodes); !reaches {
			// The new images sit below the viewport, so their boxes cannot move
			// anything the user can see. Keep the current layout and frame, and
			// lay them out only when the viewport approaches their row.
			if b.PendingImageRow == 0 || top < b.PendingImageRow {
				b.PendingImageRow = top
			}
		} else {
			b.PendingImageRow = 0
			b.scheduleImageRebuild()
		}
	}
	// Fixed-size images and background images only changed pixels, so the
	// caller's repaint picks them up without a layout pass. A batch with only
	// failures or the final done marker still advances the loading bar and
	// footer count.
	return changed || len(batch.Results) > 0 || batch.Done
}

func (b *Session) refreshImages() bool {
	if b.loader == nil {
		b.Images = nil
	} else {
		b.Images = b.loader
	}
	return b.RefreshImages()
}
