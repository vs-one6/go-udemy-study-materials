// map is dyanmi1c key-value pair data structure in size and arrays are fixed size
package main 
import "fmt"
func main() {
 webites := map[string] string{
	"Google": "www.google.com",
	"Udemy":  "www.udemy.com",
	"GitHub": "www.github.com",	
	"Amazon Web Service": "www.aws.amazon.com",
 }
 fmt.Println("Original map:", webites)
 
 // Accessing a value by key
 fmt.Println("Udemy website:", webites["Udemy"])
 // slice with make
 //userNames := make([]string,2)
 // maps with make
 //custom type
  //prices:=make(map[string]float64)
  //introducing custom type for map instead of using map[string]float64 every time
 type floatMap map[string]float64
 prices := make(floatMap)
 //prices:=make(map[string]float64)
 prices["apple"] = 0.99
 prices["banana"] = 0.59
 fmt.Println("Prices map:", prices)
 userAges := make(map[string]int)
 userAges["Alice"] = 30
 userAges["Bob"] = 25
 fmt.Println("User Ages map:", userAges)
 
 // Adding a new key-value pair
 webites["StackOverflow"] = "www.stackoverflow.com"
 fmt.Println("After adding StackOverflow:", webites)
 
 // Deleting a key-value pair
 delete(webites, "GitHub")
 fmt.Println("After deleting GitHub:", webites)
 
 // Checking if a key exists
	age, exists := userAges["Alice"]
	if exists {
		fmt.Println("Alice's age is:", age)
	} else {
		fmt.Println("Alice's age not found")
	}
	
	// Iterating over a map
	fmt.Println("Iterating over webites map:")
	for key, value := range webites {
		fmt.Printf("Key: %s, Value: %s\n", key, value)
	}
}
// difference between map and struct
// map is dynamic key-value pair data structure in size and arrays are fixed size
// map keys are unique and unordered where as struct fields are ordered and can be same
// map can be created using make function or map literals where as struct is created using struct literals or new keyword
// map is reference type where as struct is value type
// map provides built-in functions like delete, len etc where as struct does not have built-in functions
// map is used when we need dynamic key-value pairs where as struct is used when we need fixed fields with specific types	
