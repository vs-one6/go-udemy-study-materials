package main
import (
	"fmt"
	"math"
)
func main(){
	numbers:= []int{1,2,3,4,5,6,7,8,9,10}
	//anonymous function to calculate square of each number
	squaredNumbers :=[] int {}
	for _,value:= range numbers{
		squaredNumbers=append(squaredNumbers, func()int { //in append we call the anonymous function immediately using ()
			return math.Pow(float64(value),2)
		}())
	}
	fmt.Println("Squared Numbers:",squaredNumbers)	
}
 