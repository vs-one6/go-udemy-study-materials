package main
import "fmt"
 func main(){
	//syntax
	prices:=[6]float64{23.4,45.6,12.3,67.8,34.5,89.0} 
	fmt.Println("Prices Array:",prices)
	//accessing elements
	fmt.Println("First Price:",prices[0])
	fmt.Println("Third Price:",prices[2])
	//modifying elements
	prices[1]=50.0
	fmt.Println("Modified Prices Array:",prices)
	//length of array
	fmt.Println("Length of Prices Array:",len(prices))
}
// Note: Arrays in Go have a fixed size defined at declaration. To work with dynamic collections, consider using slices.
