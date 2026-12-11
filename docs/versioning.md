# Versioning

Releases are handled by creating tags using the format `vx.y.z`.

The 'version string' of any given commit is found using
`git describe --tags --abbrev=8 --dirty --always`.  
