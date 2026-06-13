package main

import "strings"

type PrefixCount struct {
	prefix string
	count  int
	childs []*PrefixCount
}

func main() {

}

func Judge(infoMap map[string]int, n int) map[string]int {
	root := &PrefixCount{
		childs: make([]*PrefixCount, 0),
	}
	for key, value := range infoMap {
		strList := strings.Split(key, ":")
		InsertChild(root, strList, value)
	}
	result := make(map[string]int)
	Search(root, n, result)
	return result
}

func Search(root *PrefixCount, n int, result map[string]int) {
	if len(root.childs) >= n || len(root.childs) == 0 {
		result[root.prefix] = root.count
		return
	} else {
		for _, child := range root.childs {
			_, ok := result[root.prefix]
			if ok {
				delete(result, root.prefix)
				newKey := root.prefix + child.prefix
				result[newKey] = child.count
			}
			Search(child, n, result)
		}
	}
}

func InsertChild(root *PrefixCount, strList []string, count int) {
	hasChild := false
	var child *PrefixCount
	for _, c := range root.childs {
		if strList[0] == c.prefix {
			hasChild = true
			child = c
		}
	}
	if hasChild {
		child.count += count
		InsertChild(child, strList[1:], count)
	} else {
		root.childs = append(root.childs, &PrefixCount{
			prefix: strList[0],
			count:  count,
			childs: make([]*PrefixCount, 0),
		})
	}

}
