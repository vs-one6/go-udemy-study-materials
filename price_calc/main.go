package main
import(
	"example.com/price_calc/prices"
)
func main(){
	taxRates:= []float64{0.05,0.1,0.15}
	for _, taxRate:= range taxRates{
		fm:=filemanager.New("prices.txt",fmt.Sprintf("output_tax_%.0f.json",taxRate*100))
		priceJob:=prices.NewTaxIncludedPriceJob(fm,taxRate)
		priceJob.Process()

	}

}