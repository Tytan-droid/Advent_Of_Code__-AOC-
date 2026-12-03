package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed input.txt
var inputDay string

func return_index(s string, l_pt [6]string) int {
	for i := 0; i < len(l_pt); i++ {
		if l_pt[i] == s {
			return i
		}
	}
	return -1
}

func find_next(current string, next string, l_pt [6]string) int {
	var ind_current = return_index(current, l_pt)
	var ind_next = return_index(next, l_pt)
	var result = (ind_next - ind_current + 6) % 6
	if result == 0 {
		return len(l_pt)
	}
	return result
}

func part1(input string) int {
	input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var line = lines[0]
	var result = 0
	var current = "r"
	var l_pt = [6]string{"r", "o", "y", "g", "b", "v"}
	for i := 0; i < len(line)-1; i++ {
		var next = string(line[i])
		var diff = find_next(current,next,l_pt)
		result += diff
		current = next
	}
	return result
}

func add_color( s string, n int, nb string) string {
	var result = s
	for i := 0; i < n; i++ {
		result += nb
	}
	return result
}

func rearrangement_color(string_line string, l_pt [6]string) string {
	var result = ""
	var l_iteration map[string]int
	l_iteration = make(map[string]int)
	for i := 0; i < len(string_line); i++ {
		c := string(string_line[i])
		if(l_iteration[c] == 0){
			l_iteration[c] = 1
		}else{
		l_iteration[c]++
		}
	}
	result = add_color(result, l_iteration["r"], "r")
	result = add_color(result, l_iteration["v"], "v")
	result = add_color(result, l_iteration["b"], "b")
	result = add_color(result, l_iteration["g"], "g")
	result = add_color(result, l_iteration["y"], "y")
	result = add_color(result, l_iteration["o"], "o")

	return result
}

func part2(input string) int {
input = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(input, "\n")
	var line = lines[0]
	var string_line = string(line)
	var result = 0
	var current = "r"
	var l_pt = [6]string{"r", "o", "y", "g", "b", "v"}
	var string_line_r = rearrangement_color(string_line, l_pt)
	for i := 0; i < len(string_line_r); i++ {
		var next = string(string_line_r[i])
		var diff = find_next(current,next,l_pt)
		result += diff
		current = next
	}
	return result
}



func main() {
	start := time.Now()
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("	AOC 2026 Day2 : ")
	fmt.Println("		-part1 : ", part1(inputDay), "			//made in ", time.Since(start))
	start = time.Now()
	fmt.Println("		-part2 : ", part2(inputDay), "			//made in ", time.Since(start))
	fmt.Println("--------------------------------------------------------------")
}
