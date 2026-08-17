package btree

type Node struct { Keys []string }

func Split(n Node) (left, right Node, pivot string) {
	if len(n.Keys) < 2 { return n, Node{}, "" }
	mid := (len(n.Keys) + 1) / 2
	left = Node{Keys: append([]string(nil), n.Keys[:mid]...)}
	right = Node{Keys: append([]string(nil), n.Keys[mid:]...)}
	pivot = n.Keys[mid-1]
	return left, right, pivot
}

func AllKeys(left, right Node) []string {
	return append(append([]string(nil), left.Keys...), right.Keys...)
}
