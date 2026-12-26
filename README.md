# arch-package-search

Just a very small Arch Packages search helper. It does essentially the same as `pacman -Ss <package-name>`, but with prettier (in my opinion) output.

It should also be faster than pacman, but I've only tested it on one system and pacman is already fast enough that it does not matter anyway.

## Install

1. Verify you have an up-to-date Go compiler.
2. Run `go install github.com/ThereAre12Months/arch-package-search@latest`.
3. Add `$GOBIN` (usually `~/go/bin`) to your PATH if not already the case.
4. Alias something more convenient like `aps` to the `arch-package-search` executable.

## Todo

* Parse `/etc/pacman.conf` for database location, instead of assuming `/var/lib/pacman/sync/*`. For now, you can change `PACMAN_SYNC_LOCATION` in `repo.go` if you use a non-standard setup.
* Add support for the AUR.