package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// FileServer 表示HTTP文件服务器实例
type FileServer struct {
	server  *http.Server
	dir     string
	ip      string
	port    string
	running bool
	mutex   sync.Mutex
}

// NewFileServer 创建一个新的文件服务器实例
func NewFileServer() *FileServer {
	return &FileServer{
		running: false,
	}
}

// Start 启动HTTP文件服务器
func (fs *FileServer) Start(dir, ip, port string) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	// 检查服务器是否已经在运行
	if fs.running {
		return fmt.Errorf("服务器已经在运行")
	}

	// 验证目录是否存在且可读
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在: %s", dir)
	}

	// 检查端口是否被占用
	addr := fmt.Sprintf("%s:%s", ip, port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("端口 %s 已被占用: %v", port, err)
	}
	// 立即关闭监听器，因为真正的服务器会在goroutine中启动
	listener.Close()

	// 设置服务器配置
	fs.dir = dir
	fs.ip = ip
	fs.port = port

	// 创建自定义文件服务器处理器
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 添加panic恢复机制
		defer func() {
			if r := recover(); r != nil {
				log.Printf("服务器panic已恢复: %v", r)
				http.Error(w, "内部服务器错误", http.StatusInternalServerError)
			}
		}()
		log.Printf("%s %s", r.Method, r.URL.Path)

		// 获取请求的文件路径
		path := r.URL.Path
		// 使用filepath.Join安全拼接路径，避免路径分隔符问题
		filePath := filepath.Join(dir, path)

		// 检查请求的是文件还是目录
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "服务器内部错误", http.StatusInternalServerError)
			return
		}

		// 如果是文件，直接提供下载
		if !fileInfo.IsDir() {
			http.ServeFile(w, r, filePath)
			return
		}

		// 如果是目录，生成美观的目录列表
		dirEntries, err := os.ReadDir(filePath)
		if err != nil {
			http.Error(w, "无法读取目录", http.StatusInternalServerError)
			return
		}

		// 生成HTML响应
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fs.generateDirectoryListing(w, path, dirEntries)
	})

	// 创建HTTP服务器
	addr = fmt.Sprintf("%s:%s", ip, port)
	fs.server = &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	// 在goroutine中启动服务器
	go func() {
		log.Printf("文件服务器启动在 %s，服务目录: %s", addr, dir)
		if err = fs.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("服务器错误: %v", err)
			fs.mutex.Lock()
			fs.running = false
			fs.mutex.Unlock()
		}
	}()

	fs.running = true
	return nil
}

// Stop 停止HTTP文件服务器
func (fs *FileServer) Stop() error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	// 检查服务器是否在运行
	if !fs.running || fs.server == nil {
		return fmt.Errorf("服务器未运行")
	}

	// 关闭服务器
	err := fs.server.Close()
	if err == nil {
		fs.running = false
		log.Println("服务器已停止")
	}

	return err
}

// IsRunning 检查服务器是否在运行
func (fs *FileServer) IsRunning() bool {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()
	return fs.running
}

// GetAddress 获取服务器地址
func (fs *FileServer) GetAddress() string {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()
	return fmt.Sprintf("%s:%s", fs.ip, fs.port)
}

// GetDir 获取服务目录
func (fs *FileServer) GetDir() string {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()
	return fs.dir
}

