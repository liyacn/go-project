### 安装cobra
gopath下执行
```bash
go install github.com/spf13/cobra-cli@latest
```

### 创建子命令
go-project/task$ 目录下执行
```bash
cobra-cli add [cmd] 
```

### 运行示例
go-project/task$ 目录下执行
```bash
go run . cronjob #定时任务
go run . example #示例任务
```
