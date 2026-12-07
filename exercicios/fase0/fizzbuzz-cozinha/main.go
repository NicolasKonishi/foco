package main

import (
	"fmt"
	"strconv"
)

func main() {

	for i := 1; i <= 30; i += 1 {
		fmt.Println(FizzBuzz(i))
	}

}

func FizzBuzz(n int) string {
	//n deve ser divisivel por 3 e por 5. como? - if(n%3==0 && n%5==0) return "FizzBuzz" else if (n%3==0 && n%5!=0) return "Fizz" else if (n%3!=0&&n%5==0) return "Buzz" Else return n

	if n%3 == 0 && n%5 == 0 {
		return "Combo"
	} else if n%3 == 0 {
		return "Pizza"
	} else if n%5 == 0 {
		return "Suco"
	} else {
		return strconv.Itoa(n)
	}
}
