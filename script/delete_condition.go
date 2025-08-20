package script

import (
	"context"
	"fmt"
	"os"

	"k8s.io/client-go/tools/clientcmd"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog"
)

var kubeClient *kubernetes.Clientset

func initKubeClient() error {
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		return fmt.Errorf("kubeconfig path is empty")
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to build kubeconfig: %v", err)
	}

	kubeClient, err = kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %v", err)
	}
	return nil
}

func CheckCondition(nodeName string) error {
	if kubeClient == nil {
		if err := initKubeClient(); err != nil {
			return fmt.Errorf("failed to initialize kube client: %v", err)
		}
	}
	// 定义自定义的condition类型
	var customNodeConditionTypes v1.NodeConditionType = "AiPodUnhealthy"
	// 获取节点信息
	node, err := getNode(nodeName)
	if err != nil {
		return fmt.Errorf("get node %v fail: %v", nodeName, err)
	}
	//判断该节点上是否存在自定义的condition,如果存在则删除,如果不存在则跳过
	if node.Status.Conditions != nil {
		for _, condition := range node.Status.Conditions {
			if condition.Type == customNodeConditionTypes {
				klog.Infof("delete node condition %v", customNodeConditionTypes)
				err := DeleteNodeCondition(node, customNodeConditionTypes)
				if err != nil {
					return fmt.Errorf("delete node condition %v fail: %v", customNodeConditionTypes, err)
				}
			}
		}
	}
	return nil

}

// 删除节点上已经存在的自定义的condition
func DeleteNodeCondition(node *v1.Node, conditionType v1.NodeConditionType) error {
	var err error
	klog.Infof("try delete node condition:%s", conditionType)
	for i := range node.Status.Conditions {
		if node.Status.Conditions[i].Type == conditionType {
			node.Status.Conditions = append(node.Status.Conditions[:i], node.Status.Conditions[i+1:]...)
			break
		}
	}
	err = UpdateNode(node)
	if err != nil {
		klog.Infof("delete node condition:%s fail", conditionType)
	}
	return err
}

// 定义rc.getNode
func getNode(name string) (*v1.Node, error) {
	node, err := kubeClient.CoreV1().Nodes().Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		klog.Errorf("get node %s failed: %v", name, err)
		return nil, err
	}
	return node, nil
}

func UpdateNode(node *v1.Node) error {
	var err error
	klog.Infof("try update node:%s", node.Name)
	_, err = kubeClient.CoreV1().Nodes().Update(context.TODO(), node, metav1.UpdateOptions{})
	if err != nil {
		klog.Infof("update node:%s fail", node.Name)
	}
	return err
}
