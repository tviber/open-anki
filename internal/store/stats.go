package store

import (
	"context"
	"math"
	"sort"
	"time"
)

// Today is the day's study so far.
type Today struct {
	Reviews   int
	Again     int
	Hard      int
	Good      int
	Easy      int
	New       int
	TimeMs    int64
	AvgTimeMs float64
	Accuracy  float64
	Streak    int
}

// DayCount is one day of the heat map or of the forecast.
type DayCount struct {
	Day   time.Time
	Count int
}

// RetentionPoint is one bucket of the memory curve: how well cards were
// recalled once a given number of days had passed.
type RetentionPoint struct {
	// ElapsedDays is the middle of the bucket, in days.
	ElapsedDays float64
	// Recall is the share of reviews in the bucket that were not Again.
	Recall float64
	// Count is how many reviews the bucket holds.
	Count int
}

// Totals describes the collection.
type Totals struct {
	Cards    int
	Notes    int
	Decks    int
	New      int
	Learning int
	Review   int
	Mature   int
	Reviews  int
}

// StudyToday summarizes the reviews of the given day.
func (db *DB) StudyToday(ctx context.Context, now time.Time) (Today, error) {
	var t Today
	day := dayKey(now)
	rows, err := db.query(ctx,
		`SELECT COUNT(*), SUM(CASE WHEN rating = 1 THEN 1 ELSE 0 END),
		        SUM(CASE WHEN rating = 2 THEN 1 ELSE 0 END),
		        SUM(CASE WHEN rating = 3 THEN 1 ELSE 0 END),
		        SUM(CASE WHEN rating = 4 THEN 1 ELSE 0 END),
		        SUM(CASE WHEN state = 0 THEN 1 ELSE 0 END), SUM(duration)
		 FROM reviews WHERE day = ?`, day)
	if err != nil {
		return t, err
	}
	if len(rows.Values) > 0 {
		r := rows.Values[0]
		t.Reviews = int(toInt(r[0]))
		t.Again = int(toInt(r[1]))
		t.Hard = int(toInt(r[2]))
		t.Good = int(toInt(r[3]))
		t.Easy = int(toInt(r[4]))
		t.New = int(toInt(r[5]))
		t.TimeMs = toInt(r[6])
	}
	if t.Reviews > 0 {
		t.AvgTimeMs = float64(t.TimeMs) / float64(t.Reviews)
		t.Accuracy = float64(t.Reviews-t.Again) / float64(t.Reviews)
	}
	t.Streak, err = db.Streak(ctx, now)
	return t, err
}

// Streak counts the days in a row with at least one review, ending today or
// yesterday: a day that has not started yet does not break it.
func (db *DB) Streak(ctx context.Context, now time.Time) (int, error) {
	rows, err := db.query(ctx, `SELECT day FROM reviews GROUP BY day ORDER BY day DESC LIMIT 400`)
	if err != nil {
		return 0, err
	}
	days := map[string]bool{}
	for _, r := range rows.Values {
		days[toStr(r[0])] = true
	}
	streak := 0
	cursor := now
	if !days[dayKey(cursor)] {
		cursor = cursor.AddDate(0, 0, -1)
		if !days[dayKey(cursor)] {
			return 0, nil
		}
	}
	for days[dayKey(cursor)] {
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak, nil
}

// Heatmap returns one entry per day for the last days days, oldest first.
func (db *DB) Heatmap(ctx context.Context, days int, now time.Time) ([]DayCount, error) {
	rows, err := db.query(ctx, `SELECT day, COUNT(*) FROM reviews GROUP BY day`)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, r := range rows.Values {
		counts[toStr(r[0])] = int(toInt(r[1]))
	}
	start := now.AddDate(0, 0, -(days - 1))
	// Align to the start of the week so the grid's columns are weeks.
	for start.Weekday() != time.Monday {
		start = start.AddDate(0, 0, -1)
	}
	var out []DayCount
	for d := start; !d.After(now); d = d.AddDate(0, 0, 1) {
		out = append(out, DayCount{Day: d, Count: counts[dayKey(d)]})
	}
	return out, nil
}

// Forecast counts the cards due on each of the next days days, with everything
// overdue counted today.
func (db *DB) Forecast(ctx context.Context, days int, now time.Time) ([]DayCount, error) {
	out := make([]DayCount, days)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i := range out {
		out[i] = DayCount{Day: today.AddDate(0, 0, i)}
	}
	rows, err := db.query(ctx,
		`SELECT due, state FROM cards WHERE state IN (1, 2, 3)`)
	if err != nil {
		return nil, err
	}
	for _, r := range rows.Values {
		due := fromUnix(toInt(r[0]))
		idx := 0
		if !due.Before(today) {
			idx = int(due.Sub(today).Hours() / 24)
		}
		if idx < 0 {
			idx = 0
		}
		if idx >= days {
			continue
		}
		out[idx].Count++
	}
	return out, nil
}

// MemoryCurve buckets past reviews by how long the card had been waiting, and
// reports how often it was recalled. It is the measured twin of the FSRS
// forgetting curve.
func (db *DB) MemoryCurve(ctx context.Context) ([]RetentionPoint, error) {
	rows, err := db.query(ctx,
		`SELECT elapsed, rating FROM reviews WHERE state = 2 AND elapsed > 0`)
	if err != nil {
		return nil, err
	}
	edges := []float64{0, 1, 2, 4, 7, 14, 30, 60, 120, 240, math.Inf(1)}
	type bucket struct {
		total, ok int
		sum       float64
	}
	buckets := make([]bucket, len(edges)-1)
	for _, r := range rows.Values {
		elapsed := toFloat(r[0])
		rating := toInt(r[1])
		for i := range buckets {
			if elapsed >= edges[i] && elapsed < edges[i+1] {
				buckets[i].total++
				buckets[i].sum += elapsed
				if rating > 1 {
					buckets[i].ok++
				}
				break
			}
		}
	}
	var out []RetentionPoint
	for _, b := range buckets {
		if b.total == 0 {
			continue
		}
		out = append(out, RetentionPoint{
			ElapsedDays: b.sum / float64(b.total),
			Recall:      float64(b.ok) / float64(b.total),
			Count:       b.total,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ElapsedDays < out[j].ElapsedDays })
	return out, nil
}

// Totals summarizes the collection.
func (db *DB) Totals(ctx context.Context) (Totals, error) {
	var t Totals
	one := func(query string, dst *int) error {
		rows, err := db.query(ctx, query)
		if err != nil {
			return err
		}
		if len(rows.Values) > 0 {
			*dst = int(toInt(rows.Values[0][0]))
		}
		return nil
	}
	for _, q := range []struct {
		sql string
		dst *int
	}{
		{`SELECT COUNT(*) FROM cards`, &t.Cards},
		{`SELECT COUNT(*) FROM notes`, &t.Notes},
		{`SELECT COUNT(*) FROM decks`, &t.Decks},
		{`SELECT COUNT(*) FROM cards WHERE state = 0`, &t.New},
		{`SELECT COUNT(*) FROM cards WHERE state IN (1, 3)`, &t.Learning},
		{`SELECT COUNT(*) FROM cards WHERE state = 2`, &t.Review},
		{`SELECT COUNT(*) FROM cards WHERE scheduled >= 21`, &t.Mature},
		{`SELECT COUNT(*) FROM reviews`, &t.Reviews},
	} {
		if err := one(q.sql, q.dst); err != nil {
			return t, err
		}
	}
	return t, nil
}
