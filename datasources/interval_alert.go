package datasources

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

const (
	IntervalAlertEventType = "benwiebe/udb-plugin-samples/interval-alert"
	defaultAlertInterval   = 15 * time.Second
	alertDuration          = 4 * time.Second
	alertLifetime          = 5 * time.Second
)

// IntervalAlertPayload identifies the tick that produced an alert.
type IntervalAlertPayload struct {
	Sequence uint64 `json:"sequence"`
}

// IntervalAlertDatasource publishes one demo alert per timer tick.
type IntervalAlertDatasource struct {
	interval time.Duration
	publish  types.AlertPublisher
}

func (*IntervalAlertDatasource) GetId() string                              { return "interval-alert" }
func (*IntervalAlertDatasource) GetName() string                            { return "Interval Alert" }
func (*IntervalAlertDatasource) GetType() string                            { return IntervalAlertEventType }
func (*IntervalAlertDatasource) GetData() any                               { return nil }
func (*IntervalAlertDatasource) DataChanged() <-chan struct{}               { return nil }
func (*IntervalAlertDatasource) AlertTypes() []string                       { return []string{IntervalAlertEventType} }
func (d *IntervalAlertDatasource) SetAlertPublisher(p types.AlertPublisher) { d.publish = p }

func (d *IntervalAlertDatasource) Init(raw json.RawMessage) error {
	cfg := struct {
		Interval string `json:"interval"`
	}{Interval: defaultAlertInterval.String()}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return err
		}
	}
	interval, err := time.ParseDuration(cfg.Interval)
	if err != nil {
		return fmt.Errorf("interval: %w", err)
	}
	if interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	d.interval = interval
	return nil
}

func (d *IntervalAlertDatasource) Start(ctx context.Context) error {
	publish := d.publish
	if publish == nil || ctx.Err() != nil {
		return nil
	}

	ticker := time.NewTicker(d.interval)
	go func() {
		defer ticker.Stop()
		var sequence uint64
		for {
			select {
			case <-ctx.Done():
				return
			case occurredAt := <-ticker.C:
				if ctx.Err() != nil {
					return
				}
				sequence++
				// This payload contains only an integer and always marshals.
				payload, _ := json.Marshal(IntervalAlertPayload{Sequence: sequence})
				publish(types.AlertEvent{
					Type: IntervalAlertEventType, OccurredAt: occurredAt,
					ExpiresAt: occurredAt.Add(alertLifetime), Duration: alertDuration, Payload: payload,
				})
			}
		}
	}()
	return nil
}
