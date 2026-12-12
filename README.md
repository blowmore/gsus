# gsus

`gsus` is a Google Drive sync service for Linux.

Right now it aims to target just Ubuntu, but it is probably
doable to support other systems.

It is a work in progress and not in a useful state.

## Functionality

While not yet implemented, these are the current end-goals of the project.

- Two-way syncing.
- Only local files; nothing on-demand.
- Support for only one Google account.
- Support for a single folder.
- CLI and TUI client.

## Architecture

The project is divided into two applications, a background daemon and a user-facing client.

The daemon is written in Go and is responsible for the majority of the work.
- Google API calls
- File tracking
- Database management

The client is written in C++ and is the intended way to interface with the daemon.
- TUI interface
- CLI interface

## Project plan

This details the order in which this project will be implemented.

### v0.2.0

An implementation that can build and install a daemon and application,
where the application supports `gsus -v` and `gsus --version` that
simply replies with the version string, and a `gsus ping`
that sends a ping to the daemon that responds with a pong.

Invoking the TUI with just `gsus` should just print 'TUI not implemented yet'.

### v0.3.0

Authenticate with Google Drive using `gsus login`.
List files of remote folder with `gsus ls`.

TUI for showing the current status, including daemon and auth status.  
CTRL+C or esc to exit TUI.

### v0.4.0

Support for `gsus down` which does a one-time write from remote to local.

### v1.0.0

One-way read-only service that automatically updates files to disk,
and freely overwrites local changes to files, but does not delete extra files.

### v1.1.0

Locally changed files should not be automatically overwritten by the
service. This should be tracked as a conflict which are shown with `gsus conflicts`.

### v2.0.0

All functionality.

## Installation

### Dependencies

On Ubuntu, install the build dependencies with:

```sh
sudo apt update
sudo apt install golang-go build-essential pkg-config libsdbus-c++-dev
```


### Build

```sh
make # Builds both daemon and application
make daemon # Builds only daemon
make gsus # Builds only application
```

### Installation

The daemon is a systemd user service. Enabling it starts the service at login;
sync itself is not enabled until configured.

```sh
make install # Install both daemon and client
make enable # Enable at login and restart/start the user daemon now
make disable # Stop the daemon and disable startup
```

## Usage

### Daemon

### Client

- `gsus -v` or `gsus --version` prints the version string.
- `gsus ping` sends a ping to the daemon and prints `pong`.
