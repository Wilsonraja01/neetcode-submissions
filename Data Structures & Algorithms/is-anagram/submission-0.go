func isAnagram(s string, t string) bool {
if len(s)!=len(t){
	return false
}

runeMap:=make(map[rune]int, len(s))

for _,a:=range s{
	runeMap[a]++
}

for _,a:=range t{
	runeMap[a]--
	if runeMap[a]<0{
		return false
	}
}

return true

}
