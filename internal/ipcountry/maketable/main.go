// Command maketable writes the tables of package ipcountry from the current IP to Country
// Lite of DB-IP, as the ip-location-db project publishes it in CSV. Run it with go generate.
package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	source        = "https://raw.githubusercontent.com/sapics/ip-location-db/main/dbip-country/dbip-country-%s.csv"
	downloadLimit = 5 * time.Minute
	filePermits   = 0o644
	// maxCountries is what the one byte of a record can number.
	maxCountries = 256
	unusedRange  = "  "
)

// keySizes are the bytes of an address that a table keeps.
var keySizes = map[string]int{"ipv4": 4, "ipv6": 8}

type addressRange struct {
	first, last netip.Addr
	country     string
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), downloadLimit)
	defer cancel()
	if err := makeTables(ctx); err != nil {
		slog.Error("tables_not_made", "error", err)
		os.Exit(1)
	}
}

func makeTables(ctx context.Context) error {
	ranges := map[string][]addressRange{}
	countries := []string{unusedRange}
	for version := range keySizes {
		downloaded, err := download(ctx, version)
		if err != nil {
			return err
		}
		ranges[version] = downloaded
		for _, one := range downloaded {
			countries = append(countries, one.country)
		}
	}
	slices.Sort(countries)
	return writeTables(ranges, slices.Compact(countries))
}

func writeTables(ranges map[string][]addressRange, countries []string) error {
	if len(countries) > maxCountries {
		return fmt.Errorf("invalid number of countries %d: expected at most %d", len(countries), maxCountries)
	}
	for version, size := range keySizes {
		if err := os.WriteFile(version+".table", tableOf(ranges[version], countries, size), filePermits); err != nil {
			return fmt.Errorf("write the table of %s: %w", version, err)
		}
	}
	return os.WriteFile("countries.txt", []byte(strings.Join(countries, "")), filePermits)
}

func download(ctx context.Context, version string) ([]addressRange, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(source, version), http.NoBody)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", version, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: got %s, expected 200", version, response.Status)
	}
	return rangesOf(csv.NewReader(response.Body))
}

// rangesOf reads lines of first address, last address and country.
func rangesOf(lines *csv.Reader) ([]addressRange, error) {
	lines.FieldsPerRecord = 3
	var ranges []addressRange
	for {
		line, err := lines.Read()
		if errors.Is(err, io.EOF) {
			return ranges, nil
		}
		if err != nil {
			return nil, err
		}
		one, err := rangeOf(line)
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, one)
	}
}

func rangeOf(line []string) (addressRange, error) {
	first, firstErr := netip.ParseAddr(line[0])
	last, lastErr := netip.ParseAddr(line[1])
	if err := errors.Join(firstErr, lastErr); err != nil {
		return addressRange{}, err
	}
	if len(line[2]) != len(unusedRange) {
		return addressRange{}, fmt.Errorf("invalid country %q: expected two letters", line[2])
	}
	return addressRange{first, last, line[2]}, nil
}

// tableOf writes a record where the country changes, and one for each gap between ranges.
// Of ranges that share their first keySize bytes, the first one counts.
func tableOf(ranges []addressRange, countries []string, keySize int) []byte {
	var table []byte
	var written []byte
	country := unusedRange
	add := func(first netip.Addr, next string) {
		key := first.AsSlice()[:keySize]
		if next == country || bytes.Equal(key, written) {
			return
		}
		number, _ := slices.BinarySearch(countries, next)
		table = append(append(table, key...), byte(number))
		written, country = key, next
	}
	for index, one := range ranges {
		add(one.first, one.country)
		after := one.last.Next()
		if after.IsValid() && (index+1 == len(ranges) || ranges[index+1].first != after) {
			add(after, unusedRange)
		}
	}
	return table
}
