# Connection: agent and application ports

"Settings" → **Connection** shows and changes two ports of the server. A change takes effect at once, the server does not need a restart. The section is visible to the administrator.

| Port | What is on it | Who connects |
|---|---|---|
| Agent port | TLS 1.3, mutual certificate check | agents on the managed devices |
| Application port | TLS 1.3 with the certificate of the agent port, the API of the server; the only way to the interface | the Linager application |

Both ports use one certificate, so the section shows one fingerprint (SHA-256). The application remembers it on the first connection, the way SSH remembers a host key.

The server really has two certificates with one name: Ed25519 and ECDSA P-256. A client gets the one whose signature it can verify: the desktop application, the agent and `wget` get Ed25519, while an **iPhone or iPad** (Apple's TLS) and Windows PowerShell get ECDSA. The choice depends only on what the client can verify, not on the name it asked for: a client may connect by an address or a domain the certificate does not list (it checks the fingerprint). The fingerprints of the two certificates differ. The main fingerprint (Ed25519) is shown in the section and on the line `Certificate fingerprint`; the ECDSA one, which an iPhone shows, is printed by `linager server app-port` on a line of its own, `Fingerprint for iPhone and iPad`, and the API returns it as `fingerprint_alt`.

The server certificate can be replaced in the application without pairing the devices again: [certificates](certificates.md).

## Server name

At the top of "Connection" an administrator gives the **name of the server** (up to 40 characters, for example "Office"). The server keeps it, so every application that connects to it shows the same name: in lists, windows and menus. An empty name removes it and the address is shown instead. Extra spaces and line breaks inside the name become one space; control characters are refused.

The server also has a **stable id** (32 characters, made on the first request and never changed). An application knows by it a server that it already has under another address and does not make a copy. The name and the id come in the answer of `GET /api/me` (the field `server`: `{"id": "…", "name": "…"}`) to every signed-in person, not only to an administrator. An older server does not send them: the application shows the name of the profile.

A change of the name goes to the journal (`connection.name`).

## Application port

A separate port: a direct TLS connection without a reverse proxy. The installation wizard always asks for it (`--app-port` without questions). The port cannot be switched off: there is no other way to the interface. If a server has no port (it was installed before the application), switch it on on the server: `sudo linager server app-port <port>`, then restart the service (`systemctl restart linager-server`); the same command without an argument shows the port and the fingerprint of the certificate. After changing the port in the application connect at the new address.

- Reverse proxy headers (`X-Forwarded-For`, `X-Real-IP`, `Forwarded` and the like) are dropped on this port: a client cannot name its own address. The access restriction and the sign-in limits see the real address of the connection.
- The access restriction ("Server access", [access.md](access.md)) applies to this port: the white and black lists judge the real address of the connection.
- Open the port in the firewall (the wizard reminds you when nftables is active).
- The value set in "Connection" is kept in the database and wins over `server.yaml` (the service cannot write to `/etc/linager`). The wizard writes it to `server.yaml`: `app.listen: "0.0.0.0:PORT"`.

## Changing the agent port

An agent stores the server address, so the port cannot simply be switched: the agents would lose the connection. The move works like this:

1. The server opens the new port and **keeps the old one open**.
2. It sends every connected agent a signed message with the new port. The agent keeps its host, only the port changes.
3. The agent saves the new address and tries it first. The first connection that works makes the new port the main one.
4. If the new port does not work (a firewall, a typo), the agent goes back to the old port after three failed attempts and ignores that port for an hour.
5. An agent that was offline gets the message when it connects to the old port.
6. When every registered agent has moved, the old port closes by itself. The section shows the progress: "N of M moved" and the list of those still waiting.

Limits:
- An agent follows the move from version **0.10.0-beta.1**. While an older agent is online the agent port cannot be changed: the section lists such agents. Update them, then change the port. An old agent that is offline does not block: it waits on the old port until you update it.
- While a move is in progress the agent port cannot be changed again.
- **"Close the old port"** closes it at once; agents that did not move lose their connection (with a confirmation).
- Install links and commands made earlier contain the old port and stop working when it is closed.
- Open the new port in the firewall of the server and the network beforehand.

Every change is written to the audit log (`connection.update`, `connection.close_old`).

## Connection limits

The block **"Connection limits"** of the same section: how many connections of each kind may be open at once. 1 to 4, the numbers are for all computers, an administrator changes them.

| Kind | Counted per | Default |
|---|---|---|
| Terminal | device, all operators together | 4 |
| RDP | computer, all operators together | 1 |
| Assistant | Windows session (always 1 on Linux) | 1 |

- A new value applies to what is opened after the change; open windows stay.
- Windows 10 and 11 let one person in over RDP: a second connection pushes the first one out. More than one makes sense on Windows Server with different accounts.
- A fourth RDP connection and a fourth Assistant window need agent 1.13.0 or newer.
- Quick Support is not affected by these limits (one operator in the Assistant, three terminals).
- A change is written to the audit log (`connection.limits`).

## API

`GET /api/connection`, `PUT /api/connection` (`{"agent_port": N, "app_port": N}`, the application port is required), `POST /api/connection/close-old`. Administrator only.

Name: `GET /api/server/identity` (`{"id", "name", "max"}`), `PUT /api/server/name` (`{"name": "…"}`; 422 for more than 40 characters or control characters). Administrator only.

Limits: `GET /api/connection/limits`, `PUT /api/connection/limits` (`{"terminal": 1..4, "desktop": 1..4, "assistant": 1..4}`).
