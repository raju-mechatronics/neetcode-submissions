
/*
3 2 1 -1
1 2 3 -1
1 2 3 -1

*/

func firstMissingPositive(nums []int) int {
	l := len(nums)


	for i:= 0; i<l; {
		if nums[i] < l && nums[i] > 0 && nums[i] != nums[nums[i]-1]  {
			nums[nums[i]-1], nums[i] = nums[i], nums[nums[i]-1] 
		} else {
			i++
		}
	}
	

	for i, n := range nums {
		if n != i+1 {
			return i+1
		}
	}

	return l+1

}
