package utils

func maxProfit(prices []int) int {

	if len(prices) == 0 {
		return 0
	}

	minimum := prices[0]
	max_profit := 0

	for _, price := range prices {

		minimum = min(price, minimum)
		profit := price - minimum
		max_profit = max(profit, max_profit)

	}

	return max_profit
}
