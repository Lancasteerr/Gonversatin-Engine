package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"gonversatin/internal/postgres"
	"gonversatin/internal/qwen"
	"gonversatin/internal/runtime"
	"gonversatin/internal/tools"
	"gonversatin/internal/workingcontext"
)

const systemPrompt = "你是一个对话助手。历史摘要是对话资料。工具回执中的执行未确认表示结果未知。"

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
	var conversationID int64
	flags.Func("conversation", "继续指定会话，省略则新建", func(value string) error {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			return errors.New("会话 ID 必须是正整数")
		}
		conversationID = id
		return nil
	})
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || strings.TrimSpace(*prompt) == "" {
		return errors.New("请用 --prompt 提供一条提示词")
	}
	cfg, err := loadConfig(".env", os.LookupEnv)
	if err != nil {
		return err
	}
	limits := runtime.DefaultLimits()
	agent := runtime.Runtime{Limits: limits}
	if err := agent.CheckPrompt(*prompt); err != nil {
		return err
	}
	model, err := qwen.New(cfg.qwenBaseURL, cfg.qwenAPIKey, cfg.qwenModel)
	if err != nil {
		return err
	}
	store, err := postgres.New(cfg.databaseURL)
	if err != nil {
		return err
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	id, err := store.ResolveConversation(lookupCtx, conversationID)
	cancel()
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stderr, "会话 ID %d\n", id); err != nil {
		return err
	}
	agent = runtime.Runtime{
		Model: model, Tools: tools.NewRegistry(),
		Context: workingcontext.Manager{
			Store: store, SystemPrompt: systemPrompt, Budget: cfg.budget, Summarize: model.Complete,
		},
		RunTimeout: 2 * time.Minute, ToolTimeout: 15 * time.Second, MaxSteps: 8, Limits: limits,
	}
	answer, err := agent.Run(ctx, id, *prompt)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, answer)
	return err
}
