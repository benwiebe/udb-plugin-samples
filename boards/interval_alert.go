package boards

import udbctx "context"

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"time"

	"github.com/benwiebe/udb-plugin-library/fonts"
	"github.com/benwiebe/udb-plugin-library/render"
	"github.com/benwiebe/udb-plugin-library/types"
	"github.com/benwiebe/udb-plugin-samples/datasources"
	"golang.org/x/image/font"
)

// IntervalAlertBoard shows a short title followed by the triggering tick and its time.
type IntervalAlertBoard struct {
	bounds image.Rectangle
	intro  types.Animation
}

func (*IntervalAlertBoard) AlertType() string { return datasources.IntervalAlertEventType }

func (b *IntervalAlertBoard) Init(_ udbctx.Context, _ json.RawMessage, dims types.BoardDimensions) error {
	if dims.Width <= 0 || dims.Height <= 0 {
		return fmt.Errorf("display dimensions must be positive")
	}
	b.bounds = image.Rect(0, 0, dims.Width, dims.Height)
	intro := image.NewRGBA(b.bounds)
	draw.Draw(intro, b.bounds, image.NewUniform(color.RGBA{R: 0xff, G: 0xb1, B: 0x38, A: 0xff}), image.Point{}, draw.Src)
	drawAlertLine(intro, b.bounds.Inset(2), "ALERT", color.Black)
	b.intro = types.Animation{{Img: intro, Duration: 750 * time.Millisecond}}
	return nil
}

func (b *IntervalAlertBoard) PrepareAlert(_ udbctx.Context, event types.AlertEvent) (types.AlertRenderer, error) {
	var payload datasources.IntervalAlertPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return nil, fmt.Errorf("decode interval alert payload: %w", err)
	}
	if payload.Sequence == 0 {
		return nil, fmt.Errorf("interval alert payload must have a positive sequence")
	}

	details := image.NewRGBA(b.bounds)
	draw.Draw(details, b.bounds, image.NewUniform(color.RGBA{R: 0x0d, G: 0x16, B: 0x27, A: 0xff}), image.Point{}, draw.Src)
	width, height := b.bounds.Dx(), b.bounds.Dy()
	drawAlertLine(details, image.Rect(0, 0, width, height/2), fmt.Sprintf("TICK %d", payload.Sequence), color.RGBA{R: 0xff, G: 0xb1, B: 0x38, A: 0xff})
	drawAlertLine(details, image.Rect(0, height/2, width, height), event.OccurredAt.Format("15:04:05"), color.White)
	return render.IntroThenDetails(b.intro, render.StillAlert(details), 2*time.Second), nil
}

func drawAlertLine(dst draw.Image, bounds image.Rectangle, text string, ink color.Color) {
	face := fonts.FitBitmapFace(text, bounds.Dx(), bounds.Dy(), fonts.PixelFontAuto)
	defer face.Close()
	drawer := font.Drawer{
		Dst: dst, Src: image.NewUniform(ink), Face: face,
		Dot: render.LineOrigin(bounds, font.MeasureString(face, text), face.Metrics(), render.AlignCenter, render.AlignMiddle),
	}
	drawer.DrawString(text)
}
