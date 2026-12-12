# Records demo.gif with VHS: https://github.com/charmbracelet/vhs
# Run: vhs demo.tape
# Needs a running Docker daemon with a few containers.

Output demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1300
Set Height 760
Set Padding 16
Set TypingSpeed 60ms

Hide
Type "go build -o bin/dockboard ./cmd/dockboard && clear"
Enter
Sleep 3s
Show

Type "./bin/dockboard"
Enter
Sleep 4s

# Move through the containers and watch the stats panel fill in.
Type "j"
Sleep 2s
Type "k"
Sleep 2s

# Read and search the logs.
Type "l"
Sleep 2s
Type "/"
Sleep 300ms
Type "error"
Enter
Sleep 2s
Escape
Sleep 500ms
Escape
Sleep 1s

# Images, volumes and networks with their disk usage.
Type "2"
Sleep 2s
Type "3"
Sleep 2s
Type "4"
Sleep 2s
Type "1"
Sleep 1s

# Cycle themes.
Type "T"
Sleep 1500ms
Type "T"
Sleep 1500ms
Type "T"
Sleep 1500ms
Type "T"
Sleep 1s

Type "q"
Sleep 500ms
