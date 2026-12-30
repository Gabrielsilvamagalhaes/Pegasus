package mysql

import (
	"database/sql"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// maxCellBytes is how much of a value the user gets to see. A longer one cannot be edited.
const maxCellBytes = 16 * 1024

// Kind says how a value shows and how it is written in SQL.
//
//	if column.Kind == mysql.Number { alignRight() }
type Kind string

// The kinds of value.
const (
	Number Kind = "number"
	Text   Kind = "text"
	Time   Kind = "time"
	JSON   Kind = "json"
	// Binary shows as hexadecimal digits after 0x.
	Binary Kind = "binary"
)

var (
	numberFamilies = []string{
		"tinyint", "smallint", "mediumint", "int", "bigint", "decimal", "float", "double", "year",
	}
	timeFamilies   = []string{"date", "datetime", "timestamp", "time"}
	binaryFamilies = []string{
		"binary", "varbinary", "tinyblob", "blob", "mediumblob", "longblob", "bit", "vector", "geometry", "point",
		"linestring", "polygon", "multipoint", "multilinestring", "multipolygon", "geomcollection", "geometrycollection",
	}
	numberForm = regexp.MustCompile(`^-?\d+(\.\d+)?([eE][+-]?\d+)?$`)
	binaryForm = regexp.MustCompile(`^0x([0-9A-Fa-f]{2})+$`)
)

// kindOfFamily takes a type without its size, in small letters.
func kindOfFamily(family string) Kind {
	switch {
	case slices.Contains(numberFamilies, family):
		return Number
	case slices.Contains(timeFamilies, family):
		return Time
	case slices.Contains(binaryFamilies, family):
		return Binary
	case family == "json":
		return JSON
	}
	return Text
}

// kindOfResult reads the type of a column of a result, such as "UNSIGNED BIGINT".
func kindOfResult(column *sql.ColumnType) Kind {
	return kindOfFamily(strings.TrimPrefix(strings.ToLower(column.DatabaseTypeName()), "unsigned "))
}

// Cell is one value as MySQL writes it.
//
//	if cell.IsNull { showNull() } else { show(cell.Text) }
type Cell struct {
	Text   string `json:"text"`
	IsNull bool   `json:"isNull"`
	// IsCut tells that the value is longer than Text.
	IsCut bool `json:"isCut"`
}

// cellOf returns the whole value: shortened cuts it. raw is nil for NULL.
func cellOf(raw sql.RawBytes, kind Kind) Cell {
	if raw == nil {
		return Cell{IsNull: true}
	}
	if kind != Binary {
		return Cell{Text: string(raw)}
	}
	if len(raw) == 0 {
		return Cell{}
	}
	return Cell{Text: "0x" + hex.EncodeToString(raw)}
}

func shortened(raw sql.RawBytes, kind Kind) Cell {
	if len(raw) <= maxCellBytes {
		return cellOf(raw, kind)
	}
	end := maxCellBytes
	for kind != Binary && end > 0 && !utf8.RuneStart(raw[end]) {
		end--
	}
	cell := cellOf(raw[:end], kind)
	cell.IsCut = true
	return cell
}

// literal writes a value for a column of kind. MySQL refuses one that does not fit.
func literal(cell Cell, kind Kind, backslashes sqltext.Backslashes) string {
	switch {
	case cell.IsNull:
		return "NULL"
	case kind == Number && numberForm.MatchString(cell.Text), kind == Binary && binaryForm.MatchString(cell.Text):
		return cell.Text
	}
	return sqltext.Quote(cell.Text, backslashes)
}

// readCells reads the row that rows is at with read, which is cellOf or shortened.
func readCells(rows *sql.Rows, kinds []Kind, read func(sql.RawBytes, Kind) Cell) ([]Cell, error) {
	raw := make([]sql.RawBytes, len(kinds))
	if err := rows.Scan(pointersTo(raw)...); err != nil {
		return nil, err
	}
	cells := make([]Cell, len(kinds))
	for index := range raw {
		cells[index] = read(raw[index], kinds[index])
	}
	return cells, nil
}
