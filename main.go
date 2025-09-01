package main

import("fmt")

func main() {
	var num1 float64
	var num2 float64

	fmt.Println("Enter the 2 numbers to perform operation")
	fmt.Scan(&num1,&num2)

	fmt.Println("Entered numbers are : ", num1, " ",num2)

	fmt.Println("Enter the operation to be performed * + - / ")
	var sign string

	fmt.Scan(&sign)


	fmt.Println(performOperation(num1,num2,sign))

 	
}

func performOperation(num1 float64, num2 float64, operator string)  float64{

	var d float64

	switch operator {
		case "+" :
			d = num1 + num2
		case "-" :
			d = num1-num2
		case "*" :
			d = num1 * num2
		case "/" :
			d = num1 / num2

	}
	return d
	
}