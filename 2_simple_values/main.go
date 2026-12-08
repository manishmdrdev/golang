package main

import "fmt"

// main runs automatically when the program starts.
// main関数は、プログラムの開始時に自動的に実行されます。
func main() {
	// Integer addition: calculate 1 + 1 and print 2.
	// 整数の足し算です。1 + 1 の計算結果である 2 を出力します。
	fmt.Println(1 + 1)

	// A string is text surrounded by double quotes.
	// 文字列はダブルクォーテーションで囲まれたテキストです。
	fmt.Println("Hello Go Lang")

	// Boolean values represent true or false.
	// bool型は true（真）または false（偽）の値を表します。
	fmt.Println(true)
	fmt.Println(false)

	// A floating-point value contains a decimal point.
	// 浮動小数点数は、小数点を含む数値です。
	fmt.Println(10.4)

	// Divide 7.0 by 3.0 and print the floating-point result.
	// 7.0 を 3.0 で割った浮動小数点数の計算結果を出力します。
	fmt.Println(7.0 / 3.0)
}
