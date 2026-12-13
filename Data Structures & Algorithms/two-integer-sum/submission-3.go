func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)
    

	for idx := range nums{
		diff := target - nums[idx]
		v, exists := seen[diff]
		if !exists{
			seen[nums[idx]]=idx
		}else{
			return []int{v,idx}
		}
	}
	return []int{}
}
