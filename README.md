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

### Google OAuth credentials for development

`gsus login` uses a Google OAuth Desktop app client ID. To create one for local
development:

1. In the [Google Cloud Console](https://console.cloud.google.com/), create or
   select a project, open **APIs & Services > Library**, find **Google Drive
   API**, and enable it.
2. Open **Google Auth Platform** and complete the required app and contact
   details. Set **Audience** to **External** and keep the publishing status at
   **Testing**. Add the Google account you will sign in with to **Test users**.
3. Under **Data Access**, add the scope
   `https://www.googleapis.com/auth/drive.metadata.readonly`.
4. Under **Clients**, create an OAuth client with application type **Desktop
   app**. Copy its client ID.
5. Save the client ID in `~/.gsus/config.json`:

   ```sh
   mkdir -p ~/.gsus
   cat > ~/.gsus/config.json <<'EOF'
   {
     "google_oauth_client_id": "YOUR_DESKTOP_CLIENT_ID"
   }
   EOF
   ```

   Replace `YOUR_DESKTOP_CLIENT_ID` with the value you copied. The client ID
   identifies the app; it is not a secret, and gsus does not need the client
   secret. Keep OAuth tokens out of this file: after sign-in, gsus stores them
   in your system keyring through Secret Service, which must be available in
   the user's session.
6. Start the user daemon if it is not running, then sign in and list Drive's
   root files:

   ```sh
   systemctl --user start gsus.service
   gsus login
   gsus ls
   ```

   Run `gsus logout` to remove the saved authorization and request revocation
   from Google.

While the app is in Testing, only accounts listed as test users can authorize
it, and Google expires the authorization after seven days; run `gsus login`
again when that happens. Google also shows an unverified-app warning. Confirm
the app name matches your development project, then use **Advanced** to
continue to the app. The requested Drive metadata scope is
[restricted](https://developers.google.com/workspace/drive/api/guides/api-specific-auth);
this setup is for development with your own test account. Publishing gsus for
general use will require completing Google's applicable OAuth verification for
the scope. See Google's guides to [desktop OAuth clients](https://developers.google.com/identity/protocols/oauth2/native-app),
[Drive API setup](https://developers.google.com/workspace/drive/api/quickstart/go),
and [testing status and test users](https://support.google.com/cloud/answer/15549945?hl=en).

## Usage

### Daemon

### Client

- `gsus -v` or `gsus --version` prints the version string.
- `gsus ping` sends a ping to the daemon and prints `pong`.
