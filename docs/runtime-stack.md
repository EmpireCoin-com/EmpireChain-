# Runtime stack decision — EmpireChain

**Status:** selected direction; scaffold build verification still required  
**Last reviewed:** 2026-12-07

## Selected framework family

EmpireChain will use the Cosmos SDK application framework with CometBFT consensus.

| Component | Target line | Notes |
|---|---:|---|
| Cosmos SDK | 0.55.x | Current supported 2026.1 family |
| CometBFT | 0.40.x | Must match the SDK dependency pin |
| Ignite CLI | 30.x | Use the `ignite cosmos` command namespace |
| Go | 1.26.x | Match the selected SDK/Ignite toolchain requirements |

For a reproducible first scaffold, evaluate Cosmos SDK v0.55.2 and CometBFT v0.40.1 together. The SDK v0.55.2 release notes state that it uses CometBFT v0.40.0 and recommend chains also move to v0.40.1. Do not independently upgrade either dependency.

## Scaffold readiness note

As of 2026-12-07, the Ignite release page lists v30.0.0-rc.2 as the latest v30 release candidate, not a stable v30.0.0 release. Its scaffold targets SDK v0.55.0 / CometBFT v0.40.0, so it is useful for compatibility investigation but should not be treated as a production-ready pinned generator. The stable Ignite v29 line targets older SDK families. Therefore, the exact scaffold tool version remains an explicit gate: wait for stable Ignite v30 or separately validate a reproducible official reference-app scaffold before committing the real node application.

## Why these versions

- Cosmos SDK's 2026.1 release family lists SDK 0.55.x and CometBFT 0.40.x.
- Cosmos SDK v0.55.2 includes an important authentication security fix and is preferred over earlier v0.55 patches for a new scaffold.
- Ignite CLI v30 moves Cosmos SDK commands under `ignite cosmos` and its scaffold template targets SDK v0.55.x / CometBFT v0.40.x.
- SDK v0.53.9 also requires a newer Go baseline (Go 1.26), so the existing helper package's Go 1.23 declaration must not be treated as the eventual node toolchain.

## Implementation guardrails

1. Keep the existing `chain/x/empc` denomination and genesis validation helpers as a separate, tested foundation until they are deliberately integrated into the generated application.
2. Generate the real application from the pinned Ignite template; do not hand-write guessed Cosmos SDK application wiring.
3. Verify the generated app compiles and its tests pass in CI before committing the generated scaffold.
4. Record exact patch versions and checksums after the scaffold is built successfully. The version lines above are a compatibility target, not proof that a node currently builds.
5. Keep chain ID, address prefix, genesis allocations, validator keys, RPC exposure, and production configuration unset until reviewed and explicitly approved.
6. Mainnet remains the launch target. Local/private development and validation are mandatory engineering checks, not a public test network.
7. No Mainnet launch, token distribution, validator onboarding, or production key generation is authorized by this document.

## Upstream references

- Cosmos SDK release families: https://docs.cosmos.network/sdk/latest/release-family
- Cosmos SDK releases: https://github.com/cosmos/cosmos-sdk/releases
- Cosmos SDK v0.55 upgrade reference: https://github.com/cosmos/cosmos-sdk/blob/main/UPGRADING.md
- Ignite CLI compatibility and command changes: https://github.com/ignite/cli
- Ignite CLI changelog: https://github.com/ignite/cli/blob/main/changelog.md


## Immediate node bootstrap

A reproducible GitHub Actions workflow has been added at `.github/workflows/bootstrap-node.yml`.

- It uses the exact Ignite CLI v30.0.0-rc.2 Linux release archive and verifies its SHA-256 digest before execution.
- It scaffolds the actual application under `chain/node`, with `uempc` as the base denomination and `empc` as a **provisional** address prefix.
- It updates the generated application to Cosmos SDK v0.55.2 and CometBFT v0.40.1, then runs tests and builds all packages.
- It commits generated node source to `main` only if every build/test step succeeds.
- This workflow is a bootstrap convenience, not production release automation. Ignite v30 is still a release-candidate line at the time of this commit. The generated code and dependency graph must be reviewed before any production use.

The workflow is manually runnable from GitHub Actions if a push-created run is not automatically queued. Open the repository's Actions tab, select **Bootstrap EmpireChain node**, choose **Run workflow**, and run it on `main`.

The `empc` address prefix is provisional and must be explicitly approved before any Mainnet genesis, wallet release, or public address publication. The scaffold's local development defaults are not Mainnet parameters.
