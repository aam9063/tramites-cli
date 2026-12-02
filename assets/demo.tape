# A short walk through tramites-cli (TUI-05, task T4): the shell, the
# Plazos calculator over the `docs/ARRANQUE.md` §5.2 example, the
# Calendario view and out.
#
# Make the binary first: the tape types into the real one.
#
#   make build && vhs assets/demo.tape
#
# It needs no snapshot and no network: Plazos and Calendario feed on the
# transcribed calendars compiled into the binary.
#
# Recorded where a terminal works: the run produces `assets/demo.gif`, the
# file the README shows. The tape was validated with `vhs validate` but not
# recorded in the development container — the shell vhs spawns there cannot
# execute the binary, every frame came out blank, and no GIF was shipped.
# Recording it is the pending step: run the command above and review the GIF
# with your own eyes before committing it.
Output assets/demo.gif
Set Shell bash
Set FontSize 16
Set Width 960
Set Height 720
Set Margin 0
Set Padding 0
Set TypingSpeed 55ms

Type "./bin/tramites"
Enter
Sleep 1500ms

# `3` Plazos: the interactive calculator.
Type "3"
Sleep 800ms

# The §5.2 example: 10 días hábiles desde el 18 de diciembre de 2026, in
# the Estado territory (the defaults this view opens on). The example's
# combined "Estado + Comunitat Valenciana" is not representable here: the
# TUI cycles one territory at a time, and region:VC is not transcribed.
Type "2026-12-18"
Tab
Type "10"
Enter
Sleep 2500ms

# Back to the menu, into Calendario, and out.
Escape
Sleep 500ms
Type "4"
Sleep 1500ms
Type "q"
Sleep 500ms
