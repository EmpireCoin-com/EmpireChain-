# Consensus and Mainnet parameters

**Status:** not configured — design checklist only  
**Last reviewed:** 2026-12-07

This document prevents accidental invention of economic or consensus settings. The values below must be reviewed before a production genesis file is created.

## Already agreed

- Network is an independent Layer-1 chain.
- Mainnet is the intended public launch target.
- Local/private validation is mandatory before launch; no separate public test network is planned.
- Native asset: EMPC.
- Display precision: 9 decimal places.
- Base denomination: `uempc`.
- Proposed maximum supply: 100,000,000 EMPC (100,000,000,000,000,000 uempc).
- Supply is intended to be fixed; post-genesis minting should be disabled.
- Cosmos SDK + CometBFT is the selected framework direction.

## Must be explicitly decided

| Parameter | Current state | Required decision |
|---|---|---|
| Chain ID | Unset | Unique permanent Mainnet chain ID |
| Address prefix | Unset | Human-readable account and validator prefixes |
| Genesis allocation | Unset | Exact recipient addresses and amounts; total must equal genesis supply |
| Initial supply | Unset | Whether all 100M EMPC enter genesis or some remain unissued (fixed cap does not itself require full initial circulation) |
| Validator set | Unset | Initial validator count, operator eligibility, and key custody |
| Staking model | Unset | Bonding, unbonding, slashing, delegation, and minimum self-bond rules |
| Consensus parameters | Upstream defaults only | Block limits, evidence rules, and timing after load/security review |
| Transaction fees | Unset | Minimum gas price, fee denomination, and fee destination |
| Governance | Unset | Proposal types, voting period, quorum, threshold, and emergency process |
| Upgrade process | Unset | Coordinated upgrade policy and signer/validator communications |
| RPC/API exposure | Unset | Public endpoints, rate limits, firewall policy, and monitoring |
| Explorer indexing | Unset | Data retention, indexing, and public API policy |

## Non-negotiable genesis checks

1. Sum of all genesis allocations must equal the declared genesis supply.
2. Declared genesis supply must not exceed 100,000,000 EMPC.
3. Every recipient must be a valid address for the final approved prefix.
4. No production address or private key may be a placeholder.
5. The genesis file must be reproducible, reviewed, checksummed, and published before validators initialize.
6. The binary version, SDK/CometBFT versions, genesis checksum, and chain ID must match across all initial validators.

## Mainnet launch gates

- [ ] Stable and supported SDK / CometBFT / build-tool versions selected and pinned.
- [ ] Actual node application compiles reproducibly in CI.
- [ ] EMPC supply and genesis validation are integrated into the real application.
- [ ] Unit, integration, state-machine, and adversarial tests pass.
- [ ] Local multi-node private network reaches consensus and survives restart.
- [ ] Transaction replay, duplicate delivery, invalid signatures, malformed genesis, and supply-boundary cases tested.
- [ ] Validator operations, backups, monitoring, incident response, and key custody reviewed.
- [ ] Independent security review completed.
- [ ] Genesis allocation and all economic parameters explicitly approved.
- [ ] Mainnet launch authorization explicitly given.

**No production genesis, validator keys, live RPC endpoint, or Mainnet launch is created by this checklist.**
