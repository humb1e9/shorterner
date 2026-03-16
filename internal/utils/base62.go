package utils

import "strings"

func EncodeBase62(num uint64) string {
	const chars = "s9LQZ2omCyGxrKN8OXd4IWEh6nTbz1wFPq0JaSjDHkv5eRB3MgYpl7AiucUftV"
	const fixedLen = 6

	const prime uint64 = 982451653
	const xorSalt uint64 = 0x7A3F9B2E1D4C8F60

	if num == 0 {
		return strings.Repeat("0", fixedLen)
	}

	result := ""
	for num > 0 {
		result = string(chars[num%62]) + result
		num /= 62
	}

	if len(result) < fixedLen {
		result = strings.Repeat("0", fixedLen-len(result)) + result
	}

	return result
}
