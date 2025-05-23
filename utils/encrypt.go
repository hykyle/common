package utils

import "math"

// EncBytes 加密字符串如果含有中文建议转成bytes再加密
//调用一次进行加密, 再调用一次进行解密
//用于加密websocket协议, key必须是英文数字组合, 可以使用pkurl里的nostr
func EncBytes(input []byte, key string) []byte {
	output := make([]byte, 0, len(input))
	keyRune := fusion([]rune(key), []rune("e[9c/e4a+i.j-39q"))
	for i := 0; i < len(input); i++ {
		charCode := input[i] ^ byte(keyRune[i%len(keyRune)])
		output = append(output, byte(charCode))
	}
	return output
}

// 融合
func fusion(key, salt []rune) []rune {
	lk := len(key)
	ls := len(salt)
	min := int(math.Min(float64(lk), float64(ls)))

	bs := make([]rune, 0, lk+ls)
	for i := 0; i < min; i++ {
		bs = append(bs, key[i], salt[i])
	}

	if lk > int(min) {
		bs = append(bs, key[min:]...)
	}
	if ls > int(min) {
		bs = append(bs, salt[min:]...)
	}
	return bs
}
