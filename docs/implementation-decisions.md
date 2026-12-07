# EmpireChain — Implementation Decisions

**Status:** Working decisions; not authorization to launch Mainnet.

## Framework release family

- Target SDK family: Cosmos SDK 0.55.x.
- Candidate patch release: Cosmos SDK v0.55.2.
- Consensus dependency: CometBFT v0.40.x; SDK v0.55.2 release notes say to bump the app dependency to v0.40.1.
- Pin exact versions only after a clean scaffold build and compatibility tests. Do not use moving main branches.
- The Go foundation currently in this repository is not yet an SDK application.

Sources:
- Cosmos SDK release families: https://github.com/cosmos/docs/blob/main/sdk/latest/release-family.mdx
- Cosmos SDK v0.55.2 release: https://github.com/cosmos/cosmos-sdk/releases

## EMPC monetary invariants

- Display denomination: EMPC.
- Base denomination: uempc.
- Precision: 9 decimal places.
- 1 EMPC = 1,000,000,000 uempc.
- Proposed maximum: 100,000,000 EMPC = 100,000,000,000,000,000 uempc.
- Minting after genesis: intended to be disabled.
- Genesis allocation: not approved; no owner, team, community, validator, or reserve balance is assigned by this document.

## Genesis validation

The initial Go package checks that:
- allocation amounts are integer base units;
- addresses are non-empty;
- total allocations equal the declared genesis supply;
- declared and allocated supply do not exceed the proposed cap.

This is a validation helper only. It is not yet connected to Cosmos SDK bank/module genesis, and it does not replace chain-level invariants or an audited genesis process.

## Not finalized

Chain ID, address prefix, validator identities, genesis time, initial allocation, fees, staking, governance, and upgrade authority require explicit approval before Mainnet genesis is produced.
