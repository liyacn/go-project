package cmd

import (
	"time"

	"project/model/queue"
	"project/pkg/gnsq"
	"project/pkg/process"
	"project/pkg/worker"
	"project/task/internal/handler"
	"project/task/internal/service"

	"github.com/spf13/cobra"
)

var exampleCmd = &cobra.Command{
	Use:   "example",
	Short: "示例：周期性任务/常驻任务组",
	Run: func(cmd *cobra.Command, args []string) {
		h := handler.New(&cfg.Handler, service.New(service.Redis(&cfg.Service.Redis)))
		task1 := worker.NewIntervalTask(2*time.Minute, h.Example1)
		task2 := worker.NewParallelTask(4, h.Example2)
		task3 := gnsq.NewConsumer(cfg.Service.Nsq.Consumer, queue.ExampleTP, queue.DefaultCH, 4, h.ExampleNSQ)
		process.Notify()
		task1.Stop()
		task2.Stop()
		task3.Stop()
	},
}

func init() {
	rootCmd.AddCommand(exampleCmd)
}
