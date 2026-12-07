# EmpireChain Go foundation

This directory contains the first Go implementation layer for EmpireChain.

## Current scope

- Canonical display denomination: `EMPC`
- Base denomination: `uempc`
- Precision: 9 decimal places
- Proposed fixed maximum: 100,000,000 EMPC
- Exact base-unit cap: 100,000,000,000,000,000 uempc
- Strict decimal parsing, canonical formatting, and supply-cap validation

## Run tests

From this directory:

```sh
go test ./...
```

## Important status

This is not yet a Cosmos SDK application, a node binary, a genesis file, or a running blockchain. The next implementation step is to scaffold and wire the application using a mutually compatible, supported Cosmos SDK / CometBFT release family. No Mainnet keys, allocations, or validator credentials belong in this repository.
