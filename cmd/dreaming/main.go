package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gonversatin/internal/dreaming"
	"gonversatin/internal/postgres"
	"gonversatin/internal/qwen"
	"gonversatin/internal/settings"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 默认执行一批，显式传入 --once=false 才常驻。
func run(ctx context.Context, args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("dreaming", flag.ContinueOnError)
	flags.SetOutput(stderr)
	job := flags.String("job", "short-term", "作业类型，可选 short-term、snapshot 或 all（仅常驻）")
	id := flags.Int64("conversation", 0, "只处理指定会话，默认扫描待处理会话")
	limit := flags.Int("limit", dreaming.DefaultLimit, "最多处理的会话数")
	batch := flags.Int("batch", dreaming.DefaultBatch, "每批最多整理的轮数或共享记忆数")
	once := flags.Bool("once", true, "执行一批后退出")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *id < 0 || *limit <= 0 || *batch <= 0 {
		return errors.New("需要有效的会话 ID 和批次上限，不接受位置参数")
	}
	if *job != "short-term" && *job != "snapshot" && !(*job == "all" && !*once) {
		return errors.New("作业类型可选 short-term、snapshot 或 all（仅 --once=false）")
	}
	if *job != "short-term" && *id != 0 {
		return errors.New("共享快照不能限定会话")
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
	model, err := qwen.New(cfg.QwenBaseURL, cfg.QwenAPIKey, cfg.QwenModel, cfg.QwenThinking)
	if err != nil {
		return err
	}
	var location *time.Location
	if *job != "short-term" {
		location, err = settings.Location(lookup)
		if err != nil {
			return err
		}
	}
	jobs := dreaming.NewJobs(store, model.Complete, budget, location, *batch)
	jobs.Conversation, jobs.Limit = *id, *limit
	jobs.Logf = log.New(out, "", 0).Printf
	if !*once {
		schedule, err := settings.Dreaming(lookup, *job)
		if err != nil {
			return err
		}
		jobs.Serve(ctx, schedule, log.New(stderr, "", log.LstdFlags).Printf)
		return nil
	}
	if *job == "snapshot" {
		return jobs.RunSnapshot(ctx)
	}
	return jobs.RunShortTerm(ctx)
}
