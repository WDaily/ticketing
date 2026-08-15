package util

import(
	"strconv"
)
func ToInteger(text string) (uint64, error) {
	integer, err := strconv.ParseUint(text,0,0)
	if err != nil{
		return integer, err
	}
	return integer, nil
}
