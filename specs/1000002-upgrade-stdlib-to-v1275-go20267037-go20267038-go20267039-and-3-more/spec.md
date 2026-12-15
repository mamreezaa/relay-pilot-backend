# Spec: Upgrade stdlib to v1.27.5 (GO-2026-7037, GO-2026-7038, GO-2026-7039 and 3 more) (#1000002)

- **Type:** maintenance
- **Written by:** Relay, from security finding 8

## Intent

The security scan reports stdlib v1.27.4 in mamreezaa/relay-pilot-backend (Go) with GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052. v1.27.5 is the lowest version that fixes all of them.

## Requirements

- **R1:** Upgrade stdlib in mamreezaa/relay-pilot-backend from v1.27.4 to v1.27.5, the lowest version that fixes GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052. (security scan: govulncheck)

## Acceptance criteria

- **AC1 (R1):** The build and tests pass after the upgrade.
  - Example: Given stdlib is at v1.27.5 in mamreezaa/relay-pilot-backend, when the repo's build and tests run, then they pass.
- **AC2 (R1):** The scanner no longer reports GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052.
  - Example: Given the upgrade is merged, when the security scan runs on mamreezaa/relay-pilot-backend, then it reports no GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052 for stdlib.

## Out of scope

- Other packages, and code changes the upgrade doesn't need to build and pass its tests.

## Smoke checklist

- [ ] The build and tests pass on the feature branch.
