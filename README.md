# dreamy-pancake

自作LISP方言のインタプリタ

![REPLの動作](/docs/demo.gif)

## ビルドとインストール

```sh
$ go build .
$ ./dreamy-pancake -version

# or

$ go install .
$ dreamy-pancake -version
```

## 使い方

### REPL

```lisp
$ ./dreamy-pancake -repl
dreamy-pancake> 1
=> 1
dreamy-pancake> (+ 1 1)
=> 2
dreamy-pancake> (variables)
=> [ここに関数と変数の一覧が出る]
```

### ファイルを実行

```sh
$ ./dreamy-pancake docs/examples/hello_world.dreamyp
hello_world
```

## Learn dreamy-pancake in Y minutes

同じ内容のファイルが[/docs/tour.dreamyp](/docs/tour.dreamyp)にもあります。

```lisp
; ======== 値 ========
42              ; 整数
"string"        ; 文字列
'symbol         ; シンボル
#t              ; true
()              ; nil
+               ; ビルトイン関数 (function)
(lambda () ())  ; ユーザー定義関数 (lambda)
'(1 . 2)        ; consセル



(print "======== 変数 ========")
; (define 変数名 値) で定義する
(define foo 10)
(print foo)     ;=> 10

(define foo (+ foo 1))
(print foo)     ;=> 11



(print "======== 条件分岐 ========")
(if #t (print "wow") (print "hmm")) ;=> wow
(if () (print "wow") (print "hmm")) ;=> hmm

; nil以外はすべてtrue扱い
(if 0 (print "wow") (print "hmm")) ;=> wow



(print "======== 関数 ========")
(define squared (lambda (x) (* x x)))
(print (squared 1000)) ;=> 1000000

; 再帰呼び出しもできる
(define fib (lambda (n)
    (if (<= n 2)
        1
        (+ (fib (- n 1)) (fib (- n 2))))))
(print (fib 10)) ;=> 55



(print "======== クロージャ ========")
(define create_counter (lambda (initial_value)
    (define current_value initial_value)
    (lambda ()
        ; (update 変数名 値) で再代入できる
        (update current_value (+ current_value 1)))))

(define counter (create_counter 0))
(print (counter)) ;=> 1
(print (counter)) ;=> 2
(print (counter)) ;=> 3



(print "======== パターンマッチング ========")
; define は変数名の代わりにパターンを使える
; より正確には、変数名もパターンの一つである
(define values (list 10 20 30 40 50))
(define (first second . remaining) values)
(print first) ;=> 10
(print second) ;=> 20
(print remaining) ;=> (30 40 50)

; (match パターン 値) は成功したかどうかを返す
(if (match (_ . remaining) values)
    (print remaining)
    (print "hmm"))
    ;=> (20 30 40 50)



(print "======== quote と eval ========")
(define add_expr (quote (+ 1 1)))
(print add_expr) ;=> (+ 1 1)
(print (eval add_expr)) ;=> 2

(define add_expr '(+ 2 2)) ; こう書くこともできる
(print (eval add_expr)) ;=> 4

; 一部だけ事前に計算
(define add_expr+ (quasiquote ((unquote +) 3 3)))
(print add_expr+) ;=> (<function> 3 3)
(print (eval add_expr+)) ;=> 6

(define add_expr+ `(,+ 4 4)) ; こう書くこともできる
(print (eval add_expr+)) ;=> 8

; 変数は (eval) のタイミングで読み込まれる
(define var_name 'variable)
(define variable (+ 5 5))
(print (eval var_name)) ;=> 10



(print "======== 文字列操作 ========")
(define str "foo,bar")
(print str)                     ;=> foo,bar
(print (split "," str))         ;=> ("foo" "bar")
(define words (split "," str))
(print (join "," words))        ;=> foo,bar
(print (find "ba" str))         ;=> 4
(print (starts "foo" str))      ;=> <true>
(print (ends "foo" str))        ;=> <nil>



(print "======== その他の関数 ========")
; cons, car, cdr
(define cell '("I am car" . "I am cdr"))
(print cell)       ;=> ("I am car" . "I am cdr")
(print (car cell)) ;=> I am car
(print (cdr cell)) ;=> I am cdr

; 四則演算（除算は未実装）
(print (+ (- 1 2) (* 4 5))) ;=> 19

; 比較
(print (< 1 2 3 4 5 6 7 8 9)) ;=> <true>
(print (<= 10 9)) ;=> <nil>

; 変換
(print (* 2 (to-integer "100"))) ;=> 200
(print (to-string (* 10 10)))    ;=> 100

; 読み込み
;(print "名前を入力してください> ")
;(define name (input))
;(print (join "" (list "Hello, " name "!")))
```

## パッケージ構成

|名前|役割|
|-|-|
|[/interpreter](/interpreter)|プログラムを読み込んで実行する部分|
|[/parser](/parser)|再帰下降構文解析でパース|
|[/repl](/repl)|REPL用のコード|
|[/token](/token)|トークンの定義|
|[/tokenizer](/tokenizer)|文字列をトークンに分割|
|[/typechecker](/typechecker)|ビルトイン関数用の引数チェック処理|
|[/value](/value)|LISP側の値の定義|
|[/valueutil](/valueutil)|LISP側とGo側の値を変換する処理など|

文法は[/parser/parser.go](/parser/parser.go)の先頭にあります。
