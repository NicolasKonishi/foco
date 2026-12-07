package main

import "strconv"

func main() {

}

func FizzBuzz(n int) string {
	//n deve ser divisivel por 3 e por 5. como? - if(n%3==0 && n%5==0) return "FizzBuzz" else if (n%3==0 && n%5!=0) return "Fizz" else if (n%3!=0&&n%5==0) return "Buzz" Else return n

	if n%3 == 0 && n%5 == 0 {
		return "FizzBuzz"
	} else if n%3 == 0 && n%5 != 0 {
		return "Fizz"
	} else if n%3 != 0 && n%5 == 0 {
		return "Buzz"
	} else {
		return strconv.Itoa(n)
	}
}
