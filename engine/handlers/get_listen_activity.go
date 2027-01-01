package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/utils"
)

func GetListenActivityHandler(store db.ListenStore) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		l.Debug().Msg("GetListenActivityHandler: Received request to retrieve listen activity")

		rangeStr := r.URL.Query().Get("range")
		_range, err := strconv.Atoi(rangeStr)
		if err != nil && rangeStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid range parameter")
			utils.WriteError(w, "invalid range parameter", http.StatusBadRequest)
			return
		}

		monthStr := r.URL.Query().Get("month")
		month, err := strconv.Atoi(monthStr)
		if err != nil && monthStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid month parameter")
			utils.WriteError(w, "invalid month parameter", http.StatusBadRequest)
			return
		}

		yearStr := r.URL.Query().Get("year")
		year, err := strconv.Atoi(yearStr)
		if err != nil && yearStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid year parameter")
			utils.WriteError(w, "invalid year parameter", http.StatusBadRequest)
			return
		}

		artistIdStr := r.URL.Query().Get("artist_id")
		artistId, err := strconv.Atoi(artistIdStr)
		if err != nil && artistIdStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid artist ID parameter")
			utils.WriteError(w, "invalid artist ID parameter", http.StatusBadRequest)
			return
		}

		albumIdStr := r.URL.Query().Get("album_id")
		albumId, err := strconv.Atoi(albumIdStr)
		if err != nil && albumIdStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid album ID parameter")
			utils.WriteError(w, "invalid album ID parameter", http.StatusBadRequest)
			return
		}

		trackIdStr := r.URL.Query().Get("track_id")
		trackId, err := strconv.Atoi(trackIdStr)
		if err != nil && trackIdStr != "" {
			l.Debug().AnErr("error", err).Msg("GetListenActivityHandler: Invalid track ID parameter")
			utils.WriteError(w, "invalid track ID parameter", http.StatusBadRequest)
			return
		}

		var step db.StepInterval
		switch strings.ToLower(r.URL.Query().Get("step")) {
		case "day":
			step = db.StepDay
		case "week":
			step = db.StepWeek
		case "month":
			step = db.StepMonth
		case "year":
			step = db.StepYear
		default:
			l.Debug().Msgf("GetListenActivityHandler: Using default value '%s' for step", db.StepDefault)
			step = db.StepDay
		}

		opts := db.ListenActivityOpts{
			Step:     step,
			Range:    _range,
			Month:    month,
			Year:     year,
			Timezone: parseTZ(r),
			AlbumID:  int32(albumId),
			ArtistID: int32(artistId),
			TrackID:  int32(trackId),
		}

		if strings.ToLower(opts.Timezone.String()) == "local" {
			opts.Timezone, _ = time.LoadLocation("UTC")
			l.Warn().Msg("GetListenActivityHandler: Timezone is unset, using UTC")
		}

		l.Debug().Msgf("GetListenActivityHandler: Retrieving listen activity with options: %+v", opts)

		activity, err := store.GetListenActivity(ctx, opts)
		if err != nil {
			l.Err(err).Msg("GetListenActivityHandler: Failed to retrieve listen activity")
			utils.WriteError(w, "failed to retrieve listen activity", http.StatusInternalServerError)
			return
		}

		activity = processActivity(activity, opts)

		streak, err := store.GetListenStreak(ctx, opts)
		if err != nil {
			l.Err(err).Msg("GetListenActivityHandler: Failed to retrieve listen streak")
			utils.WriteError(w, "failed to retrieve listen streak", http.StatusInternalServerError)
			return
		}

		l.Debug().Msg("GetListenActivityHandler: Successfully retrieved listen activity")
		utils.WriteJSON(w, http.StatusOK, struct {
			Activity []db.ListenActivityItem `json:"activity"`
			Streak   int                     `json:"streak"`
		}{
			activity,
			streak,
		})
	}
}

// ngl i hate this
func processActivity(
	items []db.ListenActivityItem,
	opts db.ListenActivityOpts,
) []db.ListenActivityItem {
	from, to := db.ListenActivityOptsToTimes(opts)

	buckets := make(map[string]int64)

	for _, item := range items {
		bucketStart := normalizeToStep(item.Start, opts.Step)
		key := bucketStart.Format("2006-01-02")
		buckets[key] += item.Listens
	}

	var result []db.ListenActivityItem

	for t := normalizeToStep(from, opts.Step); t.Before(to); t = addStep(t, opts.Step) {
		key := t.Format("2006-01-02")

		result = append(result, db.ListenActivityItem{
			Start:   t,
			Listens: buckets[key],
		})
	}

	return result
}

func normalizeToStep(t time.Time, step db.StepInterval) time.Time {
	switch step {
	case db.StepDay:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	case db.StepWeek:
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := t.AddDate(0, 0, -(weekday - 1))
		return time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, t.Location())

	case db.StepMonth:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())

	case db.StepYear:
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())

	default:
		return t
	}
}

func addStep(t time.Time, step db.StepInterval) time.Time {
	switch step {
	case db.StepDay:
		return t.AddDate(0, 0, 1)
	case db.StepWeek:
		return t.AddDate(0, 0, 7)
	case db.StepMonth:
		return t.AddDate(0, 1, 0)
	case db.StepYear:
		return t.AddDate(1, 0, 0)
	default:
		return t.AddDate(0, 0, 1)
	}
}
