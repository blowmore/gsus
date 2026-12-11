# gsus

This project is a work-in-progress attempt to create a Google Drive sync client for Linux.

The project is divided into two parts. A background daemon that does the work, and a user-facing application used to interface with it.

## Project plan

This details the order in which this project will be implemented.

### v0.2.0

An implementation that can build and install a daemon and application, where the application supports `gsus -v` and `gsus --version` that simply replies with the revision string, and a `gsus echo <message>` that sends a command to the daemon that replies with the message.

## Installation

### Dependencies

None yet.

### Build

```
make # Builds both daemon and application
make daemon # Builds only daemon
make gsus # Builds only application
```

### Installation

```
sudo make install # Install both daemon and application
```

## Usage

The client is not implemented yet, so usage instructions are not available.
