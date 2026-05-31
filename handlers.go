package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type API struct {
	DB *sql.DB
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/riders", a.handleRiders)
	mux.HandleFunc("/api/landmarks", a.handleLandmarks)
	mux.HandleFunc("/api/checkins", a.handleCheckins)
	mux.HandleFunc("/api/leaderboard", a.handleLeaderboard)
	mux.HandleFunc("/api/landmarks/", a.handleLandmarkStats)
}

func (a *API) handleRiders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		riders, err := ListRiders(a.DB)
		if err != nil {
			writeError(w, 500, "查询骑手失败")
			return
		}
		if riders == nil {
			riders = []Rider{}
		}
		writeJSON(w, 200, riders)

	case http.MethodPost:
		var input struct {
			Nickname string `json:"nickname"`
			BikeType string `json:"bike_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		input.Nickname = strings.TrimSpace(input.Nickname)
		if input.Nickname == "" {
			writeError(w, 400, "昵称不能为空")
			return
		}
		validBike := map[string]bool{"公路": true, "山地": true, "城市": true, "折叠": true}
		if !validBike[input.BikeType] {
			writeError(w, 400, "自行车类型必须为：公路/山地/城市/折叠")
			return
		}
		rider, err := CreateRider(a.DB, input.Nickname, input.BikeType)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				writeError(w, 409, "该昵称已被注册")
				return
			}
			writeError(w, 500, "注册失败")
			return
		}
		writeJSON(w, 201, rider)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func (a *API) handleLandmarks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		landmarks, err := ListLandmarks(a.DB)
		if err != nil {
			writeError(w, 500, "查询地标失败")
			return
		}
		if landmarks == nil {
			landmarks = []Landmark{}
		}
		writeJSON(w, 200, landmarks)

	case http.MethodPost:
		var input struct {
			Name     string `json:"name"`
			Category string `json:"category"`
			Address  string `json:"address"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		input.Name = strings.TrimSpace(input.Name)
		if input.Name == "" {
			writeError(w, 400, "地标名称不能为空")
			return
		}
		validCat := map[string]bool{
			"历史建筑": true, "公园": true, "商圈": true,
			"桥梁": true, "艺术装置": true, "其他": true,
		}
		if !validCat[input.Category] {
			writeError(w, 400, "分类必须为：历史建筑/公园/商圈/桥梁/艺术装置/其他")
			return
		}
		landmark, err := CreateLandmark(a.DB, input.Name, input.Category, input.Address)
		if err != nil {
			writeError(w, 500, "创建地标失败")
			return
		}
		writeJSON(w, 201, landmark)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func (a *API) handleCheckins(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		checkins, err := ListCheckins(a.DB)
		if err != nil {
			writeError(w, 500, "查询打卡记录失败")
			return
		}
		if checkins == nil {
			checkins = []Checkin{}
		}
		writeJSON(w, 200, checkins)

	case http.MethodPost:
		var input struct {
			RiderID    int64  `json:"rider_id"`
			LandmarkID int64  `json:"landmark_id"`
			CheckinDate string `json:"checkin_date"`
			ImageURL   string `json:"image_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if input.RiderID <= 0 || input.LandmarkID <= 0 {
			writeError(w, 400, "骑手ID和地标ID必须为正整数")
			return
		}
		if input.CheckinDate == "" {
			writeError(w, 400, "打卡日期不能为空")
			return
		}

		checkin, err := CreateCheckin(a.DB, input.RiderID, input.LandmarkID, input.CheckinDate, input.ImageURL)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				writeError(w, 409, "你已经打卡过这个地标了，同一地标只能打卡一次")
				return
			}
			writeError(w, 500, "打卡失败")
			return
		}
		writeJSON(w, 201, checkin)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func (a *API) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	entries, err := GetLeaderboard(a.DB)
	if err != nil {
		writeError(w, 500, "查询排行榜失败")
		return
	}
	if entries == nil {
		entries = []LeaderboardEntry{}
	}
	writeJSON(w, 200, entries)
}

func (a *API) handleLandmarkStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}

	path := r.URL.Path
	prefix := "/api/landmarks/"
	if !strings.HasPrefix(path, prefix) {
		writeError(w, 404, "未找到")
		return
	}

	sub := strings.TrimPrefix(path, prefix)
	if sub == "" {
		a.handleLandmarks(w, r)
		return
	}

	parts := strings.Split(sub, "/")
	if parts[0] == "" {
		writeError(w, 400, "缺少地标ID")
		return
	}

	landmarkID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, 400, "地标ID必须为数字")
		return
	}

	if len(parts) >= 2 && parts[1] == "stats" {
		stats, err := GetLandmarkStats(a.DB, landmarkID)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, 404, "地标不存在")
				return
			}
			writeError(w, 500, "查询地标统计失败")
			return
		}
		if stats.RecentRiders == nil {
			stats.RecentRiders = []RecentRider{}
		}
		writeJSON(w, 200, stats)
		return
	}

	landmark, err := GetLandmark(a.DB, landmarkID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, 404, "地标不存在")
			return
		}
		writeError(w, 500, "查询地标失败")
		return
	}
	writeJSON(w, 200, landmark)
}

func (a *API) HandleSPA(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasPrefix(path, "/api/") {
		http.NotFound(w, r)
		return
	}

	if path == "/" || path == "/index.html" {
		content, err := os.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "读取文件失败", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(content)
		return
	}

	cleanPath := strings.TrimPrefix(path, "/")
	if _, err := os.Stat("static/" + cleanPath); err != nil {
		content, _ := os.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(content)
		return
	}

	http.ServeFile(w, r, "static/"+cleanPath)
}
