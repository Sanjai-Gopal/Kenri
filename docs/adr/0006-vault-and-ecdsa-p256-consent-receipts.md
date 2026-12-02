# ADR-0006: Encrypted Browser Vault and ECDSA P-256 Consent Receipts

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Users may save their profile locally across sessions and generate consent receipts for sharing claims or packets. Key derivation and signing must use standard WebCrypto primitives with universal browser support.

## Decision

The browser vault encrypts profiles with **AES-256-GCM** (random 96-bit nonce per encryption, non-extractable `CryptoKey`) derived from a passphrase via **PBKDF2-HMAC-SHA256** (`>= 600,000` iterations, KDF metadata stored in the vault header) and stored in IndexedDB. Consent receipts are signed with **ECDSA P-256** via WebCrypto using a device-bound key (100% browser support; Ed25519 remains a future upgrade option).

## Alternatives Considered

### Alternative 1: Ed25519 via WebCrypto
- **Pros**: Compact keys and signatures.
- **Cons**: Incomplete WebCrypto support across older mobile browsers and Safari versions.
- **Why not**: ECDSA P-256 works reliably across every target browser without polyfills.

## Consequences

### Positive
- Zero custom cryptography; full compatibility with low-end Android and desktop browsers.

### Negative
- User-signed receipts alone are audit records, not third-party cryptographic proof (documented clearly in UI and docs).

### Risks
- Weak passphrases; mitigated by >= 600k PBKDF2 iterations and auto-lock on inactivity.
