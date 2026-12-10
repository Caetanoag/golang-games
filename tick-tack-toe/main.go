package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func allEqual(arr []string) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i] != arr[0] || arr[i] == "n" {
			return false
		}
	}

	return true
}
func allEqualColumn(matrix [3][3]string, col int) bool {
	for i := 1; i < len(matrix); i++ {
		if matrix[i][col] != matrix[0][col] || matrix[i][col] == "n" {
			return false
		}
	}

	return true
}
func printGameState(game_state [3][3]string) {
	fmt.Println("|---|---|---|")
	for i := range 3 {
		for j := range 3 {
			print_var := " "
			if game_state[i][j] != "n" {
				print_var = game_state[i][j]
			}
			fmt.Printf("| %s ", print_var)
			if j == 2 {
				fmt.Println("|")
			}
		}
		fmt.Println("|---|---|---|")
	}
}
func getPlayerSymbol(player int) (symb string) {
	if player == 0 {
		return "O"
	}
	return "X"
}
func extractCoordinates(movement string) (ok bool, coordinate [2]int) {
	var final_move = [2]int{-1, -1}
	movement = strings.ReplaceAll(movement, " ", "")
	if len(movement) != 5 {
		fmt.Printf("Error: Invalid format, must use (n1, n2)\n")
		return false, final_move
	}
	if movement[0] != '(' || movement[4] != ')' || movement[2] != ',' {
		fmt.Printf("Error: Invalid format, must use (n1, n2)\n")
		return false, final_move
	}
	x, err := strconv.Atoi(string(movement[1]))
	if err != nil || x < 0 || x >= 3 {
		fmt.Printf("Error: first coordinate is not valid, must be between 0 and 2\n")
		return false, final_move
	}
	var y int
	y, err = strconv.Atoi(string(movement[3]))
	if err != nil || y < 0 || y >= 3 {
		fmt.Printf("Error: second coordinate is not valid, must be between 0 and 2\n")
		return false, final_move
	}
	final_move[0] = x
	final_move[1] = y
	return true, final_move
}
func playMovement(movement string, player int, game_state *[3][3]string) (ok bool, err string) {
	ok, coordinates := extractCoordinates(movement)
	if !ok {
		fmt.Println("Invalid Movement, try again")
		return false, "Invalid movement"
	}
	x, y := coordinates[0], coordinates[1]
	if game_state[x][y] != "n" {
		fmt.Println("Position already filled")
		return false, "Position already filled"
	}
	game_state[x][y] = getPlayerSymbol(player)
	return true, "Success"
}
func gameEnded(game_state [3][3]string) (ended bool) {
	for i := range 3 {
		if allEqual(game_state[i][:3]) {
			return true
		}
	}
	for i := range 3 {
		if allEqualColumn(game_state, i) {
			return true
		}
	}
	if allEqual([]string{game_state[0][0], game_state[1][1], game_state[2][2]}) ||
		allEqual([]string{game_state[0][2], game_state[1][1], game_state[2][0]}) {
		return true
	}
	return false
}
func main() {
	var game_state = [3][3]string{{"n", "n", "n"}, {"n", "n", "n"}, {"n", "n", "n"}}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Tick Tack Toe")
	var player = 0 // x

	plays := 0
	printGameState(game_state)
	for true {
		if gameEnded(game_state) {
			fmt.Printf("Player %s Won!", getPlayerSymbol((player+1)%2))
			break
		}
		if plays >= 9 {
			fmt.Print("No one won.")
			break
		}
		fmt.Printf("%d. Insert coordinates in the format (x, y) (You are %s): \n", plays, getPlayerSymbol((player)))
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Read error:", err)
			}
			return
		}
		movement := scanner.Text()
		for true {
			if ok, _ := playMovement(movement, player, &game_state); !ok {
				fmt.Println("Try again")
				fmt.Printf("%d. Insert coordinates in the format (x, y) (You are %s): \n", plays, getPlayerSymbol((player)))
				if !scanner.Scan() {
					if err := scanner.Err(); err != nil {
						fmt.Println("Read error:", err)
					}
					return
				}
				movement = scanner.Text()
				continue
			}
			break
		}
		fmt.Println(`==========================`)
		printGameState(game_state)
		player = (player + 1) % 2
		plays++
	}
}
