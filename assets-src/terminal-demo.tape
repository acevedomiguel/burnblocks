# Burn Blocks CLI capture for the README and the project website.
#
# Run from the repository root after `make build`:
#   vhs assets-src/terminal-demo.tape
#
# The demo command prints synthetic fixtures; no token, configuration, cache, or
# network access is involved. Every value in the capture is fictional.

Set Shell bash
Set FontSize 16
Set FontFamily "Menlo"
Set Width 700
Set Height 670
Set Padding 24
Set TypingSpeed 40ms

Type "./burnblocks demo"
Enter
Sleep 2s

Screenshot assets-src/terminal-demo.png
