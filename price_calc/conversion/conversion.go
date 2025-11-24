package conversion
import (
	"strconv"
	"errors"
)
 func StringToFloat64(strings[]string) ([]float64, error) {
	var floats []float64
	for _,string := range strings{

		floatVal,err:=strconv.ParseFloat(string,64)

		if err!=nil{
		return nil,errors.New("failed to convert  to float64.")
	}
	floats=append(floats,floatVal)

 }
 return floats,nil
}

