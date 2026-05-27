package loader

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-viper/mapstructure/v2"
	"github.com/gocarina/gocsv"
	"github.com/hykyle/common/file"
	"github.com/spf13/viper"
)

// 没有指定配置文件时，按顺序作为优先级，找到第一个存在的并使用
var defaultConfDir = []string{
	filepath.FromSlash("./"),
	filepath.FromSlash("./conf/"),
	filepath.FromSlash("../conf/"),
}

var defaultConfExt = []string{".json", ".yaml", ".yml"}

// FindInConfDir 在默认的配置目录检查文件
func FindInConfDir(filename string) string {
	for _, dcf := range defaultConfDir {
		fpath := filepath.Join(dcf, filename)
		if file.IsFile(fpath) {
			return fpath
		}
	}
	return ""
}

// FirstExistConfDir 在配置目录下检查所有支持的配置格式
func FirstExistConfDir(filename string) string {
	baseName := file.TrimSuffix(filename)
	fext := file.GetFileExt(filename)
	exts := append([]string{fext}, defaultConfExt...)
	for _, ext := range exts {
		fp := FindInConfDir(baseName + ext)
		if fp != "" {
			return fp
		}
	}
	return filename
}

// TagName 注解名
func TagName(tagName string) viper.DecoderConfigOption {
	return func(c *mapstructure.DecoderConfig) {
		c.TagName = tagName
	}
}

// MustLoadCfg 必须加载配置，出错程序退出
func MustLoadCfg(config interface{}, fname string, opts ...viper.DecoderConfigOption) {
	v := viper.New()
	v.SetConfigFile(FirstExistConfDir(fname))
	err := v.ReadInConfig()
	if err != nil {
		msg := fmt.Sprintf("not found %s in %v. err:%v", fname, defaultConfDir, err)
		panic(msg)
	}

	if len(opts) == 0 {
		opts = append(opts, TagName("json"))
	}
	err = v.Unmarshal(config, opts...)
	if err != nil {
		msg := fmt.Sprintf("unmarshal %s in %v. err:%v", fname, defaultConfDir, err)
		panic(msg)
	}
}

// TryLoadCfg 尝试加载配置配置
func TryLoadCfg(config interface{}, fname string, opts ...viper.DecoderConfigOption) error {
	v := viper.New()
	v.SetConfigFile(FirstExistConfDir(fname))
	err := v.ReadInConfig()
	if err != nil {
		return err
	}

	if len(opts) == 0 {
		opts = append(opts, TagName("json"))
	}
	err = v.Unmarshal(config, opts...)
	if err != nil {
		return err
	}
	return nil
}

// MustLoadCSVFile 根据指定路径加载
func MustLoadCSVFile(fname string) [][]string {
	fname = FirstExistConfDir(fname)
	fd, err := os.Open(fname)
	if err != nil {
		panic(err)
	}
	defer fd.Close()

	r := gocsv.LazyCSVReader(fd)
	cfg, err := r.ReadAll()
	if err != nil {
		panic(err)
	}
	return cfg
}

// TryLoadCSVFile 根据指定路径加载
func TryLoadCSVFile(fname string) ([][]string, error) {
	fname = FirstExistConfDir(fname)
	fd, err := os.Open(fname)
	if err != nil {
		return nil, err
	}

	defer fd.Close()
	r := gocsv.LazyCSVReader(fd)
	cfg, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// WriteToFile 覆盖写内容到文件
func WriteToFile(fname string, data []byte) error {
	fname = FirstExistConfDir(fname)
	openFlag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	writer, err := os.OpenFile(fname, openFlag, os.FileMode(0644))
	if err != nil {
		panic(err)
	}

	_, err = writer.Write(data)
	return err
}
