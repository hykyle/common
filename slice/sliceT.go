package slice

// Comparable 是一个类型约束，表示支持相等比较（==）的类型
type Comparable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64 | ~string
}

// TSlice 泛型切片类型
type TSlice[T Comparable] []T

// Len 长度
func (ts TSlice[T]) Len() int {
	return len(ts)
}

// Empty 空判断
func (ts TSlice[T]) Empty() bool {
	if ts == nil {
		return true
	}
	return len(ts) == 0
}

// NotEmpty 非空判断
func (ts TSlice[T]) NotEmpty() bool {
	if ts == nil {
		return false
	}
	return len(ts) > 0
}

// Append 增加元素
func (ts TSlice[T]) Append(i T) TSlice[T] {
	return append(ts, i)
}

// Find 查找元素
func (ts TSlice[T]) Find(i T) (int, bool) {
	for idx, v := range ts {
		if v == i {
			return idx, true
		}
	}
	return 0, false
}

// Has 判断是否存在元素
func (ts TSlice[T]) Has(i T) bool {
	for _, v := range ts {
		if v == i {
			return true
		}
	}
	return false
}

// Delete 删除元素(原数据会乱序)
func (ts TSlice[T]) Delete(i T) (TSlice[T], bool) {
	idx, ok := ts.Find(i)
	if !ok {
		return ts, ok
	}

	l := len(ts)
	ts[idx], ts[l-1] = ts[l-1], ts[idx] // 将要删除的元素与末尾元素调换
	ts = ts[:l-1]                       // 剔除末尾元素

	return ts, true
}
