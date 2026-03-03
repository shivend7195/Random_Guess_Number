package main

import (
	"fmt"
	"math/rand/v2"
	
)

func main() {

	fmt.Println("\"Welcome To Random Number Guessing Game..\" ")
	fmt.Println("You need to guess between 0 an 100")
	Number := rand.IntN(7)

	var guess int
	attempts := 0

	running := true
	//fmt.Print("Make a Guess >> ")
	for running{
		fmt.Print("Make a Guess >> ")
		if _,err := fmt.Scanln(&guess); err != nil{
			fmt.Println("Enter a valid integer Number please")
			continue
		}
		
		attempts++
		if guess == Number{

			fmt.Println("That is Correct!")
			break
		}else if guess > Number{
			fmt.Println("Too High :(")

		}else if guess < Number {
			fmt.Println("Too Low!")
		}
	}
	fmt.Println(Number)
	fmt.Println("*-----*")
	fmt.Printf("You guessed the number in %d attempts\n", attempts)

	

	fmt.Println("GoodBye :) ")

}
