package sharding

import "hash/fnv"

type String interface {
	String() string
}

func str2uint64(data string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(data))
	return h.Sum64()
}

func node(key any, total int) int {
	if total <= 0 {
		return 0
	}

	switch tmp := key.(type) {
	case string:
		return int(str2uint64(tmp) % uint64(total))
	case int:
		return nodeInt64(int64(tmp), total)
	case int8:
		return nodeInt64(int64(tmp), total)
	case int16:
		return nodeInt64(int64(tmp), total)
	case int32:
		return nodeInt64(int64(tmp), total)
	case int64:
		return nodeInt64(tmp, total)
	case uint:
		return int(uint64(tmp) % uint64(total))
	case uint8:
		return int(uint64(tmp) % uint64(total))
	case uint16:
		return int(uint64(tmp) % uint64(total))
	case uint32:
		return int(uint64(tmp) % uint64(total))
	case uint64:
		return int(tmp % uint64(total))
	}

	if tmp, ok := key.(String); ok {
		return int(str2uint64(tmp.String()) % uint64(total))
	}

	return 0
}

func nodeInt64(v int64, total int) int {
	if total <= 0 {
		return 0
	}
	r := v % int64(total)
	if r < 0 {
		r += int64(total)
	}
	return int(r)
}
