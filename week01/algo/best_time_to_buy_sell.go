package algo

func BestTimeToTrade(prices []int) int {
	minPrice := prices[0]
	maxPrice := prices[0]
	for i := 1; i < len(prices); i++ {
		if prices[i] > maxPrice {
			maxPrice = prices[i]
		} else if prices[i] < minPrice {
			minPrice = prices[i]
			maxPrice = prices[i]
		}
	}
	return maxPrice - minPrice
}
