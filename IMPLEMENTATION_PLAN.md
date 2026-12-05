## Stage 1: Remove towerops_coverage
**Goal**: Drop the resource; the API removed /api/v1/coverages.
**Success Criteria**: Build passes, docs and registration gone.
**Tests**: go test ./...
**Status**: Not Started

## Stage 2: Site, device and maintenance window fields
**Goal**: Field brief, organization_id, device transport/community/intervals/lifecycle, window timezone/uptime/status page/public title, coordinate clearing.
**Success Criteria**: Round-trip tests set and clear each field.
**Tests**: echo-server acceptance tests
**Status**: Not Started

## Stage 3: Integration, organization and escalation policy
**Goal**: Integration credentials and config with removal clearing; org units, alert routing, default escalation policy; policy routing fields.
**Success Criteria**: Request bodies carry the fields; removals send null/false.
**Tests**: echo-server acceptance tests
**Status**: Not Started

## Stage 4: Docs, examples, PR, tag
**Goal**: Docs match schema, examples validate, GitHub PR opened.
**Success Criteria**: tofu validate passes; full suite green.
**Tests**: TF_ACC suite with tofu
**Status**: Not Started
