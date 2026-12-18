# Cube releases

`make release` builds local archives and checksums without publishing. Cube does
not auto-tag. The signed publishing job for `suanova/cube` requires a manually
selected version tag matching the source version and the repository variable
`CUBE_SIGNED_RELEASES=true`. Leave it disabled until Cube-specific signing is
provisioned and verified.

The workflow uses the `CUBE_RELEASE_SIGNING_KEY` repository secret. The signer
and updater require its public key to match the key built from
`internal/upgrade/verify.go`. The signed `SHA256SUMS` manifest authenticates the
archive checksums; a missing signature, mismatched key, or mismatched archive
must fail closed. Do not reuse upstream San signing keys.

Until signing is provisioned, built-in signed updates are disabled. Users can
re-run the [Cube installer](../guides/getting-started.md#install) to get a
published release, or rebuild from source.
