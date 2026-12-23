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

	"gonversatin/internal/chat"
	"gonversatin/internal/workingcontext"
)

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
	app, err := chat.New(".env", os.LookupEnv)
	if err != nil {
		return err
	}
	agent := app.Agent
	if err := agent.Limits.CheckPrompt(*prompt); err != nil {
		return err
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	id, err := app.Store.ResolveConversation(lookupCtx, conversationID)
	cancel()
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stderr, "会话 ID %d\n", id); err != nil {
		return err
	}
	agent.Context.Observe = func(m workingcontext.Observation) {
		fmt.Fprintf(stderr, "上下文 raw_runs=%d raw_tokens=%d summary_tokens=%d gaps=%d skipped_candidates=%d reusable_provisional=%d temporary_attempted=%t temporary_failed=%t temporary_ms=%d over_budget=%t\n",
			m.RawRuns, m.RawTokens, m.SummaryTokens, m.ShortTermGaps, m.SkippedGaps, m.ReusableProvisional,
			m.TemporaryAttempted, m.TemporaryFailed, m.TemporaryDuration.Milliseconds(), m.OverBudget)
	}
	agent.CaptureFailed = func() { fmt.Fprintln(stderr, "记忆采集异常，已跳过本轮记忆") }
	start := time.Now()
	answer, err := agent.RunChat(ctx, id, *prompt)

	fmt.Fprintf(stderr, "聊天 run_ms=%d success=%t\n", time.Since(start).Milliseconds(), err == nil)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, answer)
	return err
}
