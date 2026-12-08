package main

import "fmt"

// main runs automatically when the program starts.
// main関数は、プログラムの開始時に自動的に実行されます。
func main() {
	// This explicit declaration specifies the name variable as a string:
	// この明示的な宣言では、name変数を文字列型として指定します。
	// var name string = "golang"

	// Go infers the type from the value on the right side.
	// 右側の値から型を推論して、文字列型の変数を宣言します。
	var name = "golang"
	fmt.Println(name)

	// Go infers that age is an integer.
	// Goは age が整数型であると推論します。
	var age = 36
	fmt.Println(age)

	// Shorthand syntax declares and initializes a new variable.
	// := は新しい変数を宣言し、同時に値を代入する省略記法です。
	name1 := "Manish"
	fmt.Println(name1)

	// The explicit float32 form could be written like this:
	// 明示的にfloat32型を指定する場合は、次のように書けます。
	// var price float32 = 50.5

	// Shorthand syntax also works for a floating-point value.
	// := を使えば、浮動小数点数の変数も宣言できます。
	price := 50.5
	fmt.Println(price)
}
