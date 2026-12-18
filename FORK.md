# tcell, forked in place (v2)

This repository is `github.com/gdamore/tcell/v2` at the upstream v2 branch's HEAD on 2026-12-18,
with the small number of patches notepad-go needs. The module path stays `github.com/gdamore/tcell/v2`,
so the application's import paths and the v2 API are unchanged. v3 is out of scope: its breaking
changes are not in this fork.

- Upstream: <https://github.com/gdamore/tcell>
- Fork: <https://github.com/michibot-ai/tcell>
- Base tag: `v2.13.10` = `7c37ddd3c55ded4b6415385aeada0006bafdc68b` (2026-05-06)
- Upstream v2 HEAD at fork creation: `360b93f6eda6b4fbee4ee9c95295e702fa88458e` (2026-10-06)
- Fork release tag: `v2.13.11-np5` — the commit this file documents (see `git show`)

## Why the base is 360b93f6 and not the v2.13.10 tag

Everything upstream landed on v2 between `v2.13.10` and `360b93f6` is a v2 bug fix, with no API
change. All six commits are kept; none is reverted, and no v3 commit is mixed in.

| upstream commit | what it fixes | kept because |
|---|---|---|
| `d2ad163` | web screen: clear cells covered by a wide character | web renderer correctness; adjacent to the wide-cell work |
| `eb51949` | web screen: compute mouse cell coordinates per event | web renderer correctness |
| `33f7a8c` | Windows: preserve key release state (#1124) | Windows input; the paste path reads key records |
| `3fdfe41` | `tScreen.initialize` on wasip1/wasip2 | build coverage; no runtime effect on the platforms we ship |
| `fa7af6a` | `inputLoop` shutdown deadlock (#1163) | shutdown correctness |
| `360b93f` | cell width: do not mark every cell dirty after `Fill` | this is a redraw-volume fix on the same path as U-TUI-50 |

`git diff --stat v2.13.10..360b93f` is 8 files, +273/−36: `cell.go`, `cell_test.go`, `tscreen.go`,
`tscreen_wasi.go`, `tty_win.go`, `tty_win_test.go`, `webfiles/tcell.js`, `wscreen.go`.

Rejected: `main` and `v3-pre-release` (v3's breaking changes), and the `fix-last-wide` branch, whose
one commit (`c772151`) is already in `v2.13.10` as `55302dd`.

## Patches notepad-go adds

| commit | files | why | expected effect |
|---|---|---|---|
| `2380975` | `writestat.go`, `tscreen.go` (Init) | U-TUI-50 needs the frame writer's own write count and bytes; a PTY parent's read chunks are not a write count | `TCELL_WRITE_LOG=<path>` records one line per final `Tty.Write`: `<unix-ns> <written> <offered>`. Off unless set; one nil check otherwise |
| `cef614f` | `tscreen.go`, `tscreen_draw_test.go` | a real wide rune advances two columns, so the next wide cell needs no cursor move; the #976 clobber is only needed when the covered cell holds a single character | a full 80-column row of full-width text sends one cursor address per row instead of one per character, and a blank next cell no longer gets the four-byte `  \b\b` |
| `41a9efb` | `tscreen.go`, `tscreen_draw_test.go` | the deferred end marker was written after the body, so every frame was two writes | the synchronized-update block (`?2026h` … `?2026l`) leaves in one `Write`, so a frame over the 4,095-byte PTY buffer is not split at the buffer size |
| `9bd01af` | `tty_win.go`, `tty_win_test.go` | the Windows input path sent each byte of each encoded key through a channel and used a 10 ms timer per read; a pasted page is thousands of records | records travel as whole byte slices, `Read` drains queued records, and the win32 record is built with `strconv.AppendInt` instead of `fmt.Appendf`. Encoded bytes are unchanged |
| `v2.13.11-np5` | `key.go`, `input.go`, `input_test.go` | notepad-go has to tell a key the reader pressed from the same control byte arriving in a paste with no bracketed markers (U-TUI-59). A terminal asked for xterm's modifyOtherKeys or kitty's CSI-u spells a pressed key as an escape sequence, while pasted text is sent as its bytes | `EventKey.Encoded()` reports whether the event came from such an encoding. Set in the CSI-u and `CSI 27;mod;key~` branches; a bare 0x13 or 0x7f is not encoded. No change to decoding itself |

The `? ` no-full-width fallback still sets the cursor unknown, and a wide rune at the last columns
still does too (pending wrap): the fork does not assume a cursor position the terminal has not
promised.

## Updating from upstream

1. `git fetch upstream v2 --tags` (add `https://github.com/gdamore/tcell` as `upstream` if missing).
2. `git log --oneline <last-base>..upstream/v2` and `git diff --stat <last-base>..upstream/v2`.
3. If the new head is still v2 and has no API change, merge or rebase the fork's five patch commits
   onto it. If a patch conflicts, read the upstream commit that touched the same lines first: the
   clobber in `drawCell` and the win32 record encoding are the two places upstream has changed before.
4. Never move the base to v3 or to `main`; never add a v3-only import or signature.
5. Run, in this repository: `gofmt -l .` (the files this fork touches must be clean),
   `go test -count=1 .`, `go vet .`, `GOOS=windows GOARCH=amd64 go build ./...`, and
   `GOOS=windows GOARCH=amd64 go test -c -o /tmp/tcell-win-test.exe .`.
6. Tag the result `v2.13.<n>-np<m>` and update notepad-go's `go.mod` to the tag (not a branch tip).

## What must be checked before a tag is used

- Linux terminal (the TUI over a real pty): ASCII, CJK full width, half/full-width mixed, combining
  sequences, emoji, the rightmost column, colour/attribute changes, one-line scroll, resize. No
  missing cells, leftovers, column shift or cursor shift.
- Termux/Android: the same display checks; the fork has no Android-specific patch, so this is the
  v2 baseline plus the wide-cell output change.
- Windows 11 / ConPTY: the same display checks, and the input path this fork changed — CRLF and LF,
  marked paste, ordinary keys, modifiers, key down/up ordering, win32-input-mode records. The
  `paste-50` timing is measured by notepad-go's `tools/ptyprobe`, not here.

## Licence

Unchanged. `LICENSE` is the upstream Apache License 2.0; the copyright notices in the files this
fork edits remain, and the fork's commits are additions under the same licence.