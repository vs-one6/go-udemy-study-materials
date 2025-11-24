package filemanager

import(
	"os"
	"bufio"
	"errors"
	"encoding/json"
)
type FileManager struct{
	InputFilePath string
	OutputFilePath string
}


 
func (fm FileManager) ReadLines() ([]string,error) {
	file,err:=os.Open(fm.InputFilePath)
	if err!= nil{
		return nil,errors.New("error opening file.")
	}


	scanner:=bufio.NewScanner(file)
	var lines []string
	for scanner.Scan(){
		lines= append(lines,scanner.Text())// to read from file  line by line
	}
	err=scanner.Err()
	if err!=nil{
		file.Close()
		return nil,errors.New("error reading file.")	
	}
	file.Close()
	return lines,nil

 }
 func (fm FileManager)WriteJSON(data interface{}) error{
	 file,err:=os.Create(fm.OutputFilePath)
	if err!=nil{
		return errors.New("error creating file.")	
	}
	encoder:=json.NewEncoder(file)
	err=encoder.Encode(data)
	if err!=nil{
		file.Close()
		return errors.New("error writing json data to file.")	
	}
	file.Close()
	return nil
 }
 func New(inputPath,outputPath string) FileManager{
	return FileManager{
		InputFilePath:inputpath,
		OutputFilePath: outputpath,
	}
 }