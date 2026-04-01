package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func main() {
	startTime := time.Now()
	var initialState [][]int64
	size := 7
	generations := 10
	entrypoint := "./testdata/horizontal.lif"
	initialState = make([][]int64, size)
	for i := range initialState {
		initialState[i] = make([]int64, size)
	}

	path, err := filepath.Abs(entrypoint)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	coordinatesX, coordinatesY, err := fileParser(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if len(coordinatesX) != len(coordinatesY) {
		fmt.Println("coordinatesX and coordinatesY are different")
		os.Exit(1)
	}

	initialState = BuildInitialState(size, coordinatesX, coordinatesY)

	//PrintState(initialState)

	for _ = range generations {
		initialState = tick(initialState)
		//PrintState(initialState)
	}

	writeResult(size, initialState, entrypoint)
	fmt.Println("finished in ", time.Since(startTime))
}

func writeResult(size int, state [][]int64, entrypoint string) {
	zero := size / 2
	coordinatesX, coordinatesY := []int{}, []int{}
	for i := range state {
		for j := range state[i] {
			if state[i][j] == 1 {
				coordinatesX = append(coordinatesX, j-zero)
				coordinatesY = append(coordinatesY, i-zero)
			}
		}
	}
	//fmt.Println("coordinatesX:", coordinatesX)
	//fmt.Println("coordinatesY:", coordinatesY)
	file, err := os.Create(filepath.Join(entrypoint + "_result"))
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
	for i := range coordinatesX {
		_, err = writer.WriteString(strconv.Itoa(coordinatesX[i]) + " " + strconv.Itoa(coordinatesY[i]) + "\n")
		fmt.Print(strconv.Itoa(coordinatesX[i]) + " " + strconv.Itoa(coordinatesY[i]) + "\n")
	}

}
func tick(state [][]int64) [][]int64 {
	/*
		Any live cell with fewer than two live neighbours dies, as if by underpopulation.
		Any live cell with two or three live neighbours lives on to the next generation.
		Any live cell with more than three live neighbours dies, as if by overpopulation.
		Any dead cell with exactly three live neighbours becomes a live cell, as if by reproduction.

		If an "alive" cell had less than 2 or more than 3 alive neighbors (in any of the 8
		surrounding cells), it becomes dead.

		If a "dead" cell had *exactly* 3 alive neighbors, it becomes alive.
	*/
	newState := cloneMatrix(state)
	for i := range state {
		for j := range state[i] {
			surroundings := checkAliveSurroundings(i, j, state)
			if state[i][j] == 1 {
				if surroundings < 2 || surroundings > 3 {
					newState[i][j] = 0
				}
			} else {
				if surroundings == 3 {
					newState[i][j] = 1
				}
			}
		}
	}
	return newState
}
func cloneMatrix(original [][]int64) [][]int64 {
	rows := len(original)
	clone := make([][]int64, rows)

	for i := range original {
		clone[i] = make([]int64, len(original[i]))
		copy(clone[i], original[i])
	}

	return clone
}
func checkAliveSurroundings(i, j int, state [][]int64) int {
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
	rows := len(state)
	cols := len(state[0])
	count := 0

	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if x == 0 && y == 0 {
				continue
			}
			surrX := i + x
			surrY := j + y

			if surrX >= 0 && surrX < cols && surrY >= 0 && surrY < rows {
				if state[surrX][surrY] == 1 {
					count++
				}
			}
		}
	}
	return count
}
func PrintState(state [][]int64) {
	for i := range state {
		for j := range state[i] {
			fmt.Printf("%d ", state[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}

func fileParser(filePath string) ([]int, []int, error) {
	file, err := os.OpenFile(filePath, os.O_RDONLY, 0666)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	coordinatesX := []int{}
	coordinatesY := []int{}
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "#") {
			continue
		}
		coordinates := strings.Split(scanner.Text(), " ")
		if len(coordinates) != 2 {
			panic("invalid coordinates")
		}
		coordinateX, err := strconv.Atoi(coordinates[0])
		if err != nil {
			panic(err)
		}
		coordinateY, err := strconv.Atoi(coordinates[1])
		if err != nil {
			panic(err)
		}
		//fmt.Println(coordinateX, coordinateY)
		coordinatesX = append(coordinatesX, coordinateX)
		coordinatesY = append(coordinatesY, coordinateY)
	}
	return coordinatesX, coordinatesY, scanner.Err()
}

func BuildInitialState(size int, coordinatesX, coordinatesY []int) [][]int64 {
	zeroReference := size / 2

	matrix := make([][]int64, size)
	for i := range matrix {
		matrix[i] = make([]int64, size)
	}

	for i := range coordinatesX {
		matrix[zeroReference-coordinatesY[i]][zeroReference+coordinatesX[i]] = 1
	}

	return matrix
}
