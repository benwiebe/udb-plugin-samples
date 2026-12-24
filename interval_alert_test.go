package udb_plugin_samples

import udbctx "context"

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"

	"github.com/benwiebe/udb-plugin-library"
	"github.com/benwiebe/udb-plugin-library/types"
	"github.com/benwiebe/udb-plugin-samples/datasources"
)

var _ udb_plugin_library.UdbAlertBoardPlugin = (*UdbSamplePlugin)(nil)

func TestIntervalAlertDemo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const interval = 6 * time.Second
		plugin := &UdbSamplePlugin{}
		if _, exists := plugin.GetBoardMap()["interval-alert"]; exists {
			t.Fatal("interval alert is registered as a regular board")
		}
		board := plugin.GetAlertBoardMap()["interval-alert"]()
		dims := types.BoardDimensions{Width: 64, Height: 32}
		if err := board.Init(udbctx.Background(), nil, dims); err != nil {
			t.Fatal(err)
		}

		source := plugin.GetDatasourceMap()["interval-alert"]()
		if err := source.Init(context.Background(), json.RawMessage(`{"interval":"6s"}`)); err != nil {
			t.Fatal(err)
		}
		events := make(chan types.AlertEvent, 4)
		source.(types.AlertDatasource).SetAlertPublisher(func(event types.AlertEvent) bool {
			events <- event
			return true
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		start := time.Now()
		if err := source.Start(ctx); err != nil {
			t.Fatal(err)
		}
		time.Sleep(interval - time.Nanosecond)
		synctest.Wait()
		if len(events) != 0 {
			t.Fatal("event arrived before one interval elapsed")
		}

		time.Sleep(time.Nanosecond)
		for sequence := uint64(1); sequence <= 2; sequence++ {
			if sequence > 1 {
				time.Sleep(interval)
			}
			synctest.Wait()
			if len(events) != 1 {
				t.Fatalf("tick %d queued %d events, want one", sequence, len(events))
			}
			event := <-events
			if event.Type != board.AlertType() || !event.OccurredAt.Equal(start.Add(time.Duration(sequence)*interval)) ||
				event.ExpiresAt.Sub(event.OccurredAt) != 5*time.Second || event.Duration != 4*time.Second {
				t.Fatalf("unexpected event: %+v", event)
			}
			var payload datasources.IntervalAlertPayload
			if err := json.Unmarshal(event.Payload, &payload); err != nil || payload.Sequence != sequence {
				t.Fatalf("unexpected tick payload %s: %v", event.Payload, err)
			}

			render, err := board.PrepareAlert(udbctx.Background(), event)
			if err != nil {
				t.Fatal(err)
			}
			intro := udbAlertValue(render(udbctx.Background(), types.RenderContext{SlotDuration: event.Duration}))
			details := udbAlertValue(render(udbctx.Background(), types.RenderContext{Elapsed: intro.Duration, SlotDuration: event.Duration}))
			if intro.Duration != 750*time.Millisecond || details.Duration != event.Duration-intro.Duration ||
				intro.Img.Bounds() != details.Img.Bounds() || intro.Img.At(0, 0) == details.Img.At(0, 0) {
				t.Fatalf("expected an intro followed by the details frame, got %+v and %+v", intro, details)
			}
		}
		cancel()
		time.Sleep(interval)
		synctest.Wait()
		if len(events) != 0 {
			t.Fatal("datasource emitted after cancellation")
		}
	})
}

func TestIntervalAlertRejectsInvalidIntervals(t *testing.T) {
	for _, raw := range []string{`{"interval":"-5s"}`, `{"interval":"0s"}`, `{"interval":"five seconds"}`} {
		if err := (&datasources.IntervalAlertDatasource{}).Init(context.Background(), json.RawMessage(raw)); err == nil {
			t.Fatalf("accepted invalid config %s", raw)
		}
	}
}
