# Phase 4 Task 1 Spec: Bootstrap Exact-Title Relink

**Phase:** 4
**Task:** 1
**Status:** Proposed

## Problem

If the bridge starts with an empty SQLite mapping store but Exchange already contains events created earlier for the same TickTick tasks, the current sync flow treats every task as new and creates duplicate EWS events.

## Decision

Add bootstrap-only deduplication for the happy path:

- detect whether the mapping store is empty at the start of a sync cycle
- when no mapping exists for a task and bootstrap mode is active, search EWS by exact title
- if there is exactly one EWS match, relink the TickTick task to that event instead of creating a new one

Once a mapping exists, the current steady-state checksum/update/delete behavior remains unchanged.

## Scope

- outbound EWS lookup capability for exact-title search
- mapping-store capability to detect empty bootstrap state
- application branching for the single-match relink path
- operator-visible `deduplicated` outcome in CLI output

## Out Of Scope

- ambiguity handling for multi-match results
- fuzzy matching or title normalization
- any dedup behavior after the mapping store is no longer empty

## Acceptance Criteria

- with empty SQLite state and one exact EWS title match, `sync once` updates or relinks the existing event instead of creating a duplicate
- the mapping store persists the relinked EWS event ID and change key
- rerunning the same task after relink follows the normal mapped-task path
