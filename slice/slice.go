package slice

// 简单封装基本数据类型slice的常规操作，减少重复编码量
// 接受体使用值对象，保持与go原生slice语法一致

// Int8Slice int8类型切片
type Int8Slice []int8

// Len 长度
func (is Int8Slice) Len() int {
	return len(is)
}

// Empty 空判断
func (is Int8Slice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is Int8Slice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is Int8Slice) Append(i int8) Int8Slice {
	return append(is, i)
}

// Find 查找元素
func (is Int8Slice) Find(i int8) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is Int8Slice) Delete(i int8) (Int8Slice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// IntSlice int类型切片
type IntSlice []int

// Len 长度
func (is IntSlice) Len() int {
	return len(is)
}

// Empty 空判断
func (is IntSlice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is IntSlice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is IntSlice) Append(i int) IntSlice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is IntSlice) Find(i int) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is IntSlice) Delete(i int) (IntSlice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// Int32Slice int32类型切片
type Int32Slice []int32

// Len 长度
func (is Int32Slice) Len() int {
	return len(is)
}

// Empty 空判断
func (is Int32Slice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is Int32Slice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is Int32Slice) Append(i int32) Int32Slice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is Int32Slice) Find(i int32) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is Int32Slice) Delete(i int32) (Int32Slice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// Int64Slice int64类型切片
type Int64Slice []int64

// Len 长度
func (is Int64Slice) Len() int {
	return len(is)
}

// Empty 空判断
func (is Int64Slice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is Int64Slice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is Int64Slice) Append(i int64) Int64Slice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is Int64Slice) Find(i int64) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is Int64Slice) Delete(i int64) (Int64Slice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// Float32Slice float32类型切片
type Float32Slice []float32

// Len 长度
func (is Float32Slice) Len() int {
	return len(is)
}

// Empty 空判断
func (is Float32Slice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is Float32Slice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is Float32Slice) Append(i float32) Float32Slice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is Float32Slice) Find(i float32) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is Float32Slice) Delete(i float32) (Float32Slice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// Float64Slice float64类型切片
type Float64Slice []float64

// Len 长度
func (is Float64Slice) Len() int {
	return len(is)
}

// Empty 空判断
func (is Float64Slice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is Float64Slice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is Float64Slice) Append(i float64) Float64Slice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is Float64Slice) Find(i float64) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is Float64Slice) Delete(i float64) (Float64Slice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}

// StringSlice string类型切片
type StringSlice []string

// Len 长度
func (is StringSlice) Len() int {
	return len(is)
}

// Empty 空判断
func (is StringSlice) Empty() bool {
	if is == nil {
		return true
	}

	return len(is) == 0
}

// NotEmpty 非空判断
func (is StringSlice) NotEmpty() bool {
	if is == nil {
		return false
	}

	return len(is) > 0
}

// Append 增加元素
func (is StringSlice) Append(i string) StringSlice {
	is = append(is, i)
	return is
}

// Find 查找元素
func (is StringSlice) Find(i string) (int, bool) {
	for idx, v := range is {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Delete 删除元素(原数据会乱序)
func (is StringSlice) Delete(i string) (StringSlice, bool) {
	idx, ok := is.Find(i)
	if !ok {
		return is, ok
	}

	l := len(is)
	is[idx], is[l-1] = is[l-1], is[idx] // 将要删除的元素与末尾元素调换
	is = is[:l-1]                       // 剔除末尾元素

	return is, true
}
