package main
import "fmt"
type User struct{
		fName string
		lName string
		Age int
	}
	//( u User) is called receiver argument
	// the below function is  attached to the user struct and thus called a method
func(u User)printDetails(){
	 fmt.Println("User Details are as follows:")
	 fmt.Println("First Name:", u.fName)
	 fmt.Println("Last Name:", u.lName)
	 fmt.Println("Age:", u.Age)
 }
 //clear struct values
 // there is no need to dereference the pointer u as go does it automatically
func (u *User)clearDetails(){
	u.fName = ""
	u.lName = ""
}
/*when u create an instance of struct it is called struct literal 
 it should be in main function 
 value should be assigned and seperated by commas*/
func main() {
	 appUser1 := User{
	fName : getUserData("please enter  your first name:"),
	lName : getUserData("please enter  your last name:"),	
	Age :getUserAge("please enter your age:"),
	}
	 //printDetails(&appUser1) -> the non attached function call
	  appUser1.printDetails()
	  appUser1.clearDetails()
	  appUser1.printDetails()

}// the below function is not a method as it is not attached to any struct normal use case
//  func printDetails(u *User){
// 	 fmt.Println("User Details are as follows:")
// 	 fmt.Println("First Name:", u.fName)
// 	 fmt.Println("Last Name:", u.lName)
// 	 fmt.Println("Age:", u.Age)
//  }
 func getUserData(prompt string) input string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return
}
func getUserAge(prompt string) int {
	var age int
	fmt.Print(prompt)
	fmt.Scanln(&age)
	return age
}