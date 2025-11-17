package main

import (
	"log"
	"os"
)

func main() {
	// 配置日志输出
	log.SetOutput(os.Stdout)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("启动HTTP文件服务器")

	// 创建并运行应用程序UI
	ui := NewAppUI()
	ui.Run()

	log.Println("HTTP文件服务器已关闭")
}
