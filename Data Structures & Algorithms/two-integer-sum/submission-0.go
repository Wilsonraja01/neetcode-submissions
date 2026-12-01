func twoSum(nums []int, target int) []int {
    seen:= make(map[int]int, len(nums))

	for i,num:= range nums{
		val:= target-num
		if a,exists:= seen[val];exists{
			return []int{a,i}
		}
		seen[num]=i
	}
	return nil
}
