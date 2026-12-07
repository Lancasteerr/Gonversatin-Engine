package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/postgres"
	"gonversatin/internal/settings"
)

// 此入口只维护计划状态，定时调度和对话原始历史各走独立路径。
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("plan", flag.ContinueOnError)
	id := flags.Int64("conversation", 0, "会话 ID")
	key := flags.String("key", "", "会话内的计划标识")
	text := flags.String("text", "", "计划正文")
	status := flags.String("status", "active", "可选 active、completed、cancelled")
	expires := flags.String("expires", "", "RFC3339 格式的到期时间")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	deadline, err := time.Parse(time.RFC3339, *expires)
	if flags.NArg() != 0 || *id <= 0 || *key == "" || *text == "" || err != nil ||
		(*status != "active" && *status != "completed" && *status != "cancelled") {
		return errors.New("需要有效的会话 ID、计划标识、正文、状态和 RFC3339 到期时间")
	}
	lookup, err := settings.Read(".env", os.LookupEnv)
	if err != nil {
		return err
	}
	dsn, _ := lookup("DATABASE_URL")
	store, err := postgres.New(dsn)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return store.SavePlan(ctx, *id, conversation.Plan{Key: *key, Text: *text, ExpiresAt: deadline}, *status)
}
