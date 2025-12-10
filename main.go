package main

import "fmt"

func main() {

	var b byte = 255
	var smallI int32 = 2147483647
	var bigI uint64 = 18446744073709551615
	fmt.Println("Byte value:", b)
	fmt.Println("Int32 value:", smallI)
	fmt.Println("Uint64 value:", bigI)

	sum1 := smallI + 1
	sum2 := bigI + 1
	sum3 := b + 1

	fmt.Println("Int32 sum:", sum1)
	fmt.Println("Uint64 sum:", sum2)
	fmt.Println("Byte sum:", sum3)
}
