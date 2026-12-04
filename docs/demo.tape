Set Width 800
Set Height 450
Set FontSize 20
Set Padding 20

Hide
Type "go build ."
Enter
Sleep 2s
Show

Sleep 0.5s
Type ".\dreamy-pancake.exe -repl"
Enter
Sleep 1s

Type "(+ 1 1)"
Sleep 0.5s
Enter
Sleep 1s

Type "(define foo (* 2 2))"
Sleep 0.5s
Enter
Sleep 1s

Type "(define cube (lambda (x) (* x x x)))"
Sleep 0.5s
Enter
Sleep 0.5s
Type "(print (cube foo))"
Sleep 0.5s
Enter
Sleep 4s

Output docs/demo.gif
