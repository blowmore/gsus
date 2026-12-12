# Architecture

## Components

The daemon and client live in one repository:

| Path | Responsibility |
| --- | --- |
| `src/daemon` | Go daemon, built as `gsusd`. It owns Google authentication, tokens, all Google API calls, and background sync work. |
| `src/client` | C++ client, built as `gsus`. It talks to the daemon and provides the CLI and TUI; it does not call Google APIs. |
| `src/shared` | Shared D-Bus XML contract used by the Go daemon and C++ client. |

The root Makefile will provide common targets and delegate to component
Makefiles. Each component Makefile owns its build details.

## Service and communication

The daemon runs as a systemd **user** service named `gsus.service`, starts at
login, and does not need to remain running after logout. The client and daemon
communicate over the user's D-Bus session bus using the name `org.gsus`. The
systemd user service owns daemon startup and lifecycle; D-Bus is the IPC layer.

The planned bindings are godbus for Go and sdbus-c++ for C++. The shared XML
contract keeps the interface definition in one place.

## Google authentication and API access

All Google API access and token handling stay in the daemon. Sign-in uses the
system browser with OAuth PKCE and a loopback callback. The client can initiate
sign-in, while the daemon handles the OAuth exchange. The refresh token is
stored in the user's Secret Service keyring.

The daemon will use Google's Go Drive API client
(`google.golang.org/api/drive/v3`).

## Client behavior and initial scope

Running `gsus` opens the TUI; `gsus <subcommand>` runs a simple CLI command. The
TUI toolkit has not been chosen. ncurses is one option under consideration.

