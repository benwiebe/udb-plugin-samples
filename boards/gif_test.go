package boards

import udbctx "context"

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

func gifFile(t *testing.T) string {
	t.Helper()
	palette := color.Palette{color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}}
	first := image.NewPaletted(image.Rect(0, 0, 2, 1), palette)
	second := image.NewPaletted(image.Rect(0, 0, 2, 1), palette)
	for i := range second.Pix {
		second.Pix[i] = 1
	}
	animation := &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{2, 3}, LoopCount: -1, Config: image.Config{Width: 2, Height: 1, ColorModel: palette}}
	var encoded bytes.Buffer
	if err := gif.EncodeAll(&encoded, animation); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "sample.gif")
	if err := os.WriteFile(path, encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGifBoardUsesVisitRelativeFramesAndFileLoopCount(t *testing.T) {
	path := gifFile(t)
	cfg, _ := json.Marshal(map[string]any{"path": path})
	b := NewGifBoard()
	if err := b.Init(udbctx.Background(), cfg, nil, types.BoardDimensions{Width: 8, Height: 8}); err != nil {
		t.Fatal(err)
	}
	if _, ok := any(b).(types.DynamicBoard); !ok {
		t.Fatal("GIF board is not dynamic")
	}
	first := udbRenderValue(b.Render(udbctx.Background(), types.RenderContext{}))
	if first.Duration != 20*time.Millisecond || color.RGBAModel.Convert(first.Img.At(0, 2)) != (color.RGBA{R: 255, A: 255}) || color.RGBAModel.Convert(first.Img.At(0, 0)) != (color.RGBA{A: 255}) {
		t.Fatal("first frame was not scaled and padded")
	}
	last := udbRenderValue(b.Render(udbctx.Background(), types.RenderContext{Elapsed: 60 * time.Millisecond}))
	if last.Duration <= time.Hour || color.RGBAModel.Convert(last.Img.At(0, 2)) != (color.RGBA{G: 255, A: 255}) {
		t.Fatal("finite playback did not hold its last frame")
	}
}

func TestGifBoardCanLoopContinuouslyAndRejectLimit(t *testing.T) {
	path := gifFile(t)
	cfg, _ := json.Marshal(map[string]any{"path": path, "loopContinuously": true})
	b := NewGifBoard()
	if err := b.Init(udbctx.Background(), cfg, nil, types.BoardDimensions{Width: 8, Height: 8}); err != nil {
		t.Fatal(err)
	}
	frame := udbRenderValue(b.Render(udbctx.Background(), types.RenderContext{Elapsed: 50 * time.Millisecond}))
	if frame.Duration != 20*time.Millisecond || color.RGBAModel.Convert(frame.Img.At(0, 2)) != (color.RGBA{R: 255, A: 255}) {
		t.Fatal("continuous playback did not loop")
	}
	cfg, _ = json.Marshal(map[string]any{"path": path, "maxFrames": 1})
	if err := NewGifBoard().Init(udbctx.Background(), cfg, nil, types.BoardDimensions{Width: 8, Height: 8}); err == nil {
		t.Fatal("GIF exceeding configured frame limit was accepted")
	}
}

func TestGifBoardEmbeddedSample(t *testing.T) {
	b := NewGifBoard()
	if err := b.Init(udbctx.Background(), nil, nil, types.BoardDimensions{Width: 64, Height: 32}); err != nil {
		t.Fatal(err)
	}
	frame := udbRenderValue(b.Render(udbctx.Background(), types.RenderContext{}))
	if frame.Img == nil || frame.Img.Bounds().Dx() != 64 || frame.Img.Bounds().Dy() != 32 || frame.Duration <= 0 {
		t.Fatal("embedded GIF produced an invalid frame")
	}
}
