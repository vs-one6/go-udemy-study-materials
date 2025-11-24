package main 
import (
	"fmt"
)
func main(){
	sum:=sumup(1,2,3,4,5,6,7,8,9,10)
	fmt.Println("Sum is:",sum)
}
func sumup(numbers ...int)int {
	total:=0
	for _,value:= range numbers{
		total += value
	}
	return total
}
//this is variadic function which can take variable number of arguments of same type
//here numbers ...int means it can take any number of int arguments
//we can also pass slice to variadic function using ... operator
//eg: nums:= []int{1,2,3,4,5}
//    sumup(nums...)	
//Note: Variadic function can have only one variadic parameter and it must be the last parameter in the function signature.
//... collect all operator