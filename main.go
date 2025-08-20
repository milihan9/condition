package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/milihan9/lihan/script"
)

func main() {
	// 定义命令行参数用于指定日志文件路径
	logFilePath := flag.String("logfile", "app.log", "Path to the log file")
	flag.Parse()

	// 打开或创建日志文件
	logFile, err := os.OpenFile(*logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		fmt.Printf("Error opening or creating log file: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()

	// 设置日志输出到文件
	log.SetOutput(logFile)

	// 示例日志记录
	log.Println("This is an informational message")
	log.Println("Another log entry")
	nodeName := flag.String("nodename", "", "Name of the node to check conditions")
	flag.Parse()

	if *nodeName == "" {
		fmt.Println("Node name is required")
		os.Exit(1)
	}

	if err := script.CheckCondition(*nodeName); err != nil {
		fmt.Printf("Error checking condition: %v\n", err)
		os.Exit(1)
	}
}
