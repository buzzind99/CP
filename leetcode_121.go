func maxProfit(prices []int) int {
	best, minPrice := 0, prices[0]
	for _, price := range prices[1:] {
		if price < minPrice {
			minPrice = price
		} else if profit := price - minPrice; profit > best {
			best = profit
		}
	}

	return best
}
