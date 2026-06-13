package tree

import "fmt"

// 前序遍历
// 递归方式
// 非递归方式

func c(i int, a []int) []int {
	if i < 100 {
		a = append(a, i)
		a = c(i+1, a)
	}
	return a
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func preorderTraversal(root *TreeNode) []int {
	result := make([]int, 0)
	result = cal(root, result)
	return result
}

func cal(root *TreeNode, result []int) []int {
	if root != nil {
		result = append(result, root.Val)
		result = cal(root.Left, result)
		result = cal(root.Right, result)
	}
	return result
}

func preOrderTraverseNoRecursive(root *TreeNode) []int {
	result := make([]int, 0)
	if root == nil {
		return result
	}
	stack := []*TreeNode{}
	for root != nil || len(stack) != 0 {
		if root != nil {
			result = append(result, root.Val)
			stack = append(stack, root)
			root = root.Left
		} else {
			root = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			root = root.Right
		}
	}
	return result
}

// 中序遍历
// 递归方式
// 非递归方式

// 后序遍历
// 递归方式
// 非递归方式

// 1. 给你二叉树的根节点 root ，返回该二叉树的层序遍历 [[1], [2,3]]
type Node struct {
	value int
	left  *Node
	right *Node
}

func PrintLevelInfo(node *Node) {
	fmt.Printf("level : 1, value :[%d]", node.value)
	Search(node.left, 2, node.right)
}

func Search(node *Node, level int, nodeRight *Node) {
	if node == nil {
		return
	}
	fmt.Printf("level : %d, value :[%d]", level, node.value)
	if nodeRight != nil {
		Search(nodeRight, level+1, nil)
	} else {
		Search(node.left, level+1, node.right)
	}
}

//2. 给定一个二叉树, 找到该树中两个指定节点的最近公共祖先

type ListNode struct {
	Val  int
	Next *ListNode
}

/**
 *
 * @param head ListNode类
 * @return void
 */
func reorderList(head *ListNode) {
	if head == nil {
		return
	}
	// write code here
	var length int
	var firstHead *ListNode
	firstHead = head
	var nodeSlice []*ListNode
	for firstHead.Next != nil {
		length++
		firstHead = firstHead.Next
	}
	if length == 0 {
		return
	}
	nodeSlice = make([]*ListNode, length)
	fmt.Println(nodeSlice)
	firstHead = head
	for i := 0; i < length/2; i++ {
		nodeSlice[i*2] = firstHead
		firstHead = firstHead.Next
	}
	for i := length / 2; i > 0; i-- {
		nodeSlice[i*2] = firstHead
		firstHead = firstHead.Next
	}

}
