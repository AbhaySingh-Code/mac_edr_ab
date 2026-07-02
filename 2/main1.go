package main

/*
#include <stdio.h>

void sayHi(int n){
	printf("Hello from C, n = %d\n", n);
}
*/
import "C"
func main(){
	C.sayHi(C.int(42))
}
