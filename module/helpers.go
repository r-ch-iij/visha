package module

import "strconv"

func u64toa(n uint) string {
	return strconv.FormatUint(uint64(n), 10)
}
