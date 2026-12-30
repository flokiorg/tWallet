# Contributing to tWallet

## Sending a change

1. Fork [flokiorg/tWallet](https://github.com/flokiorg/tWallet) on GitHub, make your change on a branch, and open a pull request.
2. A member brings it to Flokicoin's own git server, where we review and merge. Your commits keep your name.
3. Within three days your pull request gets one answer, and it is closed with it:
   - **It's in**, with a link to the commit. GitHub's copy of `main` shows it soon after.
   - **It isn't**, with the reason and what would change that. To try again, open a new pull request.

GitHub shows your pull request as closed, not merged, even when your change is in: the merge happens on our server.
We can't write comments on GitHub, so please don't wait for questions there. Say in the pull request what the change does
and why.

Found a bug you can't fix yourself? Use the [bug report form](https://github.com/flokiorg/tWallet/issues/new/choose). We read every report and
fix what we can, but we can't answer there. Never post your seed or keys.

Found a security hole? Write to security@flokicoin.org, never here.

Have an idea for something new? Send it as a [FEP](https://github.com/flokiorg/feps#the-fep-process). Our community is on
Nostr, and [the way in opens soon](https://docs.flokicoin.org/join).

Members bring a pull request over as [feps describes](https://github.com/flokiorg/feps/blob/main/CONTRIBUTING.md#for-members-bringing-a-pull-request-over),
with this repository's name in place of `feps`.

## Building and testing

```sh
BUILD_TAGS="walletrpc chainrpc invoicesrpc routerrpc peersrpc"
go build -tags="$BUILD_TAGS" ./...
go vet -tags="$BUILD_TAGS" ./...
go test -tags="$BUILD_TAGS" ./...
```

These are the same commands CI runs, so run them before opening a pull request.

## Pull requests

- Keep each change focused; split unrelated work into separate pull requests.
- Add a `CHANGELOG.md` entry for anything that changes behaviour, under the
  topmost heading in the matching `### Added` / `### Changed` / `### Fixed`
  subsection. If the top heading is a released version, open `## [Unreleased]`
  above it. Don't write a new version number there: merging one releases it.
- Once your pull request has a number, append `(#N)` to the changelog bullets it
  introduces. The release notes are generated from that text, so a bullet
  without its reference loses the link back to the discussion.

## Versioning

There is no `VERSION` file. `CHANGELOG.md` is the only place the version is
recorded, and it is injected into the binary at build time from the git tag via
`utils.Version`.

A plain `go build` leaves that variable at its default, so a development build
reports a placeholder rather than claiming to be a release.

## How releases are cut

To release, wait until the CI job "First run (no peers given)" is green on `main`.
Then rename the top heading of `CHANGELOG.md` from `## [Unreleased]` to `## [X.Y.Z]`
in a pull request. Its merge to `main` starts `.github/workflows/release.yml`. If the
top heading is `Unreleased`, or its version has a tag already, nothing is released.

The workflow re-runs the CI gate, extracts that changelog section as the release
notes, creates and pushes the annotated `vX.Y.Z` tag, then publishes the `twallet`
binary with GoReleaser.

Do not create the tag by hand — the workflow creates it, and a manual tag would
collide with the one it makes. A tag never moves: if a release fails after its tag
is pushed, the next one takes the next version number.
