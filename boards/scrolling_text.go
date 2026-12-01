package boards

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"time"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"github.com/benwiebe/udb-plugin-library/render"
	"github.com/benwiebe/udb-plugin-library/types"
)

const scrollFrameDuration = 33 * time.Millisecond

// ScrollingTextBoard scrolls a line of text horizontally across the display in a
// continuous loop. Init renders the text to an off-screen buffer, and Render
// draws the visible slice at a position derived from the visit's elapsed time.
//
// Optional JSON config fields:
//   - text:       the string to scroll (default "Hello, World!")
//   - colour:     text colour as a hex string (default white)
//   - background: background colour as a hex string (default black)
//   - speed:      pixels to advance per frame (default 2)
type ScrollingTextBoard struct {
	scroll    render.HorizontalScroll
	dims      types.BoardDimensions
	textBuf   *image.RGBA // full pre-rendered text row, height == dims.Height
	bgUniform *image.Uniform
}

func NewScrollingTextBoard() *ScrollingTextBoard {
	return &ScrollingTextBoard{}
}

func (b *ScrollingTextBoard) GetId() string   { return "scrolling-text" }
func (b *ScrollingTextBoard) GetName() string { return "Scrolling Text" }
func (b *ScrollingTextBoard) GetSupportedDimensions() []types.BoardDimensions {
	return []types.BoardDimensions{}
}
func (b *ScrollingTextBoard) GetType() types.BoardType  { return types.BoardTypeDynamic }
func (b *ScrollingTextBoard) GetDatasourceType() string { return "" }

func (b *ScrollingTextBoard) Init(cfg json.RawMessage, _ types.Datasource, dimensions types.BoardDimensions) error {
	text := "Hello, World!"
	textColour := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	bgColour := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	b.scroll = render.HorizontalScroll{StepInterval: scrollFrameDuration, PixelsPerStep: 2}
	b.dims = dimensions

	if len(cfg) > 0 {
		var parsed struct {
			Text       string `json:"text"`
			Colour     string `json:"colour"`
			Background string `json:"background"`
			Speed      int    `json:"speed"`
		}
		if err := json.Unmarshal(cfg, &parsed); err != nil {
			return err
		}
		if parsed.Text != "" {
			text = parsed.Text
		}
		if parsed.Colour != "" {
			c, err := parseHexColour(parsed.Colour)
			if err != nil {
				return err
			}
			textColour = c
		}
		if parsed.Background != "" {
			c, err := parseHexColour(parsed.Background)
			if err != nil {
				return err
			}
			bgColour = c
		}
		if parsed.Speed != 0 {
			b.scroll.PixelsPerStep = parsed.Speed
		}
	}

	b.bgUniform = &image.Uniform{bgColour}

	// Find the largest font that fits within the display height (with a small margin).
	marginV := int(float64(dimensions.Height) * 0.1)
	innerH := dimensions.Height - 2*marginV
	fontSize := findScrollFontSize(innerH)
	face := truetype.NewFace(clockFont, &truetype.Options{Size: fontSize, DPI: 72})
	defer face.Close()

	advance := font.MeasureString(face, text)
	textBounds := image.Rect(0, 0, advance.Ceil(), dimensions.Height)
	b.textBuf = image.NewRGBA(textBounds)
	draw.Draw(b.textBuf, textBounds, b.bgUniform, image.Point{}, draw.Src)

	inner := image.Rect(0, marginV, textBounds.Max.X, dimensions.Height-marginV)
	drawer := font.Drawer{
		Dst:  b.textBuf,
		Src:  image.NewUniform(textColour),
		Face: face,
		Dot:  render.LineOrigin(inner, advance, face.Metrics(), render.AlignLeft, render.AlignTop),
	}
	drawer.DrawString(text)
	return nil
}

func (b *ScrollingTextBoard) Render(ctx types.RenderContext) types.AnimationFrame {
	viewport := image.Rect(0, 0, b.dims.Width, b.dims.Height)
	img := image.NewRGBA(viewport)
	draw.Draw(img, viewport, b.bgUniform, image.Point{}, draw.Src)
	x := b.scroll.TickerX(ctx.Elapsed, viewport.Dx(), b.textBuf.Bounds().Dx())
	render.DrawRow(img, viewport, b.textBuf, x)
	return types.AnimationFrame{Img: img, Duration: scrollFrameDuration}
}

// findScrollFontSize returns the largest font size whose rendered text height fits within maxH.
func findScrollFontSize(maxH int) float64 {
	lo, hi := 1.0, float64(maxH)*2
	for hi-lo > 0.5 {
		mid := (lo + hi) / 2
		face := truetype.NewFace(clockFont, &truetype.Options{Size: mid, DPI: 72})
		m := face.Metrics()
		h := (m.Ascent + m.Descent).Ceil()
		face.Close()
		if h <= maxH {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
