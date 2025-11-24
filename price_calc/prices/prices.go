package prices

import (
	"fmt"
	"example.com/price_calc/conversion"
	"example.com/price_calc/filemanager"
)

type TaxIncludedPriceJob struct {
	IOManager        filemanager.FileManager
	TaxRate          float64
	InputPrices      []float64
	TaxIncludePrices map[string]float64 //map of original price to price with tax
}

func (job *TaxIncludedPriceJob) LoadPrices() error{
	lines, err := job.IOManager.ReadLines()
	if err != nil {
		fmt.Println("Error reading file:", err)
		return err
	}

	prices, err := conversion.StringToFloat64(lines)
	if err != nil {
		fmt.Println("Error converting prices:", err)
		return err
	}

	job.InputPrices = prices
	return nil
}

func (job *TaxIncludedPriceJob) Process(){
	if err := job.LoadPrices(); err != nil {
		return
	}

	result := make(map[string]float64)
	for _, price := range job.InputPrices {
		result[fmt.Sprintf("%.2f", price)] = price + (price * job.TaxRate)
	}
	job.TaxIncludePrices=result
	job.IOManager.WriteJSON(job)
}


func NewTaxIncludedPriceJob(fm filemanager.FileManager,taxRate float64) *TaxIncludedPriceJob{
	return &TaxIncludedPriceJob{
		IOManager:       fm,
		TaxRate:          taxRate,
		InputPrices:      []float64{10, 20, 30},
		TaxIncludePrices: make(map[string]float64),
	}
}

