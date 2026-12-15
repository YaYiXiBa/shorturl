package service

import (
	"errors"
	"hash/fnv"
)

func Hash(url string) (uint64, error) {
	h := fnv.New64a()
	_, err := h.Write([]byte(url))
	if err != nil {
		return 0, nil
	}
	return h.Sum64(), nil
}

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = 62
)

var decodeMap [256]int

// Encode 把 uint64 编码成 base62 字符串
func Encode(n uint64) string {
	if n == 0 {
		return string(alphabet[0])
	}
	var buf [11]byte // 62^11 > 2^64，最多 11 位
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = alphabet[n%base]
		n /= base
	}
	return string(buf[i:])
}

// Decode 把 base62 字符串解码成 uint64
func Decode(s string) (uint64, error) {
	var n uint64
	for i := 0; i < len(s); i++ {
		v := decodeMap[s[i]]
		if v < 0 {
			return 0, errors.New("invalid base62 character")
		}
		// 溢出检查
		if n > (^uint64(0)-uint64(v))/base {
			return 0, errors.New("base62 decode overflow")
		}
		n = n*base + uint64(v)
	}
	return n, nil
}
