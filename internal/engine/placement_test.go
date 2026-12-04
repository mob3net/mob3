package engine

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestPlacementCacheKeepsVisibleBeyondOldEntryCap(t *testing.T) {
	s := NewEmptySession()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	const count = 100
	placements := make([]ImagePlacement, 0, count)
	for i := 0; i < count; i++ {
		placements = append(placements, ImagePlacement{
			Img: img, Src: fmt.Sprintf("x%d", i),
			X: i % 10, Y: i / 10, W: 4, H: 4,
			RowStart: 0, TotalRows: 4,
		})
	}
	out := s.ProtocolPlacements(nil, placements, 40, 40)
	if len(out) != count {
		t.Fatalf("placements = %d, want %d", len(out), count)
	}
	if len(s.placementCache) != count {
		t.Fatalf("placement cache = %d, want %d", len(s.placementCache), count)
	}
}

func TestProtocolPlacementsSendsImageDataOnce(t *testing.T) {
	s := NewEmptySession()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	p := ImagePlacement{Img: img, Src: "x", X: 0, Y: 0, W: 4, H: 4, RowStart: 0, TotalRows: 4}
	first := s.ProtocolPlacements(nil, []ImagePlacement{p}, 8, 8)
	if len(first) != 1 || len(first[0].Data) == 0 {
		t.Fatalf("first placement = %+v", first)
	}
	second := s.ProtocolPlacements(nil, []ImagePlacement{p}, 8, 8)
	if len(second) != 1 || len(second[0].Data) != 0 {
		t.Fatalf("second placement repeated data: %+v", second)
	}
	s.InvalidateImages(protocol.ImageData{Keys: []string{first[0].Key}})
	third := s.ProtocolPlacements(nil, []ImagePlacement{p}, 8, 8)
	if len(third) != 1 || len(third[0].Data) == 0 {
		t.Fatalf("invalidated placement did not resend data: %+v", third)
	}
}

func TestProtocolPlacementsScaleBeforeEncode(t *testing.T) {
	s := NewEmptySession()
	s.CellW, s.CellH = 8, 16
	img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	p := ImagePlacement{Img: img, Src: "big", X: 0, Y: 0, W: 10, H: 5, RowStart: 0, TotalRows: 10}
	out := s.ProtocolPlacements(nil, []ImagePlacement{p}, 20, 20)
	if len(out) != 1 {
		t.Fatalf("placements = %d", len(out))
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out[0].Data))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 80 || cfg.Height != 160 {
		t.Fatalf("encoded image = %dx%d, want 80x160", cfg.Width, cfg.Height)
	}
}

func TestPlacementCacheEvictsOldestNonLive(t *testing.T) {
	s := NewEmptySession()
	s.placementBudget = 12
	s.placementCache = make(map[placementKey]*placementEntry)
	for i := 0; i < 5; i++ {
		key := placementKey{src: fmt.Sprintf("k%d", i)}
		s.placementCache[key] = &placementEntry{
			id: i + 1, data: make([]byte, 4), used: uint64(i),
		}
		s.placementBytes += 4
	}
	liveKey := placementKey{src: "k4"}
	s.evictPlacements(map[placementKey]struct{}{liveKey: {}})
	if _, ok := s.placementCache[liveKey]; !ok {
		t.Fatal("live placement was evicted")
	}
	for i := 0; i < 2; i++ {
		if _, ok := s.placementCache[placementKey{src: fmt.Sprintf("k%d", i)}]; ok {
			t.Fatalf("old placement k%d was retained", i)
		}
	}
	if s.placementBytes > s.placementBudget {
		t.Fatalf("placement bytes = %d, budget = %d", s.placementBytes, s.placementBudget)
	}
}
