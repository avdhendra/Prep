package main

import (
	"fmt"
	"unsafe"
)



func modify_array(arr [][] int){

	arr[0][0]=20

}




func slice_array() {

	//array of size a
	var arr2 [3]int = [3]int{1, 2, 3}
	fmt.Println("arr",arr2)
	fmt.Println("len",len(arr2))

	//slice

	var arr3 []string=[]string{
		"val1",
		"val2",

	}
	fmt.Println("slice arr",arr3)

	//Acessing Elements

	arr := [3]int{10, 20, 30}
    slice := []int{40, 50, 60}

    fmt.Println(arr[1])   // Output: 20
    fmt.Println(slice[2]) // Output: 60


	//iteration over element

	for i:=0;i<len(arr);i++{
		fmt.Println(arr[i])
	}
	
	for i:=range len(arr){
		fmt.Println(arr[i])
	}

	//range

	for index,value:=range slice{
		fmt.Println(index,value)
	}

	//creating a slice from an array (for both slice and array)

	arr4:=[5] int{1,2,3,4,5}
	slice3:=arr4[1:4] //1 is included and 4 is ignored
	fmt.Println(slice3)

	//appending element (only for slices)

	numbers:=[]int {1,2,3,4}

	numbers=append(numbers,4,5)
	fmt.Println("numbers",numbers)


	//copy data from slice and array

	source:=[]int{1,3,2}
	destination:=make([]int,len(source))

	copy(destination,source)
	fmt.Println(destination) //output: [1,2,3]

	/*
	Summary
Operation	Array	Slice
Indexing	✅ arr[i]	✅ slice[i]
Looping	✅ for / range	✅ for / range
Resizing	❌ Fixed size	✅ append()
Copying	✅ copy()	✅ copy()
Deleting	❌ Not possible	✅ append(slice[:i], slice[i+1:]...)
Reslicing	❌ Not possible	✅ slice[start:end]
	
	*/

	//creating 2d array slice array

	arr2D:=[][]int{
		{1,2,3,4},
		{5,8,9,7},
	}

	modify_array(arr2D)


/*
Difference Between size and len in Golang
In Go, len() is a built-in function used to get the length of arrays, 
slices, strings, maps, and channels. However, Go does not have a direct 
size function like in some other languages. 
Instead, we can use unsafe.Sizeof() to get the size of a variable in memory.
*/

/*
unsafe.Sizeof() – Get Memory Size of a Variable
✅ unsafe.Sizeof() gives the size in bytes of a variable in memory.

It is useful for understanding memory usage.

It does not work on slices (only on individual data types).

*/

var x int64
fmt.Println("Size of int64:", unsafe.Sizeof(x)) // Output: 8 bytes

var arr6 [5]int
fmt.Println("Size of array:", unsafe.Sizeof(arr6)) // Output: 40 bytes (5 * 8 bytes)
}

/*
Difference Between Array and Slice
Feature	                Array	                    Slice
Size	                Fixed at declaration	Dynamic, can grow/shrink
Declaration	            var arr [3]int	        var slice []int
Memory Allocation	    Contiguous block	    Points to an underlying array
Resizing	            Not possible	        Can use append() to grow
Passing to Function	    Passes a copy	        Passes a reference
*/