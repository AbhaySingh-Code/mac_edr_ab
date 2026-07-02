package main

/*
#include <stdio.h>

int addNumber(int a, int b){
	return a + b;
}
*/
import "C"
import "fmt"

func main(){
	result := C.addNumber(C.int(3), C.int(5))
	fmt.Printf("Result is: %d\n", int(result))
}
