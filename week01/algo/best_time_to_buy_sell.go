package algo

func BestTimeToTrade(prices []int) int {
	if len(prices) < 2 {
		return 0
	}
	minPrice := prices[0]
	maxPrice := prices[0]
	profit := 0
	for i := 1; i < len(prices); i++ {
		if prices[i] > maxPrice {
			maxPrice = prices[i]
			if (maxPrice - minPrice) > profit {
				profit = maxPrice - minPrice
			}
		} else if prices[i] < minPrice {
			minPrice = prices[i]
			maxPrice = prices[i]
		}
	}
	return profit
}
