package utils

func BolNAND(x byte, y byte) byte {
	return ^(x & y) & 1
}

func BolNOR(x byte, y byte) byte {
	// we add '&1', because the '^' operator which can turn 0 into -1,
	// or 1 into -2. (Because golang use signed integers and two complements)
	// So we use '&1' to mask the result and ensure the
	// return value just 0 or 1
	return ^(x | y) & 1
}
