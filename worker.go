package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type Result map[string]int


func worker(id int,lines <-chan string,result chan<- Result,wg *sync.WaitGroup){
	defer wg.Done()
	for line:=range lines{
		localCount:=make(map[string]int)
		words:=strings.Fields(line)

		for _, word:=range words{
			word=cleanWord(word)

			if word!=""{
				localCount[word]++
			}
		}
		result<-localCount
	}
}

func cleanWord(word string) string{
	word=strings.ToLower(word)
	return word
}


func main2(){
	file,err:=os.Open("peter.txt")
	if err!=nil{
		panic(err)
	}
	defer file.Close()

	const workerCount=5
	lines:=make(chan string,100)
	results:=make(chan Result,100)

	var wg sync.WaitGroup
	for i:=1;i<=workerCount;i++{
		wg.Add(1)
		go worker(i,lines,results,&wg)
	}

	go func(){
        scanner:=bufio.NewScanner(file)

		for scanner.Scan(){
			lines<-scanner.Text()
		}

		close(lines)

		if err:=scanner.Err(); err!=nil{
			fmt.Println("Scanner error:",err)
		}
	}()
     

	go func(){
		wg.Wait()
		close(results)
	}()

	finalCount:=make(map[string]int)
	for result:=range results{
		for word,count:=range result{
			finalCount[word]+=count
		}
	}
	for word,count:=range finalCount{
		fmt.Println(word,":",count)
	}





}