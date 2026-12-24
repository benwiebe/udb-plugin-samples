package datasources

import (
	"context"
	"testing"
)

func TestReadinessChannelIsStable(t *testing.T) {
	d := &IntervalAlertDatasource{}
	ready := d.Ready()
	if ready == nil || ready != d.Ready() {
		t.Fatal("readiness channel is not stable")
	}
	select {
	case <-ready:
		t.Fatal("ready before Init")
	default:
	}
	if err := d.Init(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
	default:
		t.Fatal("valid initial state did not become ready")
	}
	if err := d.Stop(); err != nil {
		t.Fatal(err)
	}
}
