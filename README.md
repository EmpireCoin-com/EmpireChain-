# EmpireChain

**EmpireChain** is the planned independent Layer-1 blockchain ecosystem for EmpireCoin, with EMPC as its proposed native asset and Android + web wallets.

> **Status: design / development bootstrap.** No running blockchain or launched Mainnet exists yet. The project targets a direct Mainnet launch and will not establish a separate public Testnet. Local development and private, non-economic validation remain mandatory. Do not send real funds until Mainnet is officially launched and independently reviewed.

## Goals
- Operate an independent blockchain rather than issuing EMPC only on another chain.
- Use a reviewed consensus and application framework.
- Provide verifiable blocks, transactions, balances, and validator participation.
- Build self-custody web and Android wallets and a public block explorer.

## Proposed technology
- Chain application: Cosmos SDK (Go)
- Consensus and P2P: CometBFT
- Web wallet: React / TypeScript
- Android wallet: Kotlin
- Explorer: web app backed by a read-only indexer

Pin mutually compatible, supported dependency releases before implementation.

## Proposed network parameters

| Parameter | Proposal |
|---|---|
| Network | EmpireChain |
| Native asset | EMPC |
| Display precision | 9 decimals |
| Proposed maximum supply | 100,000,000 EMPC |
| Launch strategy | Direct Mainnet; no public Testnet |
| Pre-launch validation | Local and private non-economic environments |
| Mainnet status | Not launched |

Genesis allocation, validator set, fee policy, governance, upgrade process, chain ID, and genesis configuration remain undecided.

## Development and launch stages
1. Finalize protocol architecture, threat model, tokenomics, and genesis decisions.
2. Implement the chain and reproducible local development nodes.
3. Run private multi-node validation with valueless development assets (not a public Testnet).
4. Complete wallet, explorer, validator operations, recovery, monitoring, and backups.
5. Obtain independent security review and resolve critical findings.
6. Publish and verify Mainnet genesis, chain ID, validator set, software release, and official endpoints.
7. Launch Mainnet only after the readiness checklist is approved.

Direct-to-Mainnet does not mean skipping testing. Mainnet activation can be difficult to reverse; local and private validation are mandatory safeguards.

## Security rules
- Never commit mnemonic phrases, private keys, seed files, validator signing keys, API secrets, or production credentials.
- Wallets generate and store keys client-side; servers must never receive recovery phrases.
- Never reuse development keys, genesis files, or balances on Mainnet.
- Do not advertise a test implementation as production-ready.
- Require independent review, reproducible builds, secure validator operations, and an incident-response plan before launch.

## Go implementation

The initial Go token-parameter foundation is in [`chain/`](chain/README.md). It defines EMPC decimal handling and fixed-supply validation with automated tests. It is not yet a running Cosmos SDK chain.

## Documentation
- [Architecture](docs/architecture.md)
- [Token and genesis policy](docs/tokenomics.md)

## License
License selection is pending project-owner approval.
