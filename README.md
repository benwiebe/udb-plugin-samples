# udb-plugin-samples
Sample plugin for the UDB project which contains simple boards and datasources for demo and example purposes.

## Compatibility

This development branch targets UDB Core 1.0.0 and
`udb-plugin-library` 1.0.0 or later compatible v1 releases. Use Core's
`go.work` for development until the coordinated releases are published.

## Interval alert demo

The `interval-alert` datasource emits a demo event each time its timer ticks.
The alert board briefly shows an amber **ALERT** title, then shows the tick
number and the time it occurred. Core resumes its normal rotation after the visit.

Try [the example configuration](examples/interval-alert.json) with a Core
build that includes this checkout of Samples. For local development, use
Core's `go.work` and build with `make build`. Copy the example to
`config.json` in the directory you run UDB from and open
[the HTTP preview](http://localhost:8080).

Set `datasources[].config.interval` on the demo datasource to a positive Go
duration such as `"15s"` or `"1m"`. The default is `"15s"`, and the first
alert fires after one full interval. Each event requests a four-second visit.
Use an interval longer than four seconds to leave time for the regular rotation.
