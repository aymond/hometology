# 3. Bulk Reorganization & Destructive Isolation

Date: 2026-04-04

## Status

Accepted

## Context

Inventory management realistically relies on bulk movements (consolidating boxes, clearing rooms en masse, or deleting multiple items). Exposing destructive options natively on the standard UI dashboard created psychological friction and cluttered the interface.

## Decision

We have decided against employing modal "Edit" states locally on `index.html`. Instead, we completely uncouple massive write/delete structures onto a dedicated structural page context (`reorganize.html`).

Additionally, empty storage structures conceptually remain visible indefinitely marked gracefully as `(Empty)`, allowing the user persistent reference to physical infrastructure until they deliberately visit the Reorganization pipeline to execute the explicit `DELETE` operations.

## Consequences

- The Backend has drastically grown to support robust N-operation bulk endpoints cleanly wrapping arrays securely over Cypher `UNWIND`.
- The Frontend routing maps three static pillars globally: `Profile` <-> `App` <-> `Reorganize` ensuring distinct scopes of responsibilities natively.
