package mysql

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func written(t *testing.T, format FileFormat, columns []ResultColumn, rows ...[]Cell) string {
	t.Helper()
	var text strings.Builder
	file, err := newRowFile(format, &text)
	if err != nil {
		t.Fatal(err)
	}
	err = file.start(columns)
	for _, cells := range rows {
		err = errors.Join(err, file.add(cells))
	}
	if err := errors.Join(err, file.finish()); err != nil {
		t.Fatal(err)
	}
	return text.String()
}

func TestRowFiles(t *testing.T) {
	columns := []ResultColumn{{Name: "id", Kind: Number}, {Name: "note", Kind: Text}}
	rows := [][]Cell{{{Text: "1"}, {Text: `a,"b"`}}, {{Text: "2"}, {IsNull: true}}}
	for _, test := range []struct {
		name   string
		format FileFormat
		rows   [][]Cell
		want   string
	}{
		{"csv", CSVFile, rows, "id,note\n1,\"a,\"\"b\"\"\"\n2,\n"},
		{"csv without rows", CSVFile, nil, "id,note\n"},
		{"json", JSONFile, rows, "[\n{\"id\":1,\"note\":\"a,\\\"b\\\"\"},\n{\"id\":2,\"note\":null}\n]\n"},
		{"json without rows", JSONFile, nil, "[]\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := written(t, test.format, columns, test.rows...)
			if got != test.want {
				t.Errorf("wrote %q, want %q", got, test.want)
			}
			if test.format == JSONFile && !json.Valid([]byte(got)) {
				t.Errorf("wrote %q, which is not JSON", got)
			}
		})
	}
}

func TestJSONValue(t *testing.T) {
	for _, test := range []struct {
		name string
		cell Cell
		kind Kind
		want string
	}{
		{"null", Cell{IsNull: true}, Number, `null`},
		{"decimal", Cell{Text: "10.50"}, Number, `10.50`},
		{"large", Cell{Text: "18446744073709551615"}, Number, `18446744073709551615`},
		{"negative", Cell{Text: "-0.5"}, Number, `-0.5`},
		{"exponent", Cell{Text: "1e-7"}, Number, `1e-7`},
		{"zerofill", Cell{Text: "00042"}, Number, `42`},
		{"year", Cell{Text: "0000"}, Number, `0`},
		{"digits in a text", Cell{Text: "42"}, Text, `"42"`},
		{"object", Cell{Text: `{"gift": true}`}, JSON, `{"gift": true}`},
		{"broken object", Cell{Text: `{"gift"`}, JSON, `"{\"gift\""`},
		{"time", Cell{Text: "2026-12-01 10:00:00"}, Time, `"2026-12-01 10:00:00"`},
		{"binary", Cell{Text: "0x00ff"}, Binary, `"0x00ff"`},
		{"markup", Cell{Text: "<b>Zoë & co</b>\n"}, Text, `"<b>Zoë & co</b>\n"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := jsonValue(test.cell, test.kind)
			if err != nil || string(got) != test.want || !json.Valid(got) {
				t.Errorf("jsonValue() = %s, %v; want %s", got, err, test.want)
			}
		})
	}
}

func TestDistinctNames(t *testing.T) {
	for _, test := range []struct{ names, want string }{
		{"id name", "id name"},
		{"id id id", "id id_2 id_3"},
		{"id id id_2", "id id_3 id_2"},
		{"id id_2 id id_2", "id id_2 id_3 id_2_2"},
	} {
		var columns []ResultColumn
		for _, name := range strings.Fields(test.names) {
			columns = append(columns, ResultColumn{Name: name})
		}
		if got := distinctNames(columns); !reflect.DeepEqual(got, strings.Fields(test.want)) {
			t.Errorf("distinctNames(%s) = %v, want %s", test.names, got, test.want)
		}
	}
}

func TestUnknownFileFormat(t *testing.T) {
	if _, err := newRowFile("xml", nil); err == nil || !strings.Contains(err.Error(), `"xml"`) {
		t.Errorf("newRowFile() error = %v", err)
	}
}
