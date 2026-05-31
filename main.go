package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 7382, "服务监听端口")
	flag.Parse()

	db, err := InitDB("cityride.db")
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	api := &API{DB: db}

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		api.HandleSPA(w, r)
	})

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("🚴 城市骑行打卡地图已启动！访问 http://localhost:%d\n", *port)
	log.Fatal(http.ListenAndServe(addr, mux))
}
