package main

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

type Rider struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	BikeType  string `json:"bike_type"`
	CreatedAt string `json:"created_at"`
}

type Landmark struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Address   string `json:"address"`
	CreatedAt string `json:"created_at"`
}

type Checkin struct {
	ID        int64  `json:"id"`
	RiderID   int64  `json:"rider_id"`
	LandmarkID int64 `json:"landmark_id"`
	CheckinDate string `json:"checkin_date"`
	ImageURL  string `json:"image_url"`
	CreatedAt string `json:"created_at"`
}

type LeaderboardEntry struct {
	RiderID   int64  `json:"rider_id"`
	Nickname  string `json:"nickname"`
	BikeType  string `json:"bike_type"`
	Count     int    `json:"count"`
}

type LandmarkStat struct {
	LandmarkID   int64    `json:"landmark_id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	CheckinCount int      `json:"checkin_count"`
	RecentRiders []RecentRider `json:"recent_riders"`
}

type RecentRider struct {
	Nickname    string `json:"nickname"`
	BikeType    string `json:"bike_type"`
	CheckinDate string `json:"checkin_date"`
}

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS riders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL UNIQUE,
		bike_type TEXT NOT NULL CHECK(bike_type IN ('公路','山地','城市','折叠')),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS landmarks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT NOT NULL CHECK(category IN ('历史建筑','公园','商圈','桥梁','艺术装置','其他')),
		address TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS checkins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rider_id INTEGER NOT NULL,
		landmark_id INTEGER NOT NULL,
		checkin_date TEXT NOT NULL,
		image_url TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(rider_id, landmark_id),
		FOREIGN KEY(rider_id) REFERENCES riders(id),
		FOREIGN KEY(landmark_id) REFERENCES landmarks(id)
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateRider(db *sql.DB, nickname, bikeType string) (*Rider, error) {
	res, err := db.Exec("INSERT INTO riders (nickname, bike_type) VALUES (?, ?)", nickname, bikeType)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetRider(db, id)
}

func GetRider(db *sql.DB, id int64) (*Rider, error) {
	r := &Rider{}
	err := db.QueryRow("SELECT id, nickname, bike_type, created_at FROM riders WHERE id = ?", id).
		Scan(&r.ID, &r.Nickname, &r.BikeType, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func ListRiders(db *sql.DB) ([]Rider, error) {
	rows, err := db.Query("SELECT id, nickname, bike_type, created_at FROM riders ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var riders []Rider
	for rows.Next() {
		var r Rider
		if err := rows.Scan(&r.ID, &r.Nickname, &r.BikeType, &r.CreatedAt); err != nil {
			return nil, err
		}
		riders = append(riders, r)
	}
	return riders, nil
}

func CreateLandmark(db *sql.DB, name, category, address string) (*Landmark, error) {
	res, err := db.Exec("INSERT INTO landmarks (name, category, address) VALUES (?, ?, ?)", name, category, address)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetLandmark(db, id)
}

func GetLandmark(db *sql.DB, id int64) (*Landmark, error) {
	l := &Landmark{}
	err := db.QueryRow("SELECT id, name, category, address, created_at FROM landmarks WHERE id = ?", id).
		Scan(&l.ID, &l.Name, &l.Category, &l.Address, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return l, nil
}

func ListLandmarks(db *sql.DB) ([]Landmark, error) {
	rows, err := db.Query("SELECT id, name, category, address, created_at FROM landmarks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var landmarks []Landmark
	for rows.Next() {
		var l Landmark
		if err := rows.Scan(&l.ID, &l.Name, &l.Category, &l.Address, &l.CreatedAt); err != nil {
			return nil, err
		}
		landmarks = append(landmarks, l)
	}
	return landmarks, nil
}

func CreateCheckin(db *sql.DB, riderID, landmarkID int64, checkinDate, imageURL string) (*Checkin, error) {
	res, err := db.Exec("INSERT INTO checkins (rider_id, landmark_id, checkin_date, image_url) VALUES (?, ?, ?, ?)",
		riderID, landmarkID, checkinDate, imageURL)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetCheckin(db, id)
}

func GetCheckin(db *sql.DB, id int64) (*Checkin, error) {
	c := &Checkin{}
	err := db.QueryRow("SELECT id, rider_id, landmark_id, checkin_date, image_url, created_at FROM checkins WHERE id = ?", id).
		Scan(&c.ID, &c.RiderID, &c.LandmarkID, &c.CheckinDate, &c.ImageURL, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func HasCheckedIn(db *sql.DB, riderID, landmarkID int64) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM checkins WHERE rider_id = ? AND landmark_id = ?", riderID, landmarkID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func GetLeaderboard(db *sql.DB) ([]LeaderboardEntry, error) {
	rows, err := db.Query(`
		SELECT r.id, r.nickname, r.bike_type, COUNT(DISTINCT c.landmark_id) AS cnt
		FROM riders r
		LEFT JOIN checkins c ON r.id = c.rider_id
		GROUP BY r.id, r.nickname, r.bike_type
		ORDER BY cnt DESC, r.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.RiderID, &e.Nickname, &e.BikeType, &e.Count); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func GetLandmarkStats(db *sql.DB, landmarkID int64) (*LandmarkStat, error) {
	l, err := GetLandmark(db, landmarkID)
	if err != nil {
		return nil, err
	}

	var checkinCount int
	err = db.QueryRow("SELECT COUNT(*) FROM checkins WHERE landmark_id = ?", landmarkID).Scan(&checkinCount)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT r.nickname, r.bike_type, c.checkin_date
		FROM checkins c
		JOIN riders r ON c.rider_id = r.id
		WHERE c.landmark_id = ?
		ORDER BY c.created_at DESC
		LIMIT 5
	`, landmarkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recent []RecentRider
	for rows.Next() {
		var rr RecentRider
		if err := rows.Scan(&rr.Nickname, &rr.BikeType, &rr.CheckinDate); err != nil {
			return nil, err
		}
		recent = append(recent, rr)
	}

	return &LandmarkStat{
		LandmarkID:   l.ID,
		Name:         l.Name,
		Category:     l.Category,
		CheckinCount: checkinCount,
		RecentRiders: recent,
	}, nil
}

func ListCheckins(db *sql.DB) ([]Checkin, error) {
	rows, err := db.Query("SELECT id, rider_id, landmark_id, checkin_date, image_url, created_at FROM checkins ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checkins []Checkin
	for rows.Next() {
		var c Checkin
		if err := rows.Scan(&c.ID, &c.RiderID, &c.LandmarkID, &c.CheckinDate, &c.ImageURL, &c.CreatedAt); err != nil {
			return nil, err
		}
		checkins = append(checkins, c)
	}
	return checkins, nil
}
