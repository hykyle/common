package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/rand"
	"net"
	"time"
	"unsafe"

	"github.com/google/uuid"
)

// UUID 生成连接唯一ID (uuid), 使用base64减少长度 （比hex编码减少12字节)
func UUID() string {
	id := uuid.New()
	return Base64URLEncode(id[:])
}

// Base64URLEncode .
func Base64URLEncode(source []byte) string {
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(source)
}

// Base64URLDecode .
func Base64URLDecode(source string) ([]byte, error) {
	return base64.URLEncoding.WithPadding(base64.NoPadding).DecodeString(source)
}

// Encrypt 简单加密
func Encrypt(src []byte, key string) string {
	enc := EncBytes(src, key)
	return Base64URLEncode(enc)
}

// Decrypt 解密解密
func Decrypt(str, key string) ([]byte, error) {
	src, err := Base64URLDecode(str)
	if err != nil {
		return nil, err
	}

	enc := EncBytes([]byte(src), key)
	return enc, nil
}

// GenMAC 生成秘钥
func GenMAC(msg, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(msg))
	return Base64URLEncode(mac.Sum(nil))
}

// CheckMAC 报告 mac 是否是消息的有效 HMAC 标记。
func CheckMAC(msg, key, mac string) bool {
	m := GenMAC(msg, key)
	return m == mac
}

// IsLocalAddress 判断指定ip是否本地地址
func IsLocalAddress(addr string) bool {
	ip, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}

	if ip == "localhost" || ip == "127.0.0.1" {
		return true
	}

	ifAddr, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}

	for _, rawAddr := range ifAddr {
		var ifIP net.IP
		switch addr := rawAddr.(type) {
		case *net.IPAddr:
			ifIP = addr.IP
		case *net.IPNet:
			ifIP = addr.IP
		default:
			continue
		}

		// only care about ipv4
		// TODO: how about ipv6?
		if ifIP.To4() == nil {
			continue
		}

		if ifIP.String() == ip {
			return true
		}
	}

	return false
}

const (
	letterIdxBits = 6                    // 6 bits to represent a letter index
	letterIdxMask = 1<<letterIdxBits - 1 // All 1-bits, as many as letterIdxBits
	letterIdxMax  = 63 / letterIdxBits   // # of letter indices fitting in 63 bits
	letterBytes   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

var src = rand.NewSource(time.Now().UnixNano())

// RandStr 生成随机字符串
func RandStr(n int) string {
	b := make([]byte, n)
	// A src.Int63() generates 63 random bits, enough for letterIdxMax characters!
	for i, cache, remain := n-1, src.Int63(), letterIdxMax; i >= 0; {
		if remain == 0 {
			cache, remain = src.Int63(), letterIdxMax
		}
		if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
			b[i] = letterBytes[idx]
			i--
		}
		cache >>= letterIdxBits
		remain--
	}

	return *(*string)(unsafe.Pointer(&b))
}

// ContainStr 字符串切片包含判断
func ContainStr(sl []string, str string) bool {
	for _, s := range sl {
		if s == str {
			return true
		}
	}
	return false
}

// ContainInt 整型切片包含判断
func ContainInt(sl []int, i int) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// ContainInt32 整型切片包含判断
func ContainInt32(sl []int32, i int32) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// ContainInt64 整型切片包含判断
func ContainInt64(sl []int64, i int64) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// ContainFloat32 浮点数切片包含判断
func ContainFloat32(sl []float32, i float32) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// ContainFloat64 浮点数切片包含判断
func ContainFloat64(sl []float64, i float64) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// ContainInterface 接口切片包含判断
func ContainInterface(sl []interface{}, i interface{}) bool {
	for _, s := range sl {
		if s == i {
			return true
		}
	}
	return false
}

// SafeGo go协程panic保护
func SafeGo(f func()) {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("%s\n", err)
			}
		}()

		f()
	}()
}
