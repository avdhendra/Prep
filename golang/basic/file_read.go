package main

import (
	"bufio"
	"fmt"
	"os"
)

type ReadFileValue struct {
	word string
	val  int
}

func readFile() {
	mp := make(map[string]int)

	file, err := os.Open("A.txt")

	if err!=nil{
		fmt.Println("Error opening file:",err)
	}
	defer file.Close()


	scanner:=bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan(){
		w:=scanner.Text()
		mp[w]++
	}

	if err:=scanner.Err(); err!=nil{
		fmt.Println("Scanner error:",err)
		return
	}

	var res []ReadFileValue

	for k,v:=range mp{
		res=append(res,ReadFileValue{k,v})
	}
}