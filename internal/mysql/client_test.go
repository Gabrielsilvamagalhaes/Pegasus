package mysql

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"

	driverlib "github.com/go-sql-driver/mysql"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// The behaviour against a server is tested in test/integration/mysql_test.go.

func TestServerOfReadsWhatVersionSays(t *testing.T) {
	cases := map[string]Server{
		"8.4.7":                 {"MySQL", "8.4"},
		"5.7.44-log":            {"MySQL", "5.7"},
		"10.11.6-MariaDB-1:deb": {"MariaDB", "10.11"},
		"odd":                   {"MySQL", "odd"},
	}
	for version, want := range cases {
		if got := serverOf(version); got != want {
			t.Errorf("serverOf(%q) = %+v, want %+v", version, got, want)
		}
	}
}

func TestOpenExplainsWhyThereIsNoConnection(t *testing.T) {
	refuse := func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("port closed") }
	settings := Settings{Address: "127.0.0.1", Port: 3306, User: "app", Password: "s3cret", Protection: Unprotected}
	_, err := Open(t.Context(), settings, refuse)
	var failure *Failure
	if !errors.As(err, &failure) || failure.Kind != Unreachable || failure.Params["address"] != "127.0.0.1:3306" {
		t.Fatalf("Open() error = %#v, want Unreachable at 127.0.0.1:3306", err)
	}
	settings.Protection, settings.Certificate = OwnCertificate, "/nonexistent.pem"
	if _, err := Open(t.Context(), settings, refuse); !isKind(err, NotEncrypted) {
		t.Errorf("Open() error = %v, want NotEncrypted", err)
	}
	settings.Protection = "maybe"
	if _, err := Open(t.Context(), settings, refuse); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("Open() error = %v, want the protection refused without the password", err)
	}
}

func TestFailureOfTellsWhatMySQLMeans(t *testing.T) {
	said := func(number uint16) error {
		return fmt.Errorf("run: %w", &driverlib.MySQLError{Number: number, Message: "why"})
	}
	cases := map[FailureKind]error{
		LoginRefused:   said(1045),
		Refused:        said(1146),
		ReadOnly:       said(1792),
		TooSlow:        context.DeadlineExceeded,
		Stopped:        context.Canceled,
		ConnectionLost: driverlib.ErrInvalidConn,
	}
	for kind, err := range cases {
		if got := failureOf(err); !isKind(got, kind) || !errors.Is(got, err) {
			t.Errorf("failureOf(%v) = %v, want %s", err, got, kind)
		}
	}
	var failure *Failure
	if !errors.As(failureOf(said(1146)), &failure) || failure.FailureCode() != "database.refused" ||
		!reflect.DeepEqual(failure.FailureParams(), map[string]string{"code": "1146", "message": "why"}) {
		t.Errorf("failure = %+v, want code 1146 and its message", failure)
	}
	if failureOf(nil) != nil {
		t.Error("failureOf(nil) is not nil")
	}
}

func text(value string) Cell { return Cell{Text: value} }

func orders() changeWriter {
	return changeWriter{
		ref: TableRef{Database: "shop", Name: "orders"}, backslashes: sqltext.BackslashEscapes,
		table: Table{Key: []string{"id"}, Columns: []Column{
			{Name: "id", Kind: Number, Family: "int"}, {Name: "status", Kind: Text, Family: "enum"},
			{Name: "shipped_at", Kind: Time, Family: "datetime"}, {Name: "weight", Kind: Number, Family: "float"},
			{Name: "token", Kind: Binary, Family: "binary"},
		}},
	}
}

func TestChangesAreWrittenAsSQL(t *testing.T) {
	key := []Value{{"id", text("7")}}
	cases := map[string]Change{
		"UPDATE `shop`.`orders` SET `status` = 'it''s' WHERE `id` = 7 AND `status` = 'paid'": {
			Kind: UpdateRow, Key: key, Before: []Value{{"status", text("paid")}}, After: []Value{{"status", text("it's")}},
		},
		"UPDATE `shop`.`orders` SET `shipped_at` = NULL WHERE `id` = 7 AND `shipped_at` IS NULL": {
			Kind: UpdateRow, Key: key, Before: []Value{{"shipped_at", Cell{IsNull: true}}}, After: []Value{{"shipped_at", Cell{IsNull: true}}},
		},
		"UPDATE `shop`.`orders` SET `weight` = 1.5 WHERE `id` = 7": {
			Kind: UpdateRow, Key: key, Before: []Value{{"weight", text("0.1")}}, After: []Value{{"weight", text("1.5")}},
		},
		"DELETE FROM `shop`.`orders` WHERE `id` = 7": {Kind: DeleteRow, Key: key},
		"INSERT INTO `shop`.`orders` () VALUES ()":   {Kind: InsertRow},
		"INSERT INTO `shop`.`orders` (`token`, `weight`) VALUES (0x00ff, '1 OR 1=1')": {
			Kind: InsertRow, After: []Value{{"token", text("0x00ff")}, {"weight", text("1 OR 1=1")}},
		},
	}
	for want, change := range cases {
		if got, err := orders().write(change); err != nil || got != want {
			t.Errorf("write() = %s, %v; want %s", got, err, want)
		}
	}
}

func TestChangesThatFindNoRowAreRefused(t *testing.T) {
	after := []Value{{"status", text("paid")}}
	cases := map[string]Change{
		"without a key":         {Kind: UpdateRow, After: after},
		"with an empty key":     {Kind: DeleteRow, Key: []Value{{"id", Cell{IsNull: true}}}},
		"with another key":      {Kind: DeleteRow, Key: []Value{{"status", text("paid")}}},
		"of an unknown column":  {Kind: UpdateRow, Key: []Value{{"id", text("7")}}, After: []Value{{"no", text("1")}}},
		"without values":        {Kind: UpdateRow, Key: []Value{{"id", text("7")}}},
		"of a kind that is not": {Kind: "drop", Key: []Value{{"id", text("7")}}},
	}
	for name, change := range cases {
		if got, err := orders().write(change); err == nil {
			t.Errorf("a change %s was written as %s", name, got)
		}
	}
	keyless := orders()
	keyless.table.Key = nil
	if _, err := keyless.write(Change{Kind: DeleteRow}); !isKind(err, NoKey) {
		t.Errorf("write() error = %v, want NoKey", err)
	}
}

func TestFiltersAreWrittenAsSQL(t *testing.T) {
	table := orders().table
	status, _ := table.column("status")
	cases := map[string]Selection{
		" WHERE `status` = 'a''b'":                    {Comparison: Is, Value: "a'b"},
		" WHERE `status` <> 'x'":                      {Comparison: IsNot, Value: "x"},
		" WHERE `status` IS NULL":                     {Comparison: IsNull},
		" WHERE `status` LIKE '%5|%|_||%' ESCAPE '|'": {Comparison: Contains, Value: "5%_|"},
	}
	for want, selection := range cases {
		if got, err := conditionOn(status, selection, sqltext.BackslashEscapes); err != nil || got != want {
			t.Errorf("conditionOn() = %s, %v; want %s", got, err, want)
		}
	}
	if _, err := conditionOn(status, Selection{Comparison: "OR 1=1"}, sqltext.BackslashEscapes); err == nil {
		t.Error("an unknown comparison was accepted")
	}
	order, err := orderOf(table, Selection{SortBy: "status", Descending: true})
	if err != nil || order != " ORDER BY `status` DESC, `id`" {
		t.Errorf("orderOf() = %q, %v", order, err)
	}
	if _, err := orderOf(table, Selection{SortBy: "1; DROP"}); err == nil {
		t.Error("an unknown column was accepted")
	}
}

func TestCellsShowWhatMySQLWrites(t *testing.T) {
	if got := shortened([]byte{0, 255}, Binary); got != text("0x00ff") {
		t.Errorf("binary cell = %+v", got)
	}
	if got := cellOf(nil, Text); got != (Cell{IsNull: true}) {
		t.Errorf("NULL cell = %+v", got)
	}
	long := strings.Repeat("a", maxCellBytes-1) + "é"
	got := shortened([]byte(long), Text)
	if !got.IsCut || got.Text != strings.Repeat("a", maxCellBytes-1) {
		t.Errorf("a long cell ends in %q, cut = %t", got.Text[len(got.Text)-3:], got.IsCut)
	}
	if whole := cellOf([]byte(long), Text); whole.Text != long {
		t.Error("cellOf() shortened a value")
	}
}

func TestPartsOfAnIndexAreJoined(t *testing.T) {
	got := joinParts([]Index{{"PRIMARY", []string{"a"}, true}, {"PRIMARY", []string{"b"}, true}, {"c", []string{"c"}, false}})
	want := []Index{{"PRIMARY", []string{"a", "b"}, true}, {"c", []string{"c"}, false}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("joinParts() = %+v, want %+v", got, want)
	}
}

func ExampleOpen() {
	closed := func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("refused") }
	settings := Settings{Address: "127.0.0.1", Port: 3306, User: "app", Protection: InsideSSH}
	_, err := Open(context.Background(), settings, closed)
	fmt.Println(err)
	// Output: mysql unreachable: reach the database: refused
}
