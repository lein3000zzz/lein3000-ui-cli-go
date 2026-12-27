# Records assets/demo.gif with https://github.com/charmbracelet/vhs, from the
# root of the repository:
#
#   go build -o dist/demo ./cmd/demo && vhs cmd/demo/demo.tape
Output assets/demo.gif

Set Theme "Builtin Dark"
Set FontSize 16
Set Width 900
Set Height 560
Set Padding 30
Set Framerate 20

Hide
Type "export COLORTERM=truecolor PS1='> ' && clear && dist/demo"
Enter
Sleep 700ms
Show
Sleep 2800ms
Enter
Sleep 7s
Enter
Sleep 700ms
Down
Sleep 400ms
Enter
Sleep 700ms
Type "northstar"
Sleep 400ms
Enter
Sleep 400ms
Down
Sleep 300ms
Enter
Sleep 400ms
Down
Sleep 200ms
Space
Sleep 400ms
Enter
Sleep 400ms
Type "secret"
Sleep 300ms
Enter
Sleep 400ms
Enter
Sleep 1200ms
Enter
Sleep 600ms
Down 2
Sleep 300ms
Enter
Sleep 900ms
Tab
Sleep 700ms
Tab 2
Sleep 300ms
PageDown 3
Sleep 700ms
Escape
Sleep 1s
