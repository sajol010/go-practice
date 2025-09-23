package main
import "fmt"

func sum(firstNumber int, secondNumber int) int {
	return firstNumber + secondNumber
}

func main(){
	var resultOfSum int = sum(5, 10)
	fmt.Println(resultOfSum)
}