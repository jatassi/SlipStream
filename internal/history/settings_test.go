package history_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

func TestKeepHistoryForIsAValidSetting(t *testing.T) {
	if err := history.KeepFor.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestKeepHistoryForSavedInACallersWriteKeepsItsRange(t *testing.T) {
	lib := storagetest.Library(t, history.Schema())
	h := history.New(history.Config{Library: lib, Catalog: entry.NewCatalog()})
	const day = 24 * time.Hour
	for _, c := range []struct {
		days    int64
		refused bool
		want    time.Duration
	}{{400, false, 400 * day}, {20, true, 400 * day}, {1096, true, 400 * day}, {30, false, 30 * day}} {
		seconds := json.RawMessage(strconv.FormatInt(c.days*int64(day/time.Second), 10))
		err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return history.SaveIn(ctx, tx, setting.Patch{history.KeepFor.Key: seconds})
		})
		if _, ok := errors.AsType[*setting.RangeError](err); ok != c.refused || (err != nil && !c.refused) {
			t.Errorf("saving %d days = %v, want refused %t", c.days, err, c.refused)
		}
		if got, err := h.Keep(t.Context()); err != nil || got != c.want {
			t.Errorf("after saving %d days Keep = %s (%v), want %s", c.days, got, err, c.want)
		}
	}
}
