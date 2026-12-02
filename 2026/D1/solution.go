package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"
)

//go:embed input.txt
var inputDay string

func part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var result = 1
	var nb_elt = 3
	var l_iteration map[int]int
	l_iteration = make(map[int]int)

	for _, line := range lines {
		c, _ := strconv.Atoi(line[0:len(line)-1])
		if(l_iteration[c] == 0){
			l_iteration[c] = 1
		}else{
			l_iteration[c]++
		}
	}

	for i := 0; i < nb_elt; i++ {
		best := 0
		best_key := 0
		for key, value := range l_iteration {
			if value > best {
				best = value
				best_key = key
			}
		}
		result *= best_key
		delete(l_iteration, best_key)
	}

	return result
}

func part2(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var result = 1
	var nb_elt = 3
	var l_iteration map[int]int
	l_iteration = make(map[int]int)

	for _, line := range lines {
		c, _ := strconv.Atoi(line[0:len(line)-1])
		if(l_iteration[c] == 0){
			l_iteration[c] = 1
		}else{
			l_iteration[c]++
		}
	}

	for i := 0; i < nb_elt; i++ {
		best := 99999999999
		best_key := 0
		for key, value := range l_iteration {
			if value < best {
				best = value
				best_key = key
			}
		}
		result *= best_key
		delete(l_iteration, best_key)
	}

	return result
}


func main() {
	start := time.Now()
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("	AOC 2026 Day1 : ")
	fmt.Println("		-part1 : ", part1(inputDay), "			//made in ", time.Since(start))
	start = time.Now()
	fmt.Println("		-part2 : ", part2(inputDay), "			//made in ", time.Since(start))
	fmt.Println("--------------------------------------------------------------")
}