// generateDirectoryListing 生成美观的目录列表HTML页面
func (fs *FileServer) generateDirectoryListing(w http.ResponseWriter, path string, entries []os.DirEntry) {
	// 写入HTML头部
	w.Write([]byte(`
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>文件服务器 - ` + path + `</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
            color: #333;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background-color: #3498db;
            color: white;
            padding: 20px;
            border-radius: 8px 8px 0 0;
            margin-bottom: 20px;
        }
        .header h1 {
            margin: 0;
            font-size: 28px;
        }
        .header p {
            margin: 10px 0 0 0;
            font-size: 14px;
            opacity: 0.9;
        }
        .breadcrumb {
            background-color: #fff;
            padding: 10px 20px;
            border-radius: 8px;
            margin-bottom: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .breadcrumb a {
            color: #3498db;
            text-decoration: none;
        }
        .breadcrumb a:hover {
            text-decoration: underline;
        }
        .breadcrumb span {
            color: #777;
            margin: 0 5px;
        }
        .file-list {
            background-color: white;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .file-list-header {
            display: grid;
            grid-template-columns: 1fr 150px;
            background-color: #f8f9fa;
            padding: 15px 20px;
            font-weight: bold;
            border-bottom: 2px solid #e9ecef;
        }
        .file-item {
            display: grid;
            grid-template-columns: 1fr 150px;
            padding: 15px 20px;
            border-bottom: 1px solid #eee;
            transition: background-color 0.2s;
        }
        .file-item:hover {
            background-color: #f8f9fa;
        }
        .file-item:last-child {
            border-bottom: none;
        }
        .file-icon {
            width: 24px;
            height: 24px;
            margin-right: 10px;
            vertical-align: middle;
        }
        .file-name {
            display: flex;
            align-items: center;
            color: #3498db;
            text-decoration: none;
            font-weight: 500;
        }
        .file-name:hover {
            text-decoration: underline;
        }
        .file-name.directory {
            color: #e67e22;
        }
        .file-size {
            color: #777;
            text-align: right;
        }
        .footer {
            margin-top: 30px;
            text-align: center;
            color: #777;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>HTTP文件服务器</h1>
            <p>共享目录: ` + fs.dir + `</p>
        </div>

        <div class="breadcrumb">
            <a href="/">根目录</a>`))

	// 生成面包屑导航
	parts := []string{}
	currentPath := "/"
	for _, part := range splitPath(path) {
		if part != "" {
			parts = append(parts, part)
			currentPath += part + "/"
			w.Write([]byte(`<span>/</span><a href="` + currentPath + `">` + part + `</a>`))
		}
	}

	// 写入目录列表
	w.Write([]byte(`
        </div>

        <div class="file-list">
            <div class="file-list-header">
                <div>名称</div>
                <div>大小</div>
            </div>`))

	// 如果不是根目录，添加返回上级目录的链接
	if path != "/" {
		parentPath := "/"
		if len(parts) > 0 {
			parentParts := parts[:len(parts)-1]
			parentPath = "/"
			for _, part := range parentParts {
				parentPath += part + "/"
			}
		}
		w.Write([]byte(`
            <div class="file-item">
                <div>
                    <a href="` + parentPath + `" class="file-name directory">
                        <svg class="file-icon" viewBox="0 0 24 24" fill="currentColor">
                            <path d="M10,4H4C2.89,4,2,4.9,2,6v12c0,1.1,0.89,2,2,2h16c1.1,0,2-0.9,2-2V8C22,6.89,21.1,6,20,6h-8L10,4z"/>
                        </svg>
                        ..
                    </a>
                </div>
                <div class="file-size">-</div>
            </div>`))
	}

	// 生成文件和目录列表
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		entryPath := path
		if entryPath != "/" {
			entryPath += "/"
		}
		entryPath += entry.Name()

		// 文件大小
		fileSize := "-"
		if !entry.IsDir() {
			fileSize = formatFileSize(info.Size())
		}

		// 图标和样式类
		iconClass := "file-icon"
		linkClass := "file-name"
		if entry.IsDir() {
			linkClass += " directory"
			entryPath += "/"
		}

		w.Write([]byte(`
            <div class="file-item">
                <div>
                    <a href="` + entryPath + `" class="` + linkClass + `">
                        <svg class="` + iconClass + `" viewBox="0 0 24 24" fill="currentColor">
                            <path d="`))

		if entry.IsDir() {
			w.Write([]byte(`M10,4H4C2.89,4,2,4.9,2,6v12c0,1.1,0.89,2,2,2h16c1.1,0,2-0.9,2-2V8C22,6.89,21.1,6,20,6h-8L10,4z`))
		} else {
			w.Write([]byte(`M14,2H6C4.9,2,4,2.9,4,4v16c0,1.1,0.9,2,2,2h12c1.1,0,2-0.9,2-2V8L14,2z M16,18H8V16h8V18z M16,14H8V12h8V14z M13,9V3.5L18.5,9H13z`))
		}

		w.Write([]byte(`"/>
                        </svg>
                        ` + entry.Name() + `
                    </a>
                </div>
                <div class="file-size">` + fileSize + `</div>
            </div>`))
	}

	// 写入HTML尾部
	w.Write([]byte(`
        </div>

        <div class="footer">
            <p>HTTP文件服务器 - 通过浏览器轻松访问和下载文件</p>
        </div>
    </div>
</body>
</html>`))
}

// splitPath 分割路径为部分
func splitPath(path string) []string {
	var parts []string
	current := ""
	for _, char := range path {
		if char == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

// formatFileSize 格式化文件大小
func formatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(size)/float64(div), units[exp])
}
