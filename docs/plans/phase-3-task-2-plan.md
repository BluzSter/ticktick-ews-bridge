# Phase 3 Task 2 Plan: Packaging And Runbook

**Phase:** 3
**Task:** 2
**Related Spec:** `docs/specs/phase-3-task-2-spec.md`
**Depends on:** `docs/plans/phase-3-task-1-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Create: `Dockerfile`
- Create: `.env.example`
- Create: `docs/runbook/ticktick-ews-bridge.md`
- Optionally create: `deploy/systemd/ticktick-ews-bridge.service`
- Test: startup smoke via container command

- [x] **Step 1: Add deployment packaging for local and prod-like environments**
- [x] **Step 2: Document required secrets and config variables**
- [x] **Step 3: Document first-run validation and troubleshooting**
- [x] **Step 4: Validate container and service startup with example config**
- [x] **Step 5: Commit `docs(runbook): add deployment and operations guide`**

**Acceptance:**
- operator can configure TickTick and EWS credentials
- operator can run first sync and verify expected EWS event creation
- runbook covers failure recovery and troubleshooting basics
