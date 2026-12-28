package main

// Seeder data demo SlotKit. Jalankan sekali setelah migrasi:
//   SEED_PRESET=studio go run ./seed
// Butuh DATABASE_URL & ADMIN_PASSWORD di environment / file .env.
// SEED_PRESET (opsional): futsal (default), badminton, studio, salon, rental.

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/raymond/slotkit/backend/internal/auth"
	"github.com/raymond/slotkit/backend/internal/timewall"
)

type rate struct {
	dayType    string
	start, end int
	price      int64
}

type unit struct {
	name  string
	rates []rate
}

type sample struct {
	day  int // offset hari dari hari ini
	hour int
	unit string
	name string
	wa   string
}

type preset struct {
	label         string
	businessName  string
	tagline       string
	resourceLabel string
	themeColor    string
	dpPercent     int
	openHour      int
	closeHour     int
	holdMinutes   int
	units         []unit
	samples       []sample
}

func r(dayType string, start, end int, price int64) rate {
	return rate{dayType: dayType, start: start, end: end, price: price}
}

func presets() map[string]preset {
	return map[string]preset{
		"futsal": {
			label:         "Futsal",
			businessName:  "Futsal Bagja",
			tagline:       "Booking Lapangan Futsal Online - Bayar DP, Langsung Main",
			resourceLabel: "Lapangan",
			themeColor:    "#16a34a",
			dpPercent:     30,
			openHour:      8,
			closeHour:     23,
			holdMinutes:   15,
			units: []unit{
				{"Lapangan A", []rate{
					r("weekday", 8, 16, 70_000), r("weekday", 16, 23, 110_000),
					r("weekend", 8, 16, 100_000), r("weekend", 16, 23, 150_000),
				}},
				{"Lapangan B", []rate{
					r("weekday", 8, 16, 70_000), r("weekday", 16, 23, 110_000),
					r("weekend", 8, 16, 100_000), r("weekend", 16, 23, 150_000),
				}},
				{"Lapangan C (Indoor)", []rate{
					r("weekday", 8, 16, 90_000), r("weekday", 16, 23, 140_000),
					r("weekend", 8, 16, 120_000), r("weekend", 16, 23, 180_000),
				}},
			},
			samples: []sample{
				{0, 19, "Lapangan A", "Budi Santoso", "081234567001"},
				{0, 20, "Lapangan C (Indoor)", "Tim Garuda FC", "081234567002"},
				{1, 9, "Lapangan B", "Anisa Rahma", "081234567003"},
				{2, 16, "Lapangan A", "Tim Nusantara", "081234567004"},
				{3, 20, "Lapangan B", "Dedi Kurniawan", "081234567005"},
				{4, 18, "Lapangan C (Indoor)", "Elang FC", "081234567006"},
				{5, 10, "Lapangan A", "Fajar Nugroho", "081234567007"},
				{6, 19, "Lapangan B", "Tim Andalan", "081234567008"},
			},
		},
		"badminton": {
			label:         "Badminton",
			businessName:  "GOR Smash",
			tagline:       "Sewa Lapangan Badminton Mudah - Pilih Jam, Bayar DP",
			resourceLabel: "Lapangan",
			themeColor:    "#0ea5e9",
			dpPercent:     30,
			openHour:      7,
			closeHour:     23,
			holdMinutes:   15,
			units: []unit{
				{"Lapangan 1", []rate{
					r("weekday", 7, 17, 50_000), r("weekday", 17, 23, 70_000),
					r("weekend", 7, 12, 60_000), r("weekend", 12, 23, 85_000),
				}},
				{"Lapangan 2", []rate{
					r("weekday", 7, 17, 50_000), r("weekday", 17, 23, 70_000),
					r("weekend", 7, 12, 60_000), r("weekend", 12, 23, 85_000),
				}},
				{"Lapangan 3 (Karpet)", []rate{
					r("weekday", 7, 17, 65_000), r("weekday", 17, 23, 90_000),
					r("weekend", 7, 12, 80_000), r("weekend", 12, 23, 110_000),
				}},
			},
			samples: []sample{
				{0, 19, "Lapangan 1", "Rizky Pratama", "081234567011"},
				{0, 20, "Lapangan 3 (Karpet)", "Klub Smash Jakarta", "081234567012"},
				{1, 8, "Lapangan 2", "Sari Wulandari", "081234567013"},
				{2, 18, "Lapangan 1", "Dimas Saputra", "081234567014"},
				{3, 19, "Lapangan 2", "Klub Bulutangkis Merdeka", "081234567015"},
				{4, 20, "Lapangan 3 (Karpet)", "Bayu Aditya", "081234567016"},
				{5, 9, "Lapangan 1", "Nadia Putri", "081234567017"},
				{6, 18, "Lapangan 2", "Hendra Wijaya", "081234567018"},
			},
		},
		"studio": {
			label:         "Studio Musik",
			businessName:  "Studio Nada",
			tagline:       "Sewa Studio Musik per Jam - Booking Online, Bayar DP",
			resourceLabel: "Studio",
			themeColor:    "#7c5cff",
			dpPercent:     30,
			openHour:      9,
			closeHour:     23,
			holdMinutes:   15,
			units: []unit{
				{"Studio A", []rate{
					r("weekday", 9, 18, 80_000), r("weekday", 18, 23, 120_000),
					r("weekend", 9, 18, 100_000), r("weekend", 18, 23, 150_000),
				}},
				{"Studio B", []rate{
					r("weekday", 9, 18, 65_000), r("weekday", 18, 23, 100_000),
					r("weekend", 9, 18, 85_000), r("weekend", 18, 23, 130_000),
				}},
				{"Studio C (Recording)", []rate{
					r("weekday", 9, 18, 120_000), r("weekday", 18, 23, 180_000),
					r("weekend", 9, 18, 140_000), r("weekend", 18, 23, 200_000),
				}},
			},
			samples: []sample{
				{0, 19, "Studio A", "Band Kemuning", "081234567021"},
				{0, 20, "Studio C (Recording)", "Rani & Produksi", "081234567022"},
				{1, 10, "Studio B", "Andi Prakoso", "081234567023"},
				{2, 19, "Studio A", "Sekolah Cendekia", "081234567024"},
				{3, 20, "Studio B", "Vokal Fajar", "081234567025"},
				{4, 18, "Studio C (Recording)", "Indie Records", "081234567026"},
				{5, 11, "Studio A", "Laras Trio", "081234567027"},
				{6, 19, "Studio B", "Sam & Rekan", "081234567028"},
			},
		},
		"salon": {
			label:         "Salon",
			businessName:  "Salon Kirana",
			tagline:       "Booking Kursi Salon Online - Tanpa Antre, Bayar DP",
			resourceLabel: "Ruang",
			themeColor:    "#db2777",
			dpPercent:     25,
			openHour:      9,
			closeHour:     20,
			holdMinutes:   15,
			units: []unit{
				{"Ruang 1", []rate{
					r("weekday", 9, 20, 60_000), r("weekend", 9, 20, 75_000),
				}},
				{"Ruang 2", []rate{
					r("weekday", 9, 20, 60_000), r("weekend", 9, 20, 75_000),
				}},
				{"Ruang VIP", []rate{
					r("weekday", 9, 20, 100_000), r("weekend", 9, 20, 125_000),
				}},
			},
			samples: []sample{
				{0, 10, "Ruang 1", "Citra Lestari", "081234567031"},
				{0, 13, "Ruang VIP", "Mrs. Anindya", "081234567032"},
				{1, 11, "Ruang 2", "Dewi Anggraini", "081234567033"},
				{2, 15, "Ruang 1", "Fitri Handayani", "081234567034"},
				{3, 16, "Ruang VIP", "Gita Purnama", "081234567035"},
				{4, 10, "Ruang 2", "Hana Safitri", "081234567036"},
				{5, 14, "Ruang 1", "Intan Permata", "081234567037"},
				{6, 17, "Ruang VIP", "Jasmine Ayu", "081234567038"},
			},
		},
		"rental": {
			label:         "Rental PlayStation",
			businessName:  "Rental PS Joy",
			tagline:       "Rental PlayStation per Jam - Booking Online, Bayar DP",
			resourceLabel: "Unit",
			themeColor:    "#f59e0b",
			dpPercent:     30,
			openHour:      10,
			closeHour:     24,
			holdMinutes:   15,
			units: []unit{
				{"PS 3A", []rate{
					r("weekday", 10, 24, 20_000), r("weekend", 10, 24, 25_000),
				}},
				{"PS 3B", []rate{
					r("weekday", 10, 24, 20_000), r("weekend", 10, 24, 25_000),
				}},
				{"PS 5 VIP", []rate{
					r("weekday", 10, 24, 35_000), r("weekend", 10, 24, 45_000),
				}},
			},
			samples: []sample{
				{0, 19, "PS 3A", "Adit Nugraha", "081234567041"},
				{0, 20, "PS 5 VIP", "Komunitas Gamers", "081234567042"},
				{1, 11, "PS 3B", "Bima Prasetyo", "081234567043"},
				{2, 15, "PS 3A", "Caca & Teman", "081234567044"},
				{3, 18, "PS 5 VIP", "Doni Setiawan", "081234567045"},
				{4, 21, "PS 3B", "Eko Purnomo", "081234567046"},
				{5, 13, "PS 3A", "Farhan Maulana", "081234567047"},
				{6, 20, "PS 5 VIP", "Gilang Ramadhan", "081234567048"},
			},
		},
	}
}

