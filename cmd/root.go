/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ngg",
	Short: "A number guessing game",
	Long:  `Number guessing game, just run ngg to start`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		go handleInput(guessChan) //goroutine to get input
		startGame()               //game starter
	},
}

var levels = map[int]string{
	1: "Easy",
	2: "Medium",
	3: "Hard",
}
var difficultyLevel string
var guess string = ""
var chances int
var randomNumber int
var totalSeconds int
var correct bool = false
var attempts int
var playerWantsToPlayAgain string
var guessChan = make(chan string)

func reset() {

	difficultyLevel = ""
	guess = ""
	randomNumber = 0
	totalSeconds = 0
	attempts = 0
	askPlayer()
}

func askPlayer() {
	fmt.Print("\nDo you want to Play again?(Yes/No) ")
	playerWantsToPlayAgain = <-guessChan                             //goroutine sends input through guessChan
	playerWantsToPlayAgain = strings.ToLower(playerWantsToPlayAgain) //converts the input to lowercase
	if playerWantsToPlayAgain == "yes" {
		correct = false //sets correct to false for game()
		startGame()
	} else {
		fmt.Println("Aw, see you later then!")
		os.Exit(0)
	}
}

func startGame() {

	fmt.Println(`
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.		
You'll be given a number of chances to guess the correct number.
		`)
	fmt.Println(`
Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)
		`)

	fmt.Print("Enter your choice: ")
	difficultyLevel = <-guessChan             //receives input from goroutine
	num, err := strconv.Atoi(difficultyLevel) //converts input to int
	if err == nil {
		fmt.Printf("Great! You have selected the %s difficulty level. \n", levels[num])
		fmt.Println("Let's start the game!")
		game()
	} else {
		fmt.Println(err)
	}
}

func game() {
	attempts = 0
	var timerChan = make(chan bool) //channel for timer

	switch difficultyLevel {
	case "1":
		{
			chances = 10
			totalSeconds = 30
		}

	case "2":
		{
			chances = 5
			totalSeconds = 15
		}

	case "3":
		{
			chances = 3
			totalSeconds = 5
		}

	}
	min := totalSeconds / 60
	sec := totalSeconds % 60
	fmt.Printf("You have %d chances", chances)
	fmt.Printf("\nAnd have %02d:%02d left", min, sec)
	go timer(timerChan) //starts timer goroutine

	randomNumber = rand.Intn(100)     //gets random number
	fmt.Print("\nEnter your guess: ") //first "Enter your guess:"
	for correct == false {            //runs until correct is true
		select { //waits for either channel to become ready
		case <-timerChan: //this receives, end game
			{
				fmt.Println("Time's Up")
				fmt.Printf("\nThe number was %d", randomNumber)
				reset()
			}
		case gottenNum := <-guessChan: //this receives, handleguess and ask for another if allowed
			{
				handleGuess(gottenNum)
				fmt.Print("\nEnter your guess: ")
			}
		}

	}

}

func handleInput(guessChan chan string) {

	for { //infinite loop that scans for input
		fmt.Scan(&guess)
		guessChan <- guess
	}

}

func handleGuess(guess string) {

	attempts++ //increase attempt by 1

	min := totalSeconds / 60
	sec := totalSeconds % 60
	num, _ := strconv.Atoi(guess) //convert guess to int
	chancesLeft := chances - attempts
	switch num == randomNumber {
	case true:
		fmt.Printf("Congratulations! You guessed the correct number in %d attempts", attempts)
		correct = true //ends game loop
		reset()        //resets
	case false:
		if num < randomNumber && attempts != chances {
			fmt.Printf("Incorrect! The number is greater than %d\n", num)
			fmt.Printf("Chances Left -  %d\n", chancesLeft)
			fmt.Printf("You have %02d:%02d left", min, sec)

		} else if num > randomNumber && attempts != chances {
			fmt.Printf("Incorrect! The number is less than %d\n", num)
			fmt.Printf("Chances Left -  %d\n", chancesLeft)
			fmt.Printf("You have %02d:%02d left", min, sec)
		} else {
			fmt.Println("You ran out of chances, better luck next time")
			fmt.Printf("The number was %d", randomNumber)
			reset()
		}
	}
}

func timer(timerChan chan bool) { //timer
	ticker := time.NewTicker(1 * time.Second) //ticker that updates every second
	defer ticker.Stop()                       //prevents future ticks (works like clearInterval in js)
	for totalSeconds > 0 {                    //time left? run loop again
		<-ticker.C //update ticker channel
		totalSeconds--

	}
	if totalSeconds == 0 && correct == false && attempts != chances { //if theres no time left, user has not guessed correctly and they still have chances left
		timerChan <- true
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ngg.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
