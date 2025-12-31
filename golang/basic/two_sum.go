package main

func twoSum(nums []int,target int)[]int{
	seen:=make(map[int]int)

	for i,num:=range nums{
		diff:=target-num

		if idx,found:=seen[diff];found{
			return []int{idx,i}
		}
		seen[num]=i
	}
	return nil
}