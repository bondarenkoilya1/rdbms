package main

import (
	shared "beeDB"
	"beeDB/cli"
	"beeDB/relation"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	slogctx "github.com/veqryn/slog-context"
)

/*
Plan:
	1. We do not pass pageNumbers to catalog.ReadRelations() function
	2. Instead we will assign header to each page
	3. In system catalogue page we will mark that its cat
	4. In sysCat page header we specify nextPage creating linked list of sysCat pages
*/

// todo: create shared type for our file like { Database *os.File }

// main is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings
func main() {
	initLogger(false)
	args := os.Args[1:]

	if len(args) == 0 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			shared.UsageError(shared.ErrInvalidArgumentCount)
		}
		fmt.Print(shared.Man)
		return
	case "create-database":
		cli.HandleCreateDB(args[1:])
	case "create-relation":
		if len(args) != 2 || args[1] == "" {
			shared.UsageError(fmt.Errorf("usage: create-relation <path>"))
			return
		}
		r := relation.Relation{
			Name: "fycj",
			Cols: []relation.Column{
				{Name: "Sus", DataType: relation.TypeBool},
				{Name: "bu", DataType: relation.TypeInteger},
				{Name: "text", DataType: relation.TypeText},
			},
		}
		if err := cli.HandleCreateRelation(args[1], r); err != nil {
			slog.Error("create relation failed", "err", err)
			os.Exit(1)
		}
	default:
		shared.UsageError(fmt.Errorf("%w: %q", shared.ErrUnknownCommand, args[0]))
	}
}

func initLogger(production bool) {
	var h slog.Handler

	if production {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		h = tint.NewTextHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.Kitchen,
		})
	}

	slog.SetDefault(slog.New(slogctx.NewHandler(h, nil)))
}

//func write(path, content string) error {
//	file, err := os.OpenFile(
//		path,
//		os.O_WRONLY|os.O_CREATE|os.O_APPEND,
//		0644)
//	if err != nil {
//		return fmt.Errorf("open file: %w", err)
//	}
//	defer file.Close()
//
//	n, err := file.WriteString(content)
//	if err != nil {
//		return fmt.Errorf("write to file: %w", err)
//	}
//
//	if n != len(content) {
//		return io.ErrShortWrite
//	}
//
//	return nil
//}
