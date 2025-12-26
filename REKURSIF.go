package main
import "fmt"

func rekursif (n int) int{
	if n < 10{
		return n
	}
	
	return (n % 10) * rekursif(n/10)
}

func main(){
	var n, hasil int
	fmt.Scan(&n)
	
	hasil = rekursif(n)
	
	fmt.Print(hasil)
}	
	
	