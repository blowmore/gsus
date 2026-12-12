# Logging

The daemon should log most actions and outcomes, including when it receives a
message from the client, how it responds, when it calls an API, decides to
write a file, or finds a conflict. Include enough context to help diagnose
failures.

Logs should go to the systemd journal through the service's standard output
and error streams.

When file operations become relevant, include file names in logs when they
help diagnose sync decisions, writes, and conflicts. This is the current policy
until the user changes it.

Never log credentials, access or refresh tokens, file contents, or complete API
request and response payloads. Check error details for sensitive data before
logging them.
