# Plan: upgrade-stdlib-to-v1275-go20267037-go20267038-go20267039-and-3-more

- Status: approved
- Spec: `specs/1000001-upgrade-stdlib-to-v1275-go20267037-go20267038-go20267039-and-3-more/spec.md`

## Approach

Upgrade stdlib to v1.27.5 with the Go package tool and update the lock file. Change code only where the upgrade breaks the build or the tests.

## Slices

### S1: Upgrade stdlib to v1.27.5
- ACs: AC1, AC2, AC3, AC4, AC5, AC6
- Repo: mamreezaa/relay-pilot-backend
- Depends on: none
