package sdkclient

import (
	"errors"
	"strconv"
	"strings"
)

var ErrInvalidVersion = errors.New("sdkclient: version must look like 1.2.3 or 1.2.3-beta.1")

func ParseVersion(s string) (Version, error) {
	core, pre, hasPre := strings.Cut(s, "-")
	if hasPre && pre == "" {
		return Version{}, ErrInvalidVersion
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, ErrInvalidVersion
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p != strconv.Itoa(n) {
			return Version{}, ErrInvalidVersion
		}
		nums[i] = n
	}
	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2], PreRelease: pre}, nil
}
