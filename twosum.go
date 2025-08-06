package main

func twoSum(nums []int, target int) []int{
	m:= make(map[int]int)
	
	for i, value := range nums {
		x := target - value

		found, ok := m[x]
		if ok {
			result := []int {found, i}
			return result
		}
		m[value] = i;
	}

	return nil;
}