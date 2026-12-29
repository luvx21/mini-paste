// 缓存测试：验证 LRU 淘汰与清空行为。
package app

import "testing"

func TestLRUEvictsAndClears(t *testing.T) {
	c := newLRU[string, int](2)
	c.Add("a", 1)
	c.Add("b", 2)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a should exist")
	}
	c.Add("c", 3) // b 是最久未使用的，应被淘汰
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("a should stay: %v %v", v, ok)
	}
	c.Clear()
	if _, ok := c.Get("a"); ok {
		t.Fatal("cache should be empty after clear")
	}
}
