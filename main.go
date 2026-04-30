package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"config_analyzer/internal/analyzer"
	"config_analyzer/internal/model"
	"config_analyzer/internal/recursive"
	"config_analyzer/internal/server"
)

func main() {
	silent := flag.Bool("s", false, "Silent mode")
	readStdin := flag.Bool("stdin", false, "Чтение конфига из stdin")
	httpMode := flag.Bool("server", false, "Запустить как HTTP server")
	grpcMode := flag.Bool("grpc", false, "Запустить ка  gRPC server")
	dirMode := flag.Bool("dir", false, "Рекурсивно проверять директории с конфигами")
	httpAddr := flag.String("http-addr", ":8080", "порт HTTP сервера")
	grpcAddr := flag.String("grpc-addr", ":50051", "порт gRPC сервера")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Использование: config-analyzer [flags] [path]\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *httpMode && *grpcMode {
		fmt.Fprintln(os.Stderr, "Нельзя запустить HTTP и gRPC серверы одновременно")
		os.Exit(1)
	}

	if *httpMode {
		if err := server.StartHTTPServer(*httpAddr); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка при запустке HTTP сервера: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *grpcMode {
		if err := server.StartGRPCServer(*grpcAddr); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка при запустке gRPC сервера: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *readStdin {
		runStdin(*silent)
		return
	}

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	path := flag.Arg(0)

	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		os.Exit(1)
	}

	if info.IsDir() || *dirMode {
		runDir(path, *silent)
	} else {
		runFile(path, *silent)
	}
}

func runFile(path string, silent bool) {
	a := analyzer.New()
	a.SetConfigPath(path)
	problems, err := a.AnalyzeFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		os.Exit(1)
	}

	outputJSON(problems)

	if !silent && len(problems) > 0 {
		os.Exit(1)
	}
}

func runStdin(silent bool) {
	a := analyzer.New()
	problems, err := a.AnalyzeReader(os.Stdin, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		os.Exit(1)
	}

	outputJSON(problems)

	if !silent && len(problems) > 0 {
		os.Exit(1)
	}
}

func runDir(path string, silent bool) {
	results, err := recursive.AnalyzeDir(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		os.Exit(1)
	}

	recursive.PrintResults(results)

	hasProblems := false
	for _, r := range results {
		if len(r.Problems) > 0 || r.Error != "" {
			hasProblems = true
			break
		}
	}

	if !silent && hasProblems {
		os.Exit(1)
	}
}

func outputJSON(problems []model.Problem) {
	if problems == nil {
		problems = []model.Problem{}
	}

	output, err := json.MarshalIndent(map[string]interface{}{
		"problems": problems,
		"count":    len(problems),
	}, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка json.Marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(output))
}
