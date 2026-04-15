package  main

import (
	"fmt"
	"time"
	"math/rand"
	"bufio"
	"os"
	"log"
	"strings"
	"strconv"
	
)
var pl=fmt.Print
func main() {
	seedSecs:=time.Now().Unix()
	rand.Seed(seedSecs)
	randVal := rand.Intn(100)+1
		fmt.Printf("guess a number between 0 and 100 \n")
	 maxTries :=3
	 	 tries:=0
        reader :=bufio.NewReader(os.Stdin)


	for true{


		if tries == maxTries{
			pl("max tries reach \n")
			fmt.Printf("The Correct Guess is %d \n",randVal)
			pl("Game Over \n")
			break
		}
		
			pl("Enter a guess :")
		guess,err := reader.ReadString('\n')

		if err != nil { 
			log.Fatal(err)
		}
		guess = strings.TrimSpace(guess)

		iGuess,err := strconv.Atoi(guess)

		if err != nil{
			log.Fatal("invalid input")
			continue
		}
	
				tries++

		if iGuess > randVal{
			fmt.Printf("guess is lower\n")
			
		}else if iGuess < randVal{
			pl("guess is higher\n")
			}else{
			pl("you got it !\n")
			break
		}
		fmt.Printf("you have %d guess remaining\n",maxTries-tries)
	}

	
			

			}







