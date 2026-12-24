package boards

import udbctx "context"

import (
	"image"
	"reflect"
	"testing"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

func TestScrollingTextUsesVisitElapsedTime(t *testing.T) {
	b := NewScrollingTextBoard()
	if err := b.Init(udbctx.Background(), nil, nil, types.BoardDimensions{Width: 64, Height: 32}); err != nil {
		t.Fatal(err)
	}
	pix := func(ctx types.RenderContext) []uint8 {
		return udbRenderValue(b.Render(udbctx.Background(), ctx)).Img.(*image.RGBA).Pix
	}

	now := time.Now()
	start := pix(types.RenderContext{Now: now})
	elapsed := 20 * scrollFrameDuration
	mid := pix(types.RenderContext{Now: now.Add(elapsed), Elapsed: elapsed})
	if reflect.DeepEqual(start, mid) {
		t.Fatal("text did not scroll during the visit")
	}
	if again := pix(types.RenderContext{Now: now.Add(elapsed), Elapsed: elapsed}); !reflect.DeepEqual(mid, again) {
		t.Fatal("an extra render at the same elapsed time moved the text")
	}
	if again := pix(types.RenderContext{Now: now.Add(time.Minute)}); !reflect.DeepEqual(start, again) {
		t.Fatal("a new visit did not restart the scroll from the right edge")
	}
}
