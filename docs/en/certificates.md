# Certificates

Settings → Certificates (administrators only). Two branches that do not touch each other.

| | Who trusts it | What it is | Valid for |
|---|---|---|---|
| Server certificate (two: Ed25519 and ECDSA P-256) | agents and applications trust the server | self-signed; clients pin its fingerprint | 10 years |
| Agent CA | the server trusts the agents | issues agent certificates | 10 years |
| Agent certificate | | issued by the CA, renews itself | 1 year |

The tab "Server" shows fingerprints and dates, the tab "Agents" the certificates of the agents. "Reissue" there gives an agent a new certificate now (the agent reconnects within seconds).

## Replacing the server certificate

**Before the first replacement, update every agent and every application to 1.21.0 or newer.** Older versions do not take a new certificate: after a replacement they cannot connect and have to be paired again (and can no longer be updated over the connection). While somebody is not ready, the block "Ready for a replacement" names them, and the confirmation lists them again.

"Issue a new one": the server makes new certificates and shows them at once. A new certificate carries the signature of the one before it, so an agent or an application checks it with what it already remembers, keeps the new fingerprint and carries on, without pairing again. Devices that are switched off and applications that have not been opened for a long time do the same when they connect, even after several replacements.

After a replacement:

- there is no way back to the previous certificate;
- install commands issued earlier stop working, make new ones;
- **make a new backup**: restoring an older one brings the previous keys back, and whoever moved to the new certificate can no longer connect;
- the previous private key of the server is removed.

A replacement covers expiry and a planned change of the key. It does not by itself help against somebody who already has the private key of the server: with the old key one can sign a successor of one's own. In that case pair the devices again.

## Replacing the CA

"Issue a new CA": connected agents get certificates of the new CA at once, the others when they connect. The previous CA stays trusted until "Remove the previous CA"; an agent that has no new certificate by then has to be paired again. The server certificate and the applications do not change. The agents need no update for this.

## On the server

In the data directory: `ca.crt`, `ca.key`, `ca-prev.crt` (until the previous CA is removed), `agents.crt`, `agents.key`, `agents-ec.crt`, `agents-ec.key`. Private keys have mode 600; all of it is in the backup. Every action of the section is written to the audit log.

## The signature of a successor

A new certificate holds the extension `1.3.6.1.4.1.61183.1.1`: itself without that extension (the fingerprint is taken of this) and, for every earlier certificate, the certificate and a signature of its key over the public key of the next one (the format is in `internal/pki/successor.go`). The check is repeated in the desktop application (`app/internal/remote/successor.go`), on the iPhone (`ios/Sources/LinagerKit/Successor.swift`) and on Android (`core/Successor.kt`), and compared with the shared certificates of `internal/pki/testdata/successor.json`.
