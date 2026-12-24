package boards

import udbctx "context"

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"os"

	"github.com/benwiebe/udb-plugin-library/render"
	"github.com/benwiebe/udb-plugin-library/types"
	xdraw "golang.org/x/image/draw"
)

//go:embed assets/sample.gif
var defaultGIFBytes []byte

// GifBoard plays a GIF using the plugin library's visit-relative GIF helper.
// Optional settings are path, loopContinuously, maxWidth, maxHeight, maxFrames,
// and maxCachedBytes. Omitted limits use the helper defaults.
type GifBoard struct {
	animation  *render.GIFAnimation
	dimensions types.BoardDimensions
	previous   image.Image
	scaled     image.Image
}

func NewGifBoard() *GifBoard                                      { return &GifBoard{} }
func (*GifBoard) GetId() string                                   { return "gif" }
func (*GifBoard) GetName() string                                 { return "Animated GIF" }
func (*GifBoard) GetSupportedDimensions() []types.BoardDimensions { return nil }
func (*GifBoard) GetDatasourceType() string                       { return "" }

func (b *GifBoard) Init(ctx udbctx.Context, cfg json.RawMessage, _ types.Datasource, dimensions types.BoardDimensions) error {
	var options struct {
		Path             string `json:"path"`
		LoopContinuously bool   `json:"loopContinuously"`
		MaxWidth         int    `json:"maxWidth"`
		MaxHeight        int    `json:"maxHeight"`
		MaxFrames        int    `json:"maxFrames"`
		MaxCachedBytes   int64  `json:"maxCachedBytes"`
	}
	if len(cfg) > 0 {
		if err := json.Unmarshal(cfg, &options); err != nil {
			return fmt.Errorf("gif: invalid config: %w", err)
		}
	}
	if dimensions.Width <= 0 || dimensions.Height <= 0 {
		return fmt.Errorf("gif: display dimensions must be positive")
	}
	var reader io.Reader = bytes.NewReader(defaultGIFBytes)
	if options.Path != "" {
		file, err := os.Open(options.Path)
		if err != nil {
			return fmt.Errorf("gif: open %q: %w", options.Path, err)
		}
		defer file.Close()
		reader = file
	}
	animation, err := render.DecodeGIF(ctx, reader, render.GIFOptions{
		LoopContinuously: options.LoopContinuously,
		Limits:           render.GIFLimits{MaxWidth: options.MaxWidth, MaxHeight: options.MaxHeight, MaxFrames: options.MaxFrames, MaxCachedBytes: options.MaxCachedBytes},
	})
	if err != nil {
		return err
	}
	b.animation, b.dimensions, b.previous, b.scaled = animation, dimensions, nil, nil
	return nil
}

func (b *GifBoard) Render(_ udbctx.Context, ctx types.RenderContext) (types.AnimationFrame, error) {
	frame, err := b.animation.Frame(ctx.Elapsed)
	if err != nil {
		return types.AnimationFrame{}, err
	}
	if frame.Img != b.previous {
		b.previous = frame.Img
		b.scaled = fitGIFFrame(frame.Img, b.dimensions)
	}
	frame.Img = b.scaled
	return frame, nil
}

// fitGIFFrame uses nearest-neighbor sampling and letterboxes without cropping.
func fitGIFFrame(source image.Image, dimensions types.BoardDimensions) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, dimensions.Width, dimensions.Height))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	bounds := source.Bounds()
	scale := min(float64(dimensions.Width)/float64(bounds.Dx()), float64(dimensions.Height)/float64(bounds.Dy()))
	width, height := max(1, int(float64(bounds.Dx())*scale)), max(1, int(float64(bounds.Dy())*scale))
	left, top := (dimensions.Width-width)/2, (dimensions.Height-height)/2
	xdraw.NearestNeighbor.Scale(dst, image.Rect(left, top, left+width, top+height), source, bounds, draw.Over, nil)
	return dst
}
