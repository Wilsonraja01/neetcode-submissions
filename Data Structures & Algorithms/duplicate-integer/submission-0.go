func hasDuplicate(nums []int) bool {
	if len(nums) <=1{
		return false
	}

	numMap:= make(map[int]struct{}, len(nums))

	for _,num:=range nums{
		if _,exists:= numMap[num]; exists{
			return true
		}
		numMap[num]=struct{}{}
	}
    return false
}
