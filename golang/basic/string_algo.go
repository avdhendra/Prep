package main



func reverseString(s string) string{
	runes:=[]rune(s)
	i,j:=0,len(runes)-1

	for i<j{
		runes[i],runes[j]=runes[j],runes[i]
		i++
		j--
	}
	return string(runes)
}

func isPalindrome(s string) bool{
	runes:=[]rune(s)
	i,j:=0,len(runes)-1
	for i<j{
		if runes[i]!=runes[j]{
			return false
		}
	i++
	j--
	}
	return true
	

}


func RemoveDuplicate(s string) string{
	seen:=make(map[rune]bool)
	result:=make([]rune,0)

	for _,ch:=range s{
		if !seen[ch]{
			seen[ch]=true
			result=append(result,ch)
		}
	}
	return string(result)
}





func string_algo(){
	input:="programming"
	output:=reverseString(input)
	println("Reversed String:",output)
	palindromeInput:="madam"
	isPalin:=isPalindrome(palindromeInput)
	println("Is Palindrome:",isPalin)
	dupInput:="hello world"
	dupOutput:=RemoveDuplicate(dupInput)
	println("String after removing duplicates:",dupOutput)

}




package main

import (
	"fmt"
	"strings"
)

func reverseWord(word string) string {
	runes := []rune(word)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func reverseEachWord(sentence string) string {
	words := strings.Split(sentence, " ")
	for i, word := range words {
		words[i] = reverseWord(word)
	}
	return strings.Join(words, " ")
}

func main() {
	input := "Hello World"
	result := reverseEachWord(input)
	fmt.Println(result)
}
