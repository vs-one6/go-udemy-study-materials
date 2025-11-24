//interfacing in go
package main
 import "fmt"

 type shape interface{
	area() float64 // only have the method signatures
	perimeter() float64
 }
  type reactangle struct{
	  length float64
	  breadth float64	
  }
  type circe struct{
	  radius float64	
  }
  //The receiver (r rectangle) or (c circle) means these functions belong to that struct type.
//Both rectangle and circle implement area() and perimeter(), fulfilling the interface.
  func(r reactangle) area() float64{ 
	  return r.length*r.breadth //Any type that implements both area() and perimeter() is considered a shape.
  }
  func(r reactangle) perimeter() float64{
	  return 2*(r.length+r.breadth)
  }
  func(c circe) area() float64{
	  return 3.14*c.radius*c.radius
  }
  func(c circe) perimeter() float64{
	  return 2*3.14*c.radius
  }
  func printShapeDetails(s shape){
	  fmt.Println("Area:",s.area())
	  fmt.Println("Perimeter:",s.perimeter())
  }
  func main(){
	  r:=reactangle{length:5,breadth:3}
	  c:=circe{radius:4}
	  fmt.Println("Rectangle Details:")
	  printShapeDetails(r)
	  fmt.Println("Circle Details:")
	  printShapeDetails(c)
	  main1()
	  printRaw(r)
	  printRaw(c)	
  }
  //---------------------------EMBEDDED INTERFACES------------------------
  type printable interface{
	  print()
  }
  type document struct{
	  title string
	  content string
  }
  //embedded interface
  type printableDocument interface{
	  shape
	  printable
  }
  func(d document) print(){
	  fmt.Println("Title:",d.title)
	  fmt.Println("Content:",d.content)
  }
  func (d document) area() float64 {
    return 0
}

func (d document) perimeter() float64 {
    return 0
}
  func main1(){
	  d:=document{title:"Go Interfaces",content:"Interfaces in Go provide a way to specify the behavior of an object."}
	  var pd printableDocument=d // document implements printableDocument
	  pd.print() // calls document's print method
  }	
  
  func printRaw(raw interface{}){
	  fmt.Printf("Value: %v, Type: %T\n",raw,raw) // accept any type of value
  }