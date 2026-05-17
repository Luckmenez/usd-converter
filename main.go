package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type JsonData struct {
    Base string `json:"base"`
    Date string `json:"date"`
    Rates map[string]float64 `json:"rates"`
}

func checkError(err error) {
    if err != nil {
        fmt.Println("Erro:", err)
        return
    }
}

func main() {
    args := os.Args 
	checkArgs(args)
	jsonData := readFile("conversion-values.json")
	fromCurrency := args[1]
	amount, err := strconv.ParseFloat(args[2], 64)
	checkError(err)
	convertedAmount := convertCurrency(jsonData, fromCurrency, amount)
	fmt.Printf("%.2f BRL = %.2f %s\n", amount, convertedAmount, fromCurrency)
}

func checkArgs(args []string) {
    if len(args) < 2 {
        fmt.Println("Nenhum argumento fornecido")
        os.Exit(1)
    }
}

func readFile(filename string) string {
	path := filepath.Join(".", filename)
    content, err := os.ReadFile(path)
    checkError(err)
    return string(content)
}

func convertCurrency(jsonData string,  fromCurrency string, amount float64) float64 {
	var data JsonData
	err := json.Unmarshal([]byte(jsonData), &data)
	checkError(err)
	rate := data.Rates[fromCurrency]
	return amount * rate
}
