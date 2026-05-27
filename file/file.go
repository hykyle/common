package file

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	gomime "github.com/cubewise-code/go-mime"
)

// DirFiles 读取目录下文件列表
// recursion 是否递归遍历
func DirFiles(modelPath string, recursion ...bool) []string {
	files := []string{}
	if IsFile(modelPath) {
		return append(files, modelPath)
	}

	list, _ := os.ReadDir(modelPath)
	for _, f := range list {
		name := filepath.Join(modelPath, f.Name())
		if !IsDir(name) {
			files = append(files, name)
		} else if len(recursion) > 0 && recursion[0] {
			subFiles := DirFiles(name, recursion...)
			files = append(files, subFiles...)
		}
	}

	return files
}

// IsFile 判断文件是否存在
func IsFile(path string) bool {
	info, err := os.Stat(path)
	if err == nil {
		return !info.IsDir() // 存在且不是目录
	}
	return !os.IsNotExist(err)
}

// IsDir 判断路径是否为目录
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err == nil {
		return info.IsDir()
	}
	return !os.IsNotExist(err)
}

// IsPath 判断路径（文件/目录）是否存在
func IsPath(path string) bool {
	_, err := os.Stat(path)
	// 没有错误 = 存在；不存在错误 = 不存在
	return !os.IsNotExist(err)
}

// MkDir 判断路径是否为目录
func MkDir(path string) error {
	if ok := IsDir(path); ok {
		return nil
	}

	err := os.MkdirAll(path, 0766)
	if err != nil {
		return err
	}
	return nil
}

// GetFileName 获取url中的文件名(获取最后一个斜杠后的字符串)
func GetFileName(fp string) string {
	return filepath.Base(fp)
}

// GetDirName 获取文件目录路径，与GetFileName刚好相反，获取最后一个斜杠前的目录路径
func GetDirName(fp string) string {
	return filepath.Dir(fp)
}

// GetFileExt 获取文件后缀(扩展名),包括“.”
func GetFileExt(fp string) string {
	return filepath.Ext(fp)
}

// GetContentType 根据扩展名获取http中的content_type，配合GetFileExt使用
func GetContentType(ext string) string {
	return gomime.TypeByExtension(ext)
}

// GetSize 获取文件大小,单位：字节
func GetSize(f multipart.File) (int, error) {
	bt, err := io.ReadAll(f)
	return len(bt), err
}

// DeleteFile 删除文件
func DeleteFile(filepath string) error {
	//删除文件
	err := os.RemoveAll(filepath)
	if err != nil {
		return err
	}
	return nil
}

// TrimSuffix 裁剪后缀
func TrimSuffix(fileName string) string {
	return strings.TrimSuffix(fileName, GetFileExt(fileName))
}

// PathMD5 根据文件路径获取文件内容，创建MD5
func PathMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	hash := md5.New()
	_, _ = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), nil
}
