package app

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChooseSnow(t *testing.T) {
	t.Parallel()
	target := time.Date(2026, 12, 25, 8, 0, 0, 0, riga)
	from := time.Date(2026, 12, 25, 6, 0, 0, 0, riga)
	to := time.Date(2026, 12, 25, 10, 0, 0, 0, riga)
	utc := func(h int) time.Time {
		return time.Date(2026, 12, 25, h, 0, 0, 0, time.UTC)
	}

	mm, ok := choose([]reading{
		{at: utc(4), kind: "SNOWA", mm: 0},  // 06:00 Riga
		{at: utc(6), kind: "SNOWA", mm: 12}, // 08:00 Riga
		{at: utc(6), kind: "HSNOW", mm: 99},
		{at: utc(9), kind: "SNOWA", mm: 50}, // 11:00 Riga, outside
	}, target, from, to)
	require.True(t, ok)
	assert.Equal(t, int32(12), mm)

	mm, ok = choose([]reading{
		{at: utc(5), kind: "SNOWA", mm: 20}, // 07:00
		{at: utc(7), kind: "SNOWA", mm: 30}, // 09:00, same distance, later
		{at: utc(6), kind: "HSNOW", mm: 1},
	}, target, from, to)
	require.True(t, ok)
	assert.Equal(t, int32(20), mm, "a tie goes to the earlier reading")

	mm, ok = choose([]reading{{at: utc(6), kind: "HSNOW", mm: 40}}, target, from, to)
	require.True(t, ok)
	assert.Equal(t, int32(40), mm)

	_, ok = choose([]reading{{at: utc(9), kind: "SNOWA", mm: 10}}, target, from, to)
	assert.False(t, ok)
}

func TestParseLVGMC(t *testing.T) {
	t.Parallel()
	body := "\uFEFFSTATION_ID,ABBREVIATION,DATETIME,VALUE\n" +
		"\"RIGASLU\",\"SNOWA\",\"2026.12.25 06:00:00\",\"1.4\"\n" +
		"\"RIGASLU\",\"TDRY\",\"2026.12.25 06:00:00\",\"-2\"\n" +
		"\"DAUGAVGR\",\"SNOWA\",\"2026.12.25 06:00:00\",\"9\"\n" +
		"\"RIGASLU\",\"HSNOW\",\"2026.12.25 05:00:00\",\"0\"\n"
	from := time.Date(2026, 12, 25, 6, 0, 0, 0, riga)
	to := time.Date(2026, 12, 25, 10, 0, 0, 0, riga)
	rows, err := parseLVGMC(strings.NewReader(body), from, to)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, int32(14), rows[0].mm)
	assert.Equal(t, "SNOWA", rows[0].kind)
	assert.Equal(t, "HSNOW", rows[1].kind)
}

func TestParseOpenMeteo(t *testing.T) {
	t.Parallel()
	target := time.Date(2026, 12, 25, 8, 0, 0, 0, riga)
	raw := `{"hourly":{"time":["2026-12-25T06:00","2026-12-25T08:00"],"snow_depth":[0.001,0.012]}}`
	mm, ok, err := parseOpenMeteo(strings.NewReader(raw), target)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, int32(12), mm)
}
