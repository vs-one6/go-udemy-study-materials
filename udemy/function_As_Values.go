//function as values
package main

import (
	"fmt"
)
type transform func(int)int

func main (){
	numbers:= []int{1,2,3,4,5,6,7,8,8,9,10}
	doubleResult:= transformNumber(&numbers,double)
	fmt.Println("Doubled Numbers:",doubleResult)
	tripleResult:= transformNumber(&numbers,triple)
	fmt.Println("Tripled Numbers:",tripleResult)
	

}

func transformNumber(numbers *[]int,transform) []int {

	dNumber:= []int{}
	for _,value:= range *numbers {
		dNumber= append(dNumber,transform(value))
	}
	return dNumber

}
func double (number int )int {
	return number*2
}
func triple   (number int )int {
	return number*3
}