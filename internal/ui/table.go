package ui

import (
	"strconv"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/Jason-Kng/Side-B/internal/db"
	"github.com/Jason-Kng/Side-B/pkg/logger"
)

var columns = []table.Column{
	{Title: "Release ID", Width: 10},
	{Title: "Artists", Width: 25},
	{Title: "Album Title", Width: 25},
	{Title: "Year", Width: 6},
	{Title: "Country", Width: 10},
	{Title: "Barcode ID", Width: 15},
}

// Get all records

func BuildTable(store *db.RecordStore) table.Model {
	records, err := store.GetAllRecords()
	if err != nil {
		logger.Error("Error getting records: %v", err)
	}

	rows := make([]table.Row, len(records))
	for i, r := range records {
		year := ""
		if r.Year != 0 {
			year = strconv.Itoa(r.Year)
		}
		rows[i] = table.Row{
			strconv.Itoa(r.ID),
			r.Artists,
			r.Title,
			year,
			r.Country,
			r.Barcode,
		}
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(20),
		table.WithWidth(103),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)

	t.SetStyles(s)

	return t
}
