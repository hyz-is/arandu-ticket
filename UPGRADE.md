# Upgrade Guide

## Unreleased

## v0.1.1

Needs Framework v0.67.0, Hesape v0.88.0 and Kyse v0.45.0 or newer; the module
does not compile with Kyse v0.44.0 any more. An application on v0.1.0 that
published the views keeps them, and they draw a table the new Kyse refuses
(`Query`, `SortKey`, `SortDir` and `Selected` are not fields of the new
`DataTableProps`): run `aru vendor:publish --tag=view` to see the difference, and
move the two lists to `State: data.TableState()` and the new `Lines`
(`data.TableLines()`), as the published `index` and `admin/index` now do. The
application's own catalogue keys `ticket.table.showing`, `ticket.table.per_page`
and `ticket.table.page` mean nothing now, and the new keys are listed in
`resources/lang`.

## v0.1.0

First release: nothing to upgrade from. A new installation reads the README, in
this order: `go get`, the wiring (`TeamTenant` is the one required setting), the
actions in the arandu-permission catalogue, `aru migrate`, and
`aru vendor:publish` with `aru view:build` for the screens. The package requires
Framework v0.66.0, Hesape v0.85.0, arandu-activitylog v0.7.0 and
arandu-markdown v0.4.0, and Go 1.26.10.

