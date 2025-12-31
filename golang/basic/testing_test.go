// to make test file add _test after the file
package main

import (
	"fmt"
	"testing"
)

func TestCalculateValue(t *testing.T){
	fmt.Println("hellow from our test")
}

func TestCalculatedValue(t *testing.T){
	var(
		expected=4
		a=5
		b=5
	)
	have:=calculateValue(a,b)
	if have !=expected{
		t.Errorf("expected %d but have %d",expected,have)
	}
}

//test file 
/*
need go mod
go test ./... test everything

to see more information
go test -v ./...


every time it cached the test

go test ./ -v -run TestCalculateValues -count=1
*/