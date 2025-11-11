package util

import (
	"strings"

	"github.com/mozillazg/go-pinyin"
	"golang.org/x/crypto/bcrypt"
)

// 将文本转拼音首字母
func FirstLetterOfPinYin(s string) (str string) {
	r := []rune(s)
	for i := range r {
		if r[i] <= 40869 && r[i] >= 19968 {
			a := pinyin.NewArgs()
			a.Style = pinyin.FirstLetter
			result := pinyin.LazyPinyin(string(r[i]), a)
			str += result[0]
			continue
		}
		str += string(r[i])
	}
	return strings.ToUpper(str)
}

// Password 加密
func Password(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(hash)
}

// ValidPassword 校验密码
func ValidPassword(salt string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(salt), []byte(password))
	return err == nil
}

// 字符串数组去重
func RemoveDuplicates(strs []string) []string {
	seen := make(map[string]bool)
	unique := make([]string, 0)

	for _, str := range strs {
		if !seen[str] {
			seen[str] = true
			unique = append(unique, str)
		}
	}
	return unique
}