func priceFor(u unit, dayType string, hour int) (int64, bool) {
	for _, rt := range u.rates {
		if rt.dayType == dayType && rt.start <= hour && hour < rt.end {
			return rt.price, true
		}
	}
	return 0, false
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL wajib diisi")
	}
	presetName := strings.ToLower(strings.TrimSpace(getenv("SEED_PRESET", "futsal")))
	p, ok := presets()[presetName]
	if !ok {
		log.Fatalf("SEED_PRESET %q tidak dikenal (pilihan: futsal, badminton, studio, salon, rental)", presetName)
	}

	ctx := context.Background()
	pool, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close(ctx)

	// ===== Unit + harga per jam sesuai preset =====
	unitNames := make([]string, 0, len(p.units))
	unitByName := make(map[string]unit, len(p.units))
	for _, u := range p.units {
		var id string
		err := pool.QueryRow(ctx,
			`INSERT INTO fields(name) VALUES($1)
			 ON CONFLICT (name) DO UPDATE SET is_active=TRUE RETURNING id::text`,
			u.name).Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		unitNames = append(unitNames, u.name)
		unitByName[u.name] = u
		for _, rt := range u.rates {
			if _, err := pool.Exec(ctx, `
				INSERT INTO field_rates(field_id, day_type, start_hour, end_hour, price)
				VALUES ($1::uuid,$2,$3,$4,$5)
				ON CONFLICT (field_id, day_type, start_hour) DO NOTHING`,
				id, rt.dayType, rt.start, rt.end, rt.price); err != nil {
				log.Fatal(err)
			}
		}
	}
	// Unit dari preset lain dinonaktifkan supaya hasil seed deterministik.
	if _, err := pool.Exec(ctx,
		`UPDATE fields SET is_active=FALSE WHERE name <> ALL($1::text[])`, unitNames); err != nil {
		log.Fatal(err)
	}

	// ===== Pengaturan bisnis (mudah diganti lewat admin) =====
	setting := map[string]string{
		"business_name":      p.businessName,
		"tagline":            p.tagline,
		"resource_label":     p.resourceLabel,
		"logo_url":           "",
		"theme_color":        p.themeColor,
		"default_dp_percent": strconv.Itoa(p.dpPercent),
		"open_hour":          strconv.Itoa(p.openHour),
		"close_hour":         strconv.Itoa(p.closeHour),
		"hold_minutes":       strconv.Itoa(p.holdMinutes),
	}
	for k, v := range setting {
		if _, err := pool.Exec(ctx, `
			INSERT INTO settings(key,value) VALUES($1, to_jsonb($2::text))
			ON CONFLICT (key) DO NOTHING`, k, v); err != nil {
			log.Fatal(err)
		}
	}

	// ===== Booking contoh 7 hari ke depan (WIB) =====
	// Booking demo lama (berkode BK-DEMO*) dibersihkan agar seed ulang rapi.
	if _, err := pool.Exec(ctx, `
		DELETE FROM bookings b
		WHERE b.code LIKE 'BK-DEMO%'
		  AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.booking_id = b.id)`); err != nil {
		log.Fatal(err)
	}
	today := timewall.NowWIB()
	hold := time.Now().Add(time.Duration(p.holdMinutes) * time.Minute)
	for i, ex := range p.samples {
		u, exists := unitByName[ex.unit]
		if !exists {
			log.Fatalf("contoh booking #%d memakai unit %q yang tidak ada di preset", i+1, ex.unit)
		}
		d := today.AddDate(0, 0, ex.day)
		dayType := timewall.DayType(d)
		price, found := priceFor(u, dayType, ex.hour)
		if !found {
			log.Fatalf("harga %s jam %d (%s) tidak ditemukan di preset", ex.unit, ex.hour, dayType)
		}
		dp := price * int64(p.dpPercent) / 100
		code := "BK-DEMO" + leftPad2(i+1)
		if _, err := pool.Exec(ctx, `
			INSERT INTO bookings
				(code, field_id, booking_date, start_hour, customer_name, customer_wa,
				 price_total, dp_percent, dp_amount, status, hold_expires_at)
			SELECT $1, id, $2, $3, $4, $5, $6, $7, $8, 'confirmed', $9
			FROM fields WHERE name = $10
			ON CONFLICT (code) DO NOTHING`,
			code, timewall.DateWIB(d), ex.hour, ex.name, ex.wa,
			price, p.dpPercent, dp, hold, ex.unit); err != nil {
			log.Fatal(err)
		}
	}

	// ===== 1 akun admin demo =====
	pass := os.Getenv("ADMIN_PASSWORD")
	if pass == "" {
		log.Fatal("ADMIN_PASSWORD wajib diisi (untuk hash bcrypt admin demo)")
	}
	adminUser := getenv("ADMIN_USERNAME", "admin")
	hash, err := auth.HashPassword(pass)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO admin_users(username, password_hash) VALUES($1,$2)
		ON CONFLICT (username) DO UPDATE SET password_hash=EXCLUDED.password_hash`, adminUser, hash); err != nil {
		log.Fatal(err)
	}

	log.Printf("Seed selesai [%s]: %d unit, %d booking 7 hari ke depan, admin %q (username: %s).",
		presetName, len(p.units), len(p.samples), p.businessName, adminUser)
}

func leftPad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
