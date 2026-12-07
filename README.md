# EmpireChain

**EmpireChain** is the planned independent Layer-1 blockchain ecosystem for the EmpireCoin project, with EMPC as its proposed native asset and Android + web wallets.

> **Current status: design / development bootstrap.** This repository does not yet contain a running blockchain, a deployed testnet, or a production wallet. No real funds should be sent to any address described by this project until a public testnet and independent security review are available.

## Project goals

- Operate an independent blockchain network rather than issuing EMPC only as a token on another chain.
- Use a well-reviewed consensus and application framework instead of inventing cryptography or consensus.
- Provide verifiable blocks, transactions, balances, and validator participation.
- Build a self-custody web wallet and Android wallet.
- Publish a block explorer and public network documentation.

## Proposed technology

- **Chain application:** Cosmos SDK (Go)
- **Consensus and P2P:** CometBFT
- **Wallets:** Web (React/TypeScript) and Android (Kotlin)
- **Explorer:** Web application backed by a read-only indexing service

The exact dependency versions will be pinned after compatibility review. Production deployments must use tagged, supported releases, not moving development branches.

## Initial network parameters (proposed)

| Parameter | Proposal |
|---|---|
| Network name | EmpireChain |
| Native asset | EMPC |
| Display precision | 9 decimals |
| Proposed maximum supply | 100,000,000 EMPC |
| Initial environment | Local development, then public testnet |
| Consensus | CometBFT BFT |
| Mainnet | Not launched |

The initial allocation, validator set, fee policy, governance, upgrade process, and chain ID remain subject to explicit approval and documented genesis configuration.

## Development stages

1. Architecture, threat model, and protocol decisions.
2. Reproducible local single-node chain and automated tests.
3. Multi-validator local testnet and transaction verification.
4. Public testnet, faucet, explorer, and wallet test integrations.
5. Independent security review and operational readiness.
6. Mainnet launch only after the review and launch checklist pass.

## Security rules

- Never commit mnemonic phrases, private keys, seed files, validator signing keys, API secrets, or production credentials.
- Wallets must generate and store keys client-side; the server must never receive a recovery phrase.
- Testnet assets have no promised monetary value.
- Never reuse testnet keys or genesis files for mainnet.
- Do not advertise a test implementation as production-ready.

## Documentation

- [Architecture](docs/architecture.md)
- [Token and genesis policy](docs/tokenomics.md)

## License

License selection is pending project-owner approval.