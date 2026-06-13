package main

import "fmt"

//类型分支
func main() {
	fmt.Println(sqlQuota(12))
	var x interface{} = nil
	var y *int = nil
	interfaceIsNil(x)
	interfaceIsNil(y)
}

func sqlQuota(v interface{}) string {
	switch v := v.(type) {
	case nil:
		return "NULL"
	case int, uint:
		return fmt.Sprintf("%d", v)
	default:
		return ""
	}
}

func interfaceIsNil(x interface{}) {
	if x == nil {
		fmt.Println("empty interface")
		return
	}
	fmt.Println("non-empty interface")
}
