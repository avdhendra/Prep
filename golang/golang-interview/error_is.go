package main

import (
	"errors"
	"fmt"
	"os"
)

var ErrNotFound = errors.New("not Found")

type TempError struct{
	msg string
}

func( e TempError) Error()string{
	return e.msg
}

func do() error{
	return fmt.Errorf("reading caching: %w",ErrNotFound)
}

func do2() error{
	return fmt.Errorf("network : %w",TempError{"temporary glitch"})
}

func main_87(){

	if err:=do(); err!=nil{
		fmt.Println("Is not Found",errors.Is(err,ErrNotFound))
		fmt.Println("Is Os.ErrorNotExist",errors.Is(err,os.ErrNotExist))
	}

	if err:=do2(); err!=nil{
		var te TempError

		if errors.As(err,&te){
			fmt.Println("Got TempError with msg:",te.msg)
		}

	}
}


/*
| Category | Verb                         | Meaning                        |
| -------- | ---------------------------- | ------------------------------ |
| Integers | `%d`, `%b`, `%o`, `%x`, `%X` | Decimal, binary, octal, hex    |
| Floats   | `%f`, `%e`, `%E`, `%.nf`     | Decimal/scientific notation    |
| Strings  | `%s`, `%q`, `%x`             | String, quoted, hex            |
| Structs  | `%v`, `%+v`, `%#v`           | Default, with names, Go syntax |
| Types    | `%T`                         | Type of variable               |
| Pointers | `%p`                         | Memory address                 |
| Booleans | `%t`                         | true/false                     |
| Errors   | `%v`, `%w`                   | Print, wrap                    |


*/