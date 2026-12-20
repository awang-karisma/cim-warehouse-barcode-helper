# Warehouse Barcode Helper

A small desktop companion to the Warehouse Barcode web app that gets labels to the Label Printer without the browser's print dialog. Terms are in [`GLOSSARY.md`](GLOSSARY.md).

## Install

On Linux, as the user who prints (not with `sudo`), in a terminal on the desktop:

```sh
tar -xzf warehouse-barcode-helper-linux-x86_64-*.tar.gz
./warehouse-barcode-helper install
```

It starts right away and at every login. The command prints where the program, settings and log are. Run it again from a newer file to update, or use `uninstall` to remove it.

The [full guide](docs/guide/src/content/docs/setup/install-helper.md) covers settings, the tray and fixing problems.

### Try it on Windows

The Windows version is a trial. It has no installer or tray yet, and printing from it hasn't been tested. Unpack the `windows-x86_64` zip and follow the steps in [ticket 11](.scratch/print-helper/issues/11-print-from-windows.md#comments).

## Develop

```sh
go test -race ./...
CGO_ENABLED=0 go build -o bin/warehouse-barcode-helper ./cmd/warehouse-barcode-helper
```

Steps to check by hand are in [`docs/checklists/linux.md`](docs/checklists/linux.md). The web app's integration guide is in [`docs/guide`](docs/guide/README.md).

## Releases

[semantic-release](https://semantic-release.gitbook.io/) works out versions from [Conventional Commits](https://www.conventionalcommits.org/) ([`release.config.mjs`](release.config.mjs)). `package.json` is only for this tooling.

1. Push to `dev`. The [workflow](.github/workflows/release.yml) tests the Helper, builds it with the planned version, then commits `CHANGELOG.md`, tags `vX.Y.Z-dev.N` and publishes a prerelease with the program attached. It also keeps a `dev` → `main` pull request open.
2. Merge that pull request with **Create a merge commit** (not squash or rebase) to publish the stable release. Its tag is merged back into `dev`.
3. Run `git pull --ff-only` on `dev` before starting more work.

| Commit | Version |
| --- | --- |
| `!` or `BREAKING CHANGE:` | major |
| `feat` | minor |
| `fix`, `perf`, `revert`, `chore(deps)` | patch |
| Others, such as `docs` and `test` | no release on their own |

A manual **Run workflow** with nothing to release only builds the program as a workflow artifact, versioned `0.0.0-build.g<sha>`. Local builds report `0.0.0-dev`.

### Set up the repository once

1. Tag the first commit as the baseline, or the first release would be 1.0.0. Push the tag before the branches:

   ```sh
   git tag -a v0.0.0 "$(git rev-list --max-parents=0 main)" -m 'Release baseline'
   git push origin refs/tags/v0.0.0
   git push -u origin main
   git push -u origin dev
   ```

2. Enable **Allow merge commits** and disable **Automatically delete head branches**.
3. Enable **Settings → Actions → General → Allow GitHub Actions to create and approve pull requests**.
4. Only for protected branches or required checks: add the Actions secret `REPOSITORY_PUSH_ACCESS`, a fine-grained token limited to this repository with **Contents** and **Pull requests** read/write (plus **Workflows** write if a backmerge carries workflow changes). It must be allowed to push to both branches and create `v*` tags.
