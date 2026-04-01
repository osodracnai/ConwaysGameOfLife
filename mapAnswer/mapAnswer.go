package mapAnswer

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func GameOfLife(entrypoint string) {
	startTime := time.Now()
	file, err := os.Open(entrypoint)
	defer file.Close()
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	initialState := make(map[[2]int]bool)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "#") {
			continue
		}
		splitted := strings.Split(line, " ")
		x, err := strconv.Atoi(splitted[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(splitted[1])
		if err != nil {
			panic(err)
		}
		initialState[[2]int{x, y}] = true
	}

	//fmt.Println(initialState)

	for i := 0; i < 10; i++ {
		initialState = tick(initialState)
	}
	writeResult(initialState, entrypoint)
	fmt.Println("finished in", time.Since(startTime))
}

func fillNeighbours(state map[[2]int]bool) {
	for k, v := range state {
		if v {
			checkAliveSurroundings(k, state, true)
		}
	}

}
func writeResult(state map[[2]int]bool, entrypoint string) {
	file, err := os.Create(filepath.Join(entrypoint + "_MapResult"))
	defer file.Close()
	if err != nil {
		panic(err)
	}
	writer := bufio.NewWriter(file)
	defer writer.Flush()
	_, err = writer.WriteString("#Life 1.06\n")
	fmt.Print("#Life 1.06\n")
	if err != nil {
		panic(err)
	}
	for k, v := range state {
		if v {
			_, err = writer.WriteString(strconv.Itoa(k[0]) + " " + strconv.Itoa(k[1]) + "\n")
			if err != nil {
				panic(err)
			}
			fmt.Print(strconv.Itoa(k[0]) + " " + strconv.Itoa(k[1]) + "\n")
		}
	}

}
func tick(state map[[2]int]bool) map[[2]int]bool {
	/*
		Any live cell with fewer than two live neighbours dies, as if by underpopulation.
		Any live cell with two or three live neighbours lives on to the next generation.
		Any live cell with more than three live neighbours dies, as if by overpopulation.
		Any dead cell with exactly three live neighbours becomes a live cell, as if by reproduction.

		If an "alive" cell had less than 2 or more than 3 alive neighbors (in any of the 8
		surrounding cells), it becomes dead.

		If a "dead" cell had *exactly* 3 alive neighbors, it becomes alive.
	*/
	newState := maps.Clone(state)

	for key, value := range state {
		surroundings := checkAliveSurroundings(key, state, false)
		if value {
			if surroundings < 2 || surroundings > 3 {
				newState[key] = false
			}
		} else {
			if surroundings == 3 {
				newState[key] = true
				fillNeighbours(newState)
			}
		}
	}
	return newState
}

func checkAliveSurroundings(coordinate [2]int, state map[[2]int]bool, fillSurroundings bool) int {
	/*
		i+1 j+0
		i+1 j+1
		i+1 j-1

		i-1 j+0
		i-1 j+1
		i-1 j-1

		i j+1
		i j-1

	*/
	count := 0

	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if x == 0 && y == 0 {
				continue
			}
			surrX := coordinate[0] + x
			surrY := coordinate[1] + y
			if fillSurroundings {
				_, ok := state[[2]int{surrX, surrY}]
				if !ok {
					state[[2]int{surrX, surrY}] = false
				}
			}
			if state[[2]int{surrX, surrY}] {
				count++
			}
		}
	}
	return count
}
