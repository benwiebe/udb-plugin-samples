package boards

import (
	"image"
	"reflect"
	"testing"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

func TestScrollingTextRestartsOnEachVisit(t *testing.T) {
	b := NewScrollingTextBoard()
	if err := b.Init(nil, nil, types.BoardDimensions{Width: 64, Height: 32}); err != nil {
		t.Fatal(err)
	}
	pix := func(ctx types.RenderContext) []uint8 { return b.Render(ctx).Img.(*image.RGBA).Pix }

	now := time.Now()
	first := pix(types.RenderContext{Now: now})
	for i := 1; i <= 20; i++ {
		pix(types.RenderContext{Now: now, Elapsed: time.Duration(i) * 33 * time.Millisecond})
	}
	if mid := pix(types.RenderContext{Now: now, Elapsed: time.Second}); reflect.DeepEqual(first, mid) {
		t.Fatal("text did not scroll during the visit")
	}
	if again := pix(types.RenderContext{Now: now}); !reflect.DeepEqual(first, again) {
		t.Fatal("a new visit did not restart the scroll from the right edge")
	}
}
