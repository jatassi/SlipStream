package grabs

var afterFailure = map[int]int{}

func ruleOf(code int) int { return afterFailure[code] }

func failed(code int) int { return afterFailure[code] }
