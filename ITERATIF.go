package main
import "fmt"

func main(){
	var i,digit,hasil, angka int
	
	fmt.Scan(&angka)
	hasil = 1
	
	for i = angka; i > 0; i /= 10{
		digit = i % 10
		hasil *= digit
	}
	
	fmt.Print(hasil)
}