package mysql

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
)

// leadingZeros are those of a ZEROFILL column or the year 0000, which JSON does not take.
var leadingZeros = regexp.MustCompile(`^0+(\d)`)

// jsonRows writes rows as a list of objects, one on each line, with the columns in their order.
type jsonRows struct {
	writer *bufio.Writer
	// names are the keys, ready to be written.
	names  [][]byte
	kinds  []Kind
	hasRow bool
}

func newJSONRows(to io.Writer) *jsonRows {
	return &jsonRows{writer: bufio.NewWriter(to)}
}

func (j *jsonRows) start(columns []ResultColumn) error {
	j.kinds = kindsOfResult(columns)
	for _, name := range distinctNames(columns) {
		text, err := jsonText(name)
		if err != nil {
			return err
		}
		j.names = append(j.names, text)
	}
	return j.writer.WriteByte('[')
}

func (j *jsonRows) add(cells []Cell) error {
	line := []byte(",\n{")
	if !j.hasRow {
		line = []byte("\n{")
	}
	j.hasRow = true
	for index, cell := range cells {
		value, err := jsonValue(cell, j.kinds[index])
		if err != nil {
			return err
		}
		if index > 0 {
			line = append(line, ',')
		}
		line = append(append(append(line, j.names[index]...), ':'), value...)
	}
	_, err := j.writer.Write(append(line, '}'))
	return err
}

func (j *jsonRows) finish() error {
	end := "]\n"
	if j.hasRow {
		end = "\n]\n"
	}
	// The writer keeps its first error for Flush.
	_, _ = j.writer.WriteString(end)
	return j.writer.Flush()
}

// jsonValue keeps a number digit by digit, as a DECIMAL or a BIGINT does not fit a float.
func jsonValue(cell Cell, kind Kind) ([]byte, error) {
	switch {
	case cell.IsNull:
		return []byte("null"), nil
	case kind == Number && numberForm.MatchString(cell.Text):
		return []byte(leadingZeros.ReplaceAllString(cell.Text, "$1")), nil
	case kind == JSON && json.Valid([]byte(cell.Text)):
		return []byte(cell.Text), nil
	}
	return jsonText(cell.Text)
}

func jsonText(text string) ([]byte, error) {
	var written bytes.Buffer
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(text)
	return bytes.TrimSuffix(written.Bytes(), []byte("\n")), err
}

// distinctNames numbers the names that repeat, as those of a join do. Most readers of JSON
// would keep only the last value of a key.
func distinctNames(columns []ResultColumn) []string {
	taken := make(map[string]bool, len(columns))
	for _, column := range columns {
		taken[column.Name] = true
	}
	names := make([]string, len(columns))
	seen := make(map[string]bool, len(columns))
	for index, column := range columns {
		name := column.Name
		for number := 2; seen[column.Name] && taken[name]; number++ {
			name = column.Name + "_" + strconv.Itoa(number)
		}
		seen[column.Name], taken[name] = true, true
		names[index] = name
	}
	return names
}
