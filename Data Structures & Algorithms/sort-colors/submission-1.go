func sortColors(nums []int) {
	rf, bi := 0, len(nums)-1

	if bi == 0 {
		return
	}

	for i:= 0; i<len(nums); {
		if nums[i] == 0 && i > rf {
			nums[i], nums[rf] = nums[rf], nums[i]
			rf++;
		} else if nums[i] == 2 && i < bi {
			nums[i], nums[bi] = nums[bi], nums[i]
			bi--
		} else {
			i++
		}
	}

	
}
