# Phase 4 Task 2 Spec: Bootstrap Ambiguity Handling And Operator Visibility

**Phase:** 4
**Task:** 2
**Status:** Proposed

## Problem

After bootstrap exact-title lookup exists, the bridge still needs deterministic behavior for non-happy-path results:

- zero matches should keep the existing create behavior
- more than one match must not silently relink or create a duplicate
- operators need visible output that explains what happened during bootstrap mode

## Decision

Extend the bootstrap flow with explicit ambiguity handling:

- `0 matches` falls back to the current create path
- `1 match` uses the relink path from task 1
- `>1 matches` marks the task as ambiguous, skips create/update for that task, and continues the cycle

The CLI summary should expose `ambiguous` alongside the existing counters, and the runbook should document how operators resolve the situation.

## Scope

- unit and component coverage for zero-match and multi-match cases
- EWS integration coverage for multiple `ItemId` values
- application behavior that records ambiguity without failing the whole sync cycle
- runbook and README updates for first-run dedup semantics

## Out Of Scope

- automatic ambiguity resolution
- fuzzy or field-by-field conflict scoring
- database schema changes

## Acceptance Criteria

- multi-match results do not create or update EWS events
- ambiguity remains visible in CLI output and summary counters
- zero-match behavior still creates a new event
- steady-state runs with non-empty SQLite state do not invoke bootstrap lookup
