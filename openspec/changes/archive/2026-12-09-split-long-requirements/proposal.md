# Proposal

## Why

`add-report-comments` lengthened two requirements past the 500-character limit, so `openspec validate --specs --strict` fails on `account-login` and `report-detail`. Each of them states two behaviors in one description. This change splits them without changing what the system does.

## What Changes

- `account-login`, «Guest activity moves to the account»: the description keeps what moves and who becomes the author. The rule that only the sign-in started from that guest session moves it becomes its own requirement, «Only the sign-in started from the guest session moves its activity».
- `report-detail`, «The report page shows the report»: the description keeps the order of the page. How the thread of aportes and comments looks becomes its own requirement, «The report page shows aportes and comments in one thread».
- Every existing scenario stays where it is. No behavior, code or contract changes.

## Capabilities

### New Capabilities

### Modified Capabilities
- `account-login`: «Guest activity moves to the account» is split in two; no behavior changes.
- `report-detail`: «The report page shows the report» is split in two; no behavior changes.

## Impact

Only `openspec/specs/account-login/spec.md` and `openspec/specs/report-detail/spec.md`. The `account-login` delta of `add-follow-and-notices`, which modifies the same requirement, is updated to the shorter description.
