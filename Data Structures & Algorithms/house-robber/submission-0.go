func rob(nums []int) int {
    twoHousesBack, oneHouseBack := 0, 0
    for _, v := range nums {
        tmp := max(twoHousesBack+v, oneHouseBack)
		twoHousesBack = oneHouseBack
		oneHouseBack = tmp
    }

    return oneHouseBack
}
