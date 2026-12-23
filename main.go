package main

import (
	"errors"
	"fmt"
)

type Node struct {
	ID     string
	Active bool
}

func (n Node) Ping() (string, error) {
	if !n.Active {
		return "", errors.New("节点离线")
	}

	return fmt.Sprintf("节点 %s 响应正常", n.ID), nil
}

func main() {
	clusterName := "Mini_cluster"
	fmt.Println("启动集群", clusterName)

	nodes := []Node{
		{ID: "Node-1", Active: true},
		{ID: "Node-2", Active: true},
	}

	for _, node := range nodes {
		msg, err := node.Ping()

		if err != nil {
			fmt.Printf("警告， %s 检查失败：%v\n", node.ID, err)
			continue
		}

		fmt.Println("[成功]", msg)
	}
}
