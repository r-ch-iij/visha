package main

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"visha/config"
	"visha/module"
	"visha/repository"
	"visha/routers"
)

// projectRoot resolves the project root directory.
// Priority: VISHA_HOME env → executable's directory (built binary) → cwd (go run).
// All data paths are resolved against this root so the server works
// regardless of the working directory it was started from.
func projectRoot() string {
	if root := os.Getenv("VISHA_HOME"); root != "" {
		return root
	}
	// 1) 実行ファイルの場所から go.mod を探す (bin/ticket-server など)
	if exe, err := os.Executable(); err == nil {
		if root := findGoModRoot(filepath.Dir(exe)); root != "" {
			return root
		}
	}
	// 2) カレントディレクトリから go.mod を探す (go run など)
	if dir, err := os.Getwd(); err == nil {
		if root := findGoModRoot(dir); root != "" {
			return root
		}
		return dir
	}
	return ""
}

func findGoModRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// absPath returns path as-is if absolute, otherwise joined with the project root.
func absPath(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

func main() {
	cfg := config.Load()
	root := projectRoot()
	if root == "" {
		log.Fatal("project root を特定できません (VISHA_HOME を設定するか、プロジェクト内から起動してください)")
	}

	// cwd非依存: データ・静的ファイルのパスをプロジェクトルート基準の絶対パスに解決する
	cfg.DBPath = absPath(root, cfg.DBPath)
	cfg.StaticDir = absPath(root, cfg.StaticDir)
	module.SetIconDir(absPath(root, "data/icons"))

	// 実行時に必要なディレクトリを起動時に作成する
	// (DB: data/ 既定、アイコン: data/icons/)
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatalf("cannot create data dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data", "icons"), 0o755); err != nil {
		log.Fatalf("cannot create icons dir: %v", err)
	}

	db, err := repository.Open(cfg)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	auth := module.NewAuthModule(cfg.JWTSecret, cfg.TokenTTLHours)
	meili := module.NewMeiliModule(cfg.MeiliHost, cfg.MeiliMasterKey)

	tickets := repository.NewTicketRepo(db)
	watcher := module.NewTimerWatcher(tickets, cfg.TimerStaleHours)
	watcher.Start()

	r := routers.Init(routers.Dependencies{
		DB:     db,
		Auth:   auth,
		Meili:  meili,
		Static: cfg.StaticDir,
	})

	log.Printf("[INFO] server listening on :%s", cfg.Port)

	// グレースフルシャットダウン: DBを安全に閉じてから終了する
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		log.Println("[INFO] shutting down...")
		db.Close()
		os.Exit(0)
	}()

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
