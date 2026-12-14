# Go module

The module currently contains one interoperability test. From here, `go test -v ./...` decodes the [shared golden example](../packages/contracts/examples/espresso-http.v1.json) and checks required values and Go types. No HTTP request is made. There is no CLI entry point yet.

Add `cmd/brewqa` and internal packages only when working behavior exists. The [component plan](../docs/architecture/component-architecture.md) defines their responsibilities. One module needs no `go.work` file.
