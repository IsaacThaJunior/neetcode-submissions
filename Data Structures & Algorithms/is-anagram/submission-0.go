func isAnagram(s string, t string) bool {
    if len(s) != len(t){
        return false
    }
    countS, countT := make(map[rune]int), make(map[rune]int)

    for i, ch := range s{
        countS[ch]++
        countT[rune(t[i])]++
    }

    for a, b := range countS {
        if countT[a] != b {
            return false
        }
    }
    return true
}
