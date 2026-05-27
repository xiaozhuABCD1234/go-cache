package cache

type Cache[K comparable, V Value] interface {
	Get(key K) (value V, ok bool) // 获取值，第二个返回表示是否存在
	Add(key K, value V)           // 添加或更新
	Remove(key K) bool            // 删除指定键，返回是否成功
	Len() int                     // 当前缓存条目数
	Clear()                       // 清空所有条目
}

// Value 使用 Len 方法计算占用字节数
type Value interface {
	Len() int
}
