# EmpireChain — Initial Architecture

**Status:** Proposed, not a production specification. **Target: direct Mainnet launch; no separate public Testnet.**

## 1. System overview

```text
Android Wallet ─┐
                ├── HTTPS / RPC ── Read/API Gateway ── EmpireChain full nodes
Web Wallet ─────┘                                  │
                                                   ├── CometBFT P2P + consensus
                                                   └── Cosmos SDK application state
Explorer UI ───────── Read-only indexer / RPC ─────┘
Validator operators ── secured node + signer ──────┘
```

Wallets construct and sign transactions locally. Nodes verify transactions and consensus commits blocks. The explorer is read-only and is not the source of truth for balances.

## 2. Proposed framework
- Cosmos SDK: application modules, account and bank state, transactions, governance building blocks.
- CometBFT: peer-to-peer block propagation and Byzantine fault-tolerant consensus.
- Use supported, mutually compatible tagged releases; pin versions and document upgrades.
- Do not invent custom cryptography or consensus.

## 3. Pre-Mainnet validation

There will be no separate public Testnet. The implementation must still be validated locally and privately, with no real economic value.

1. Reproducible build from a clean checkout.
2. Fresh local development genesis and single-node development validator.
3. Private multi-node simulations on isolated infrastructure.
4. Signed development transfers and direct node verification of transactions, heights, and balances.
5. Automated tests for invalid signatures, insufficient funds, replay protection, supply conservation, upgrades, and recovery.
6. Tests for validator restart, peer failure, network partition, state recovery, backups, monitoring, and incident response.

A local/private development network is not Mainnet or a public Testnet. Never reuse development keys or genesis files on Mainnet.

## 4. Mainnet launch requirements

Before publishing Mainnet genesis:
- Finalize chain ID, address prefix, genesis time, initial balances, and total supply.
- Select and verify an independently operated initial validator set.
- Define validator admission/removal, downtime handling, key custody, backups, monitoring, and incident response.
- Complete independent security review and resolve critical/high-severity findings.
- Publish reproducible release artifacts and verify checksums.
- Test wallet signing and backup/recovery against the exact Mainnet configuration.
- Establish RPC infrastructure, rate limits, DDoS protections, monitoring, and geographically distributed backups.
- Publish genesis hash, chain ID, software version, RPC endpoints, explorer, and wallet sources.
- Require a documented go/no-go approval before activation.

Mainnet activation is a high-impact event; do not launch merely to meet a schedule.

## 5. Wallet security
- Generate keys on-device with maintained cryptographic libraries.
- Use reviewed key derivation and signing formats supported by the chain.
- Encrypt locally stored key material using platform security facilities.
- Never transmit or log recovery phrases or private keys.
- Show chain identity, destination, amount, fee, and transaction details before signing.
- Verify chain ID and transaction results; provide tested backup and recovery guidance.

## 6. API and explorer
Expose node RPC through a controlled gateway. The explorer indexes committed blocks and transactions and reports status accurately. Never expose validator signing interfaces or unrestricted admin endpoints publicly.

## 7. Decisions still required
- Chain ID and address prefix.
- Compatible Cosmos SDK / CometBFT release pair.
- Validator admission model and initial validator set.
- Fee denomination and fee policy.
- Staking and how it interacts with fixed supply.
- Governance and emergency upgrade policy.
- Genesis allocation and custody process.
- Wallet derivation standard and address format.
- RPC hosting, monitoring, backups, and geographic distribution.

Approve and record these decisions before generating Mainnet genesis.
