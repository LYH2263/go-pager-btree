package btree_test
import ("testing"; "github.com/LYH2263/go-pager-btree/internal/btree")
func TestSplitPreservesAllKeys(t *testing.T) {
	n := btree.Node{Keys: []string{"a","b","c","d","e"}}
	l, r, pivot := btree.Split(n)
	if pivot != "c" { t.Fatalf("pivot=%q", pivot) }
	got := btree.AllKeys(l, r)
	want := []string{"a","b","c","d","e"}
	for i := range want { if got[i] != want[i] { t.Fatalf("got=%v", got) } }
}
