
package numbers

import "strconv"

func HexToDecimal(hex string) (string, error) {
	n, err := strconv.ParseInt(hex, 16, 64)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}


func BinToDecimal(bin string) (string, error) {
	n, err := strconv.ParseInt(bin, 2, 64)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}
