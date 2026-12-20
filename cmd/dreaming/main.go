package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"gonversatin/internal/dreaming"
	"gonversatin/internal/postgres"
	"gonversatin/internal/qwen"
	"gonversatin/internal/settings"
	"gonversatin/internal/shortterm"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 每次扫描一批会话，频率和失败后的重试间隔由外部调度控制。
func run(ctx context.Context, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("dreaming", flag.ContinueOnError)
	flags.SetOutput(stderr)
	job := flags.String("job", "short-term", "作业类型，可选 short-term、snapshot 或 preferences")
	id := flags.Int64("conversation", 0, "只处理指定会话，默认扫描待处理会话")
	limit := flags.Int("limit", 32, "最多处理的会话数")
	batch := flags.Int("batch", 8, "每批最多整理的轮数或共享记忆数")
	once := flags.Bool("once", true, "执行一批后退出")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *id < 0 || *limit <= 0 || *batch <= 0 || !*once || (*job != "short-term" && *job != "preferences" && *job != "snapshot") {
		return errors.New("需要有效的作业类型、会话 ID 和批次上限，Dreaming 每次执行一批")
	}
	lookup, err := settings.Read(".env", os.LookupEnv)
	if err != nil {
		return err
	}
	cfg, err := settings.LoadServices(lookup)
	if err != nil {
		return err
	}
	budget, err := settings.Budget(lookup)
	if err != nil {
		return err
	}
	store, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	model, err := qwen.New(cfg.QwenBaseURL, cfg.QwenAPIKey, cfg.QwenModel)
	if err != nil {
		return err
	}
	if *job == "snapshot" {
		if *id != 0 {
			return errors.New("共享快照不能限定会话")
		}
		location, err := settings.Location(lookup)
		if err != nil {
			return err
		}
		jobCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		dream := dreaming.DreamRun{Store: store, Complete: model.Complete, BatchSize: *batch, MaxSteps: 12, Location: location, InputTokens: budget.ContextWindowTokens - budget.OutputTokens, OutputTokens: budget.OutputTokens}
		changed, err := dream.Run(jobCtx)
		if err == nil && changed {
			fmt.Fprintln(out, "已发布共享快照整理进度")
		}
		return err
	}
	input := budget.ContextWindowTokens - budget.SummaryOutputTokens
	short := dreaming.ShortTerm{
		Store: store, BatchRuns: *batch,
		Summarizer: shortterm.Summarizer{Complete: model.Complete, InputTokens: input, OutputTokens: budget.SummaryOutputTokens, EntryBytes: shortterm.DefaultEntryBytes},
	}
	long := dreaming.Preferences{
		Store: store, Complete: model.Complete, BatchRuns: *batch,
		InputTokens: input, OutputTokens: budget.SummaryOutputTokens,
	}
	process := short.Run
	preferences := *job == "preferences"
	if preferences {
		process = long.Run
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	ids, err := jobConversations(lookupCtx, store, *id, preferences, *limit)
	cancel()
	if err != nil {
		return err
	}
	var failures []error
	for _, conversationID := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		jobCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		changed, err := process(jobCtx, conversationID)
		cancel()
		if err != nil {
			failures = append(failures, fmt.Errorf("会话 %d %s: %w", conversationID, *job, err))
		} else if changed {
			fmt.Fprintf(out, "会话 %d 已发布 %s\n", conversationID, *job)
		}
	}
	return errors.Join(failures...)
}

func jobConversations(ctx context.Context, store *postgres.Store, id int64, preferences bool, limit int) ([]int64, error) {
	if id == 0 {
		return store.PendingConversations(ctx, preferences, limit)
	}
	if _, err := store.ResolveConversation(ctx, id); err != nil {
		return nil, err
	}
	return []int64{id}, nil
}
