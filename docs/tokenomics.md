# EMPC — Proposed Token and Genesis Policy

**Status:** Draft for owner approval. These are design targets, not deployed network parameters.

## Proposed asset

| Field | Proposed value |
|---|---|
| Network | EmpireChain |
| Native asset display name | EmpireCoin |
| Ticker | EMPC |
| Display decimals | 9 |
| Proposed maximum supply | 100,000,000 EMPC |
| Base-unit conversion | 1 EMPC = 1,000,000,000 base units |

The base denomination is tentatively named `uempc`. The final denomination and metadata must be fixed in the chain's genesis and application configuration.

## Fixed-supply requirement

The intended policy is a fixed maximum supply of 100,000,000 EMPC. The implementation must:
- Create the initial supply only through the audited genesis allocation.
- Disable or omit any ongoing inflation/mint mechanism unless the owner explicitly changes the policy.
- Prevent unauthorized minting through module permissions and governance configuration.
- Preserve supply accounting across transfers, fees, staking, and upgrades.
- Include tests proving that no transaction or privileged account can increase total supply after genesis.

Fees that are burned, redirected, or held in a community pool must be explicitly documented. Staking rewards must not silently introduce inflation; if staking is enabled, its reward model must be decided before testnet genesis.

## Genesis allocation

No allocation percentages or owner wallet address are hard-coded in this draft. Before testnet genesis, approve and publish:
- Total initial supply.
- Allocation categories and exact amounts.
- Destination addresses and vesting/lockup rules, if any.
- Validator and community allocations, if any.
- Whether the testnet uses valueless test tokens separate from mainnet EMPC.

Never place private keys or recovery phrases in genesis files or this repository.

## Migration from existing EMPC on TON

The existing TON Jetton and a future EmpireChain native EMPC are separate assets on separate ledgers. They do not become interchangeable automatically. Any migration or bridge requires a separately designed, independently audited mechanism, transparent conversion rules, supply accounting, and a clear user claim process. Do not promise a conversion rate or accept deposits until that design is approved and tested.

## Approval checklist

- [ ] Confirm 100,000,000 maximum supply.
- [ ] Confirm 9 display decimals.
- [ ] Approve base denomination.
- [ ] Approve genesis allocations and vesting.
- [ ] Decide fee handling.
- [ ] Decide staking and validator reward policy.
- [ ] Approve TON migration policy (or explicitly defer it).
- [ ] Publish testnet-only disclaimer and genesis hash.