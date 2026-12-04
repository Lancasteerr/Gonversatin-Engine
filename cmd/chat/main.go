package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"gonversatin/internal/qwen"
	"gonversatin/internal/runtime"
	"gonversatin/internal/tools"
	"gonversatin/internal/workingcontext"
)

const systemPrompt = "你是一个对话助手。工具回执中的执行未确认表示结果未知。"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 将终端的参数和输出留在 CLI，不让 Runtime 依赖终端。
func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("chat", flag.ContinueOnError)
	flags.SetOutput(stderr)
	prompt := flags.String("prompt", "", "本轮用户提示词")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || strings.TrimSpace(*prompt) == "" {
		return errors.New("请用 --prompt 提供一条提示词")
	}
	modelName := os.Getenv("QWEN_MODEL")
	if modelName == "" {
		modelName = "qwen4-max"
	}
	model, err := qwen.New(os.Getenv("QWEN_BASE_URL"), os.Getenv("DASHSCOPE_API_KEY"), modelName)
	if err != nil {
		return err
	}
	agent := runtime.Runtime{
		Model: model, Tools: tools.NewRegistry(),
		Context: workingcontext.Manager{
			Store: workingcontext.MemoryStore{}, SystemPrompt: systemPrompt, MaxOutputTokens: 2048,
		},
		RunTimeout: 2 * time.Minute, ToolTimeout: 15 * time.Second, MaxSteps: 8,
	}
	answer, err := agent.Run(ctx, 1, *prompt)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, answer)
	return err
}
