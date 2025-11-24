package main
import( 
	"fmt"
	"errors"
)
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
//constructor function
// it returns a pointer to the struct
// by convention the name of the constructor function starts with New followed by the struct name
func NewUser(fname,lname string,age int) (* User,error){
	if fname=="" || lname=="" || age <=0{
		return nil, errors.New("invalid input data")
	}
	return & User{
	fName : fname,
	lName : lname,	
	Age :age,
	},nil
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
	//New user using constructor function
	appUser2,error:=NewUser(appUser1.fName,appUser1.lName,appUser1.Age)
	if error!=nil{
		fmt.Println("Error creating user:",error)
		return
	}
	  appUser2.printDetails()
	  appUser2.clearDetails()
	  appUser2.printDetails()

	appUser3,error:=NewUser(getUserData("please enter  your first name:"),getUserData("please enter  your last name:"),getUserAge("please enter your age:"))
	  	if error!=nil{
		fmt.Println("Error creating user:",error)
		return
	}
	  appUser3.printDetails()
	  appUser3.clearDetails()
	  appUser3.printDetails()

}// the below function is not a method as it is not attached to any struct normal use case
//  func printDetails(u *User){
// 	 fmt.Println("User Details are as follows:")
// 	 fmt.Println("First Name:", u.fName)
// 	 fmt.Println("Last Name:", u.lName)
// 	 fmt.Println("Age:", u.Age)
//  }
 func getUserData(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return input
}
func getUserAge(prompt string) int {
	var age int
	fmt.Print(prompt)
	fmt.Scanln(&age)
	return age
}
/*
when we use the structure outside thi file as a package we need to export the struct and its fields
by capitalizing the first letter of the struct and its fields
eg:
type User struct{
		FName string
		LName string
		Age int
	}
func NewUser(fname,lname string,age int) (* User,error){
	if fname=="" || lname=="" || age <=0{
		return nil, errors.New("invalid input data")
	}
	return & User{
	FName : fname,
	LName : lname,	
	Age :age,
	},nil
} in this the variables inside the struct are exported and can be used outside this package by capitalizing the first letter
we can call the function NewUser outside this package as it is exported ,by User.function name in the file in whih it is imported
*/