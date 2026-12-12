# Versioning

Releases are handled by creating tags using the format `vx.y.z`.

Tags are always created and pushed by humans.

The 'version string' is found using
`git describe --tags --abbrev=8 --dirty --always`.  
