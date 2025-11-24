from main package
import(
	"fmt"
	"os"
	"strings"
	"bufio"
)
//function to get long user input (with spaces)	
func getUserINput(prompt string) string {
	fmt.Print(prompt)
	reader:=bufio.NewReader(os.Stdin)
	input,err:=reader.ReadString("\n")
	if err!=nil{
		fmt.Println("Error reading input:",err)
		return ""
	}
	input=strings.TrimSuffix(input,"\n")
	return input
}

func main(){

name:=getUserINput("Enter your name:")
fmt.Println("Hello,",name)
}