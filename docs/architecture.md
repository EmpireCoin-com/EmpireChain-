# EmpireChain — Initial Architecture

**Status:** Proposed; not a production protocol specification.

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

The wallet is a client, not a custodian. It constructs and signs transactions locally. Nodes verify transactions and consensus commits the ordered blocks. The explorer is an independent read-only view and must not be treated as the source of truth for balances.

## 2. Proposed chain framework

- Cosmos SDK provides application modules, account and bank state, transaction handling, and governance building blocks.
- CometBFT provides peer-to-peer block propagation and Byzantine fault-tolerant consensus.
- Use supported, mutually compatible tagged releases. Pin all versions in source control and document upgrade procedures.
- Do not write a custom signature scheme, hash function, or consensus algorithm.

## 3. First milestone: local development chain

The first runnable milestone should:
1. Build reproducibly from a clean checkout.
2. Initialize a fresh local chain from a documented genesis configuration.
3. Start one local validator for development only.
4. Expose local RPC for queries and transaction broadcast.
5. Create two test accounts and demonstrate a signed transfer.
6. Verify the resulting transaction, block height, and balances using node queries.
7. Include automated tests for invalid signatures, insufficient funds, replay protection, and supply conservation.

A single-node local chain is not decentralized and is not a public testnet.

## 4. Multi-validator testnet

Before calling anything a public testnet:
- Run validators on independently administered machines and networks.
- Keep validator consensus keys private and outside the repository.
- Define validator onboarding, removal, downtime handling, backups, monitoring, and incident response.
- Test node restart, state sync, peer failure, network partition, and software upgrade procedures.
- Publish genesis hash, chain ID, software version, RPC endpoints, and validator instructions.

## 5. Wallet security requirements

- Generate keys on the user's device using a maintained cryptographic library.
- Use standard, reviewed key derivation and transaction-signing formats supported by the chosen chain.
- Encrypt locally stored key material using platform security facilities where available.
- Never transmit or log recovery phrases or private keys.
- Show chain identity, destination, amount, fee, and transaction details before signing.
- Protect against malicious RPC responses; verify chain ID and transaction results.
- Include backup and recovery guidance and test it before release.

## 6. Network API and explorer

Initially expose node RPC only through a controlled gateway. The explorer should index committed blocks and transactions, show confirmations/finality status, and clearly label testnet data. Do not expose validator signing interfaces or unrestricted administrative endpoints to the public internet.

## 7. Decisions still required

- Chain ID and address prefix.
- Exact Cosmos SDK / CometBFT compatible release pair.
- Validator admission model and initial validator set.
- Fee denomination and fee policy.
- Whether staking is enabled at launch and how fixed supply interacts with staking rewards.
- Governance and emergency upgrade policy.
- Genesis allocation and custody process.
- Wallet derivation standard and address format.
- RPC hosting, monitoring, backups, and geographic distribution.

These choices must be recorded before generating a public genesis file.