# Releasing Piggy

Run **Release candidate** manually from `main` for a rehearsal. Enter a version without `v` (for example `0.2.0-rc.1`). Leave `draft` off. No schedule, nightly tag, or automatic publication is enabled. Protect changes to workflows, local actions and release scripts with required review.

The source job archives the dispatch commit. Each platform verifies its SHA-256 before unpacking, then stamps the version and full commit into both binaries. The desktop and CLI builds use `CGO_ENABLED=0` on macOS, Windows and Linux (arm64 and amd64). The separate Android arm64 Termux CLI needs the NDK for bionic and PIE; ELF verification is not a device smoke test. It is not an APK.

## One-time organization setup

1. Create the `signing` environment in Piggy and, if using the companion workflow, PiG. Restrict deployments to approved branches and protected release tags, require independent reviewers, prevent self-review and restrict bypass. Allow only reviewed native builds to run with credentials. Use environment secrets or organization secrets restricted to these repositories. A secret set in `release` alone is not visible to the signing jobs. The `candidate` environment needs no secrets.
2. Separately protect `release` for manifest signing and draft creation. Require independent approval, block self-review and administrator bypass, and restrict deployments to `main` for rehearsals. Protect `main` before dispatch. Add an exact reviewed, protected version tag to the allowlist only when authorized to draft. Only the draft job has contents write. Enable Actions OIDC and GitHub artifact attestations. Never approve a rerun of an unreviewed workflow revision with signing credentials.
3. For a dry run, leave **all** credentials of an unconfigured platform unset. Its step prints a skip notice. Partial configuration, failed signing, verification or notarization fails the build. `require_signing: true` requires both native platforms. It does not configure update signing.

### Developer ID and notarization

Export one valid **Developer ID Application** identity including its private key as a password-protected PKCS#12 file. Set `APPLE_DEVELOPER_CERT_P12_B64` to the single-line base64 of that file and `APPLE_DEVELOPER_CERT_PASSWORD` to its password. Create an App Store Connect team API key authorized for notarization. Set `APPLE_API_KEY_ID`, `APPLE_API_ISSUER_ID` and `APPLE_API_KEY_P8_B64` (single-line base64 of the downloaded `.p8`). Use a secret manager or stdin for uploads; never commit the originals or paste decoded values in logs.

The macOS runner imports the identity into a temporary keychain. It signs both executables and `Piggy.app` with hardened runtime and timestamp, submits their ZIP to notarytool, requires `Accepted`, and staples the app. Standalone executables rely on online tickets. It then builds, signs, notarizes and staples the DMG. Check the app with `spctl --assess --type execute -vv Piggy.app` on a clean Mac before release.

### Microsoft Azure Artifact Signing

Create the signing account and a validated public-trust certificate profile. Give an Entra workload identity **Artifact Signing Certificate Profile Signer** (formerly Trusted Signing Certificate Profile Signer) at the profile scope. Give it enough subscription visibility for Azure CLI login. Create one GitHub federated credential per repository with issuer `https://token.actions.githubusercontent.com`, audience `api://AzureADTokenExchange` and subject `repo:Pi-in-Go/piggy:environment:signing` (or `repo:Pi-in-Go/PiG:environment:signing`). Do not create a client password.

Set `AZURE_TENANT_ID`, `AZURE_CLIENT_ID`, `AZURE_SUBSCRIPTION_ID`, `AZURE_SIGNING_ENDPOINT` (regional HTTPS URL from the account), `AZURE_SIGNING_ACCOUNT` (account name), and `AZURE_SIGNING_CERT_PROFILE` (profile name). Azure login uses OIDC. `Azure/artifact-signing-action` is the renamed `azure/trusted-signing-action`. The Windows job verifies the signed CLI and desktop executable with `signtool verify /pa` before packaging them, then signs and verifies the installer separately.

### Update metadata

`automation/release/update-trust.pem` pins one Ed25519 public key (SubjectPublicKeyInfo PEM, the same public format as PiG). Distribute this file independently of the packet. Set `PIGGY_UPDATE_SIGNING_KEY` in the `release` environment to the matching PKCS#8 PEM text. Never commit private key material. An unset secret skips manifest signing; a mismatched key fails assembly. The packet always contains `update.json`; when configured it also contains `update.json.sig`, a base64 signature over the exact bytes. With the trusted public file alongside the packet, verify using OpenSSL 3:

```sh
openssl base64 -d -in update.json.sig -out update.sig
openssl pkeyutl -verify -pubin -inkey update-trust.pem -rawin -in update.json -sigfile update.sig
```

## Evidence and human release gate

Download `release-packet`. Run `sha256sum -c SHA256SUMS` and `sha256sum -c EVIDENCE-SHA256SUMS` (on macOS use `shasum -a 256 -c`). Verify each file in the archive list with `gh attestation verify FILE --bundle FILE.sigstore.json --repo Pi-in-Go/piggy`. Review both SBOMs, inventory, unresolved licenses and Grype SARIF for source and every target. High or critical vulnerabilities block assembly. Native runners extract and exercise both binaries, migration help, version, isolated health, Durable and shutdown. Test other architectures and installation on clean devices separately.

For a draft, select the **already existing, reviewed** `v<version>` tag as the dispatch ref, set `require_signing` and `draft`, and approve the environments after inspecting the commit and evidence. The draft job rejects a changed tag, does not create a tag and does not replace an existing release. Inspect the draft and verify the public trust material before any separately authorized manual publication.
