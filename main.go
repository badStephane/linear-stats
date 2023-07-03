package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Please provide a file name as an argument")
		return
	}

	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Couldn't open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var array []float64
	for scanner.Scan() {
		val, err := strconv.ParseFloat(scanner.Text(), 64)
		if err != nil {
			log.Printf("Error converting line to float: %v", err)
			return
		}
		array = append(array, val)
	}

	m, b, corr := calculateStatistics(array)
	fmt.Printf("Linear Regression Line: y = %0.6fx + %0.6f\n", m, b)
	fmt.Printf("Pearson Correlation Coefficient: %0.10f\n", corr)
}

func calculateStatistics(array []float64) (float64, float64, float64) {
	var sumX, sumY, sumXY float64
	var squareSumX, squareSumY float64
	n := float64(len(array))

	for i, val := range array {
		sumX += float64(i)
		sumY += val
		sumXY += float64(i) * val
		squareSumX += float64(i) * float64(i)
		squareSumY += val * val
	}

	m := (n*sumXY - sumX*sumY) / (n*squareSumX - sumX*sumX)
	b := (sumY / n) - (m * sumX / n)
	corr := (n*sumXY - sumX*sumY) / math.Sqrt((n*squareSumX-sumX*sumX)*(n*squareSumY-sumY*sumY))

	return m, b, corr
}
