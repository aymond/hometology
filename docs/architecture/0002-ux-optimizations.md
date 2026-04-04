# 2. UX Optimizations - Defaults & Dynamic Creation

Date: 2026-04-04

## Status

Accepted

## Context

Users navigating the system encountered friction having to manually reselect their home (Property) and navigating away to define storage objects (Boxes) before being capable of sorting inventory natively.

## Decision

We have enacted two primary user-experience (UX) paradigms natively powered by our decoupled graph model:

1. **Persistent Device-Agnostic Defaults:** 
The explicitly selected `defaultPropertyId` will be synced deeply to the Neo4j `(Profile)` representation of the user, keeping preferences universally synchronized rather than relying dynamically on brittle browser `localStorage` isolated scopes.
2. **Dynamic Creation Prompts:**
Storage units no longer restrict selections rigidly. We use a datalist intercept system. If a typed string natively fails resolution against existing graph nodes, the system halts, fires a `prompt("What type of storage is this? (Box/Shelf/Tote)")`, automatically creates the structure in the backend, and silently commits the item sorting sequence flawlessly.

## Consequences

- The User Repository API is effectively burdened with one new write command.
- Frontend abstractions handle seamless 2-step HTTP execution sequences (`POST /storage` -> `POST /item`) internally without leaking race conditions outwardly.
