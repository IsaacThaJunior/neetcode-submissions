func groupAnagrams(strs []string) [][]string {
    hashMap := make(map[[26]int][]string)

    for _, str := range strs {
        var intArr [26]int
         for _, c := range str {
            intArr[c-'a']++
        }
        hashMap[intArr] = append(hashMap[intArr], str)
    }

      var result [][]string
    for _, group := range hashMap {
        result = append(result, group)
    }
    return result

}
