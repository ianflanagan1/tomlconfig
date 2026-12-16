package tomlconfig_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ianflanagan1/tomlconfig"
)

func mustData(t *testing.T, text string) tomlconfig.Data {
	t.Helper()

	data, err := tomlconfig.DataFromTOML(text)
	if err != nil {
		t.Fatalf("DataFromTOML() error = %v", err)
	}
	return data
}

func TestInvalidTOMLIsADecodeError(t *testing.T) {
	_, err := tomlconfig.DataFromTOML("name = \n")
	if err == nil {
		t.Fatal("DataFromTOML() error = nil, want a decode error")
	}
}

func TestAStringValueIsReadAsAString(t *testing.T) {
	data := mustData(t, "name = \"example\"\n")

	got, err := data.String("name")
	if err != nil {
		t.Fatalf("String() error = %v", err)
	}
	if got != "example" {
		t.Fatalf("String() = %q, want %q", got, "example")
	}
}

func TestAnIntegerValueIsReadAsAnInt(t *testing.T) {
	data := mustData(t, "port = 8080\n")

	got, err := data.Int("port")
	if err != nil {
		t.Fatalf("Int() error = %v", err)
	}
	if got != 8080 {
		t.Fatalf("Int() = %d, want %d", got, 8080)
	}
}

func TestABooleanValueIsReadAsABool(t *testing.T) {
	data := mustData(t, "enabled = true\n")

	got, err := data.Bool("enabled")
	if err != nil {
		t.Fatalf("Bool() error = %v", err)
	}
	if !got {
		t.Fatal("Bool() = false, want true")
	}
}

func TestAFloatValueIsReadAsAFloat(t *testing.T) {
	data := mustData(t, "ratio = 0.25\n")

	got, err := data.Float("ratio")
	if err != nil {
		t.Fatalf("Float() error = %v", err)
	}
	if got != 0.25 {
		t.Fatalf("Float() = %v, want %v", got, 0.25)
	}
}

func TestAnArrayOfStringsIsReadAsStrings(t *testing.T) {
	data := mustData(t, "names = [\"a\", \"b\"]\n")

	got, err := data.Strings("names")
	if err != nil {
		t.Fatalf("Strings() error = %v", err)
	}
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("Strings() = %q, want %q", got, []string{"a", "b"})
	}
}

func TestAnArrayOfIntegersIsReadAsInts(t *testing.T) {
	data := mustData(t, "ports = [80, 443]\n")

	got, err := data.Ints("ports")
	if err != nil {
		t.Fatalf("Ints() error = %v", err)
	}
	if !slices.Equal(got, []int{80, 443}) {
		t.Fatalf("Ints() = %v, want %v", got, []int{80, 443})
	}
}

func TestAnArrayOfFloatsIsReadAsFloats(t *testing.T) {
	data := mustData(t, "ratios = [0.5, 1.5]\n")

	got, err := data.Floats("ratios")
	if err != nil {
		t.Fatalf("Floats() error = %v", err)
	}
	if !slices.Equal(got, []float64{0.5, 1.5}) {
		t.Fatalf("Floats() = %v, want %v", got, []float64{0.5, 1.5})
	}
}

func TestAnArrayOfBooleansIsReadAsBools(t *testing.T) {
	data := mustData(t, "flags = [true, false]\n")

	got, err := data.Bools("flags")
	if err != nil {
		t.Fatalf("Bools() error = %v", err)
	}
	if !slices.Equal(got, []bool{true, false}) {
		t.Fatalf("Bools() = %v, want %v", got, []bool{true, false})
	}
}

func TestAnEmptyArrayIsReadAsAnEmptySlice(t *testing.T) {
	data := mustData(t, "names = []\n")

	got, err := data.Strings("names")
	if err != nil {
		t.Fatalf("Strings() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Strings() = %q, want none", got)
	}
}

func TestAnArrayOfTablesIsReadAsDataWhoseValuesCanBeRead(t *testing.T) {
	data := mustData(t, "[[servers]]\nhost = \"a\"\n[[servers]]\nhost = \"b\"\n")

	servers, err := data.Tables("servers")
	if err != nil {
		t.Fatalf("Tables() error = %v", err)
	}
	var hosts []string
	for _, server := range servers {
		host, err := server.String("host")
		if err != nil {
			t.Fatalf("String() error = %v", err)
		}
		hosts = append(hosts, host)
	}
	if !slices.Equal(hosts, []string{"a", "b"}) {
		t.Fatalf("hosts = %q, want %q", hosts, []string{"a", "b"})
	}
}

func TestAnOffsetDateTimeIsReadAsTheInstantWithItsOffset(t *testing.T) {
	data := mustData(t, "starts = 2026-12-02T09:30:00.5+01:00\n")

	got, err := data.DateTime("starts")
	if err != nil {
		t.Fatalf("DateTime() error = %v", err)
	}
	want := time.Date(2026, time.December, 2, 8, 30, 0, 500_000_000, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("DateTime() = %v, want the instant %v", got, want)
	}
	if _, offset := got.Zone(); offset != 3600 {
		t.Fatalf("DateTime() offset = %ds, want 3600s", offset)
	}
}

func TestAnArrayOfOffsetDateTimesIsReadAsDateTimes(t *testing.T) {
	data := mustData(t, "runs = [2026-12-02T09:30:00Z, 2026-12-03T09:30:00Z]\n")

	got, err := data.DateTimes("runs")
	if err != nil {
		t.Fatalf("DateTimes() error = %v", err)
	}
	want := []time.Time{
		time.Date(2026, time.December, 2, 9, 30, 0, 0, time.UTC),
		time.Date(2026, time.December, 3, 9, 30, 0, 0, time.UTC),
	}
	if len(got) != len(want) {
		t.Fatalf("DateTimes() = %v, want %v", got, want)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("DateTimes()[%d] = %v, want the instant %v", i, got[i], want[i])
		}
	}
}

func mustDate(t *testing.T, year int, month time.Month, day int) tomlconfig.Date {
	t.Helper()

	date, err := tomlconfig.DateFromParts(year, month, day)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	return date
}

func TestALocalDateThatNamesNoCalendarDateIsADecodeError(t *testing.T) {
	_, err := tomlconfig.DataFromTOML("holiday = 2026-02-29\n")
	if err == nil {
		t.Fatal("DataFromTOML() error = nil, want a decode error")
	}
}

func TestALocalDateIsReadAsADate(t *testing.T) {
	data := mustData(t, "holiday = 2026-12-25\n")

	got, err := data.Date("holiday")
	if err != nil {
		t.Fatalf("Date() error = %v", err)
	}
	if want := mustDate(t, 2026, time.December, 25); got != want {
		t.Fatalf("Date() = %+v, want %+v", got, want)
	}
}

func TestAnArrayOfLocalDatesIsReadAsDates(t *testing.T) {
	data := mustData(t, "holidays = [2026-12-25, 2027-01-01]\n")

	got, err := data.Dates("holidays")
	if err != nil {
		t.Fatalf("Dates() error = %v", err)
	}
	want := []tomlconfig.Date{
		mustDate(t, 2026, time.December, 25),
		mustDate(t, 2027, time.January, 1),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Dates() = %+v, want %+v", got, want)
	}
}

func TestATableIsReadAsDataWhoseValuesCanBeRead(t *testing.T) {
	data := mustData(t, "[server]\nhost = \"localhost\"\n")

	server, err := data.Table("server")
	if err != nil {
		t.Fatalf("Table() error = %v", err)
	}
	got, err := server.String("host")
	if err != nil {
		t.Fatalf("String() error = %v", err)
	}
	if got != "localhost" {
		t.Fatalf("String() = %q, want %q", got, "localhost")
	}
}

func TestAccessorFailures(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		read     func(tomlconfig.Data) error
		wantErr  error
		wantPath string
	}{
		{
			name:     "a missing string is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.String("name"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "name",
		},
		{
			name:     "an integer read as a string is ErrWrongType",
			text:     "name = 1\n",
			read:     func(d tomlconfig.Data) error { _, err := d.String("name"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "name",
		},
		{
			name:     "a missing integer is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Int("port"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "port",
		},
		{
			name:     "a float read as an integer is ErrWrongType",
			text:     "port = 1.5\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Int("port"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "port",
		},
		{
			name:     "a missing boolean is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Bool("enabled"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "enabled",
		},
		{
			name:     "a string read as a boolean is ErrWrongType",
			text:     "enabled = \"yes\"\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Bool("enabled"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "enabled",
		},
		{
			name:     "a missing table is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Table("server"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "server",
		},
		{
			name:     "a string read as a table is ErrWrongType",
			text:     "server = \"localhost\"\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Table("server"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "server",
		},
		{
			name:     "a missing float is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Float("ratio"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "ratio",
		},
		{
			name:     "an integer read as a float is ErrWrongType",
			text:     "ratio = 1\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Float("ratio"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "ratio",
		},
		{
			name:     "nan read as a float is ErrWrongType",
			text:     "ratio = nan\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Float("ratio"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "ratio",
		},
		{
			name:     "infinity read as a float is ErrWrongType",
			text:     "ratio = -inf\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Float("ratio"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "ratio",
		},
		{
			name:     "a missing array is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Strings("names"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "names",
		},
		{
			name:     "a string read as an array is ErrWrongType",
			text:     "names = \"a\"\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Strings("names"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "names",
		},
		{
			name:     "an element of the wrong type in strings is named by its index",
			text:     "names = [\"a\", 2]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Strings("names"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "names[1]",
		},
		{
			name:     "an element of the wrong type in integers is named by its index",
			text:     "ports = [1, 2.5]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Ints("ports"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "ports[1]",
		},
		{
			name:     "a non-finite element in floats is named by its index",
			text:     "ratios = [0.5, inf]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Floats("ratios"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "ratios[1]",
		},
		{
			name:     "an element of the wrong type in booleans is named by its index",
			text:     "flags = [\"true\"]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Bools("flags"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "flags[0]",
		},
		{
			name:     "an element that isn't a table in tables is named by its index",
			text:     "servers = [1]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Tables("servers"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "servers[0]",
		},
		{
			name:     "a missing date-time is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTime("starts"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "starts",
		},
		{
			name:     "a string read as a date-time is ErrWrongType",
			text:     "starts = \"2026-12-02T09:30:00Z\"\n",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTime("starts"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "starts",
		},
		{
			name:     "a local date-time, having no offset, read as a date-time is ErrWrongType",
			text:     "starts = 2026-12-02T09:30:00\n",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTime("starts"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "starts",
		},
		{
			name:     "a local date read as a date-time is ErrWrongType",
			text:     "starts = 2026-12-02\n",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTime("starts"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "starts",
		},
		{
			name:     "a local time read as a date-time is ErrWrongType",
			text:     "starts = 09:30:00\n",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTime("starts"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "starts",
		},
		{
			name:     "a local date-time element in date-times is named by its index",
			text:     "runs = [2026-12-02T09:30:00Z, 2026-12-03T09:30:00]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.DateTimes("runs"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "runs[1]",
		},
		{
			name:     "a missing date is ErrMissingKey",
			text:     "",
			read:     func(d tomlconfig.Data) error { _, err := d.Date("holiday"); return err },
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "holiday",
		},
		{
			name:     "a string read as a date is ErrWrongType",
			text:     "holiday = \"2026-12-25\"\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Date("holiday"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "holiday",
		},
		{
			name:     "a local date-time read as a date is ErrWrongType",
			text:     "holiday = 2026-12-25T00:00:00\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Date("holiday"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "holiday",
		},
		{
			name:     "an offset date-time read as a date is ErrWrongType",
			text:     "holiday = 2026-12-25T00:00:00Z\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Date("holiday"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "holiday",
		},
		{
			name:     "a local date-time element in dates is named by its index",
			text:     "holidays = [2026-12-25, 2027-01-01T00:00:00]\n",
			read:     func(d tomlconfig.Data) error { _, err := d.Dates("holidays"); return err },
			wantErr:  tomlconfig.ErrWrongType,
			wantPath: "holidays[1]",
		},
		{
			name: "a failure inside an array of tables names the key's full path",
			text: "[[servers]]\nhost = \"a\"\n[[servers]]\n",
			read: func(d tomlconfig.Data) error {
				servers, err := d.Tables("servers")
				if err != nil {
					return err
				}
				for _, server := range servers {
					if _, err := server.String("host"); err != nil {
						return err
					}
				}
				return nil
			},
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "servers[1].host",
		},
		{
			name: "a failure inside a table names the key's full path",
			text: "[server]\n[server.tls]\n",
			read: func(d tomlconfig.Data) error {
				server, err := d.Table("server")
				if err != nil {
					return err
				}
				tls, err := server.Table("tls")
				if err != nil {
					return err
				}
				_, err = tls.String("cert")
				return err
			},
			wantErr:  tomlconfig.ErrMissingKey,
			wantPath: "server.tls.cert",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.read(mustData(t, tt.text))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
			if !strings.HasPrefix(err.Error(), tt.wantPath+":") {
				t.Fatalf("error = %q, want it to start with %q", err, tt.wantPath+":")
			}
		})
	}
}

func TestParseKeyReturnsWhatParseMakesOfTheValueRead(t *testing.T) {
	data := mustData(t, "port = 8080\n")

	got, err := tomlconfig.ParseKey(data, "port", tomlconfig.Data.Int, func(port int) (string, error) {
		return "port " + strconv.Itoa(port), nil
	})
	if err != nil {
		t.Fatalf("ParseKey() error = %v", err)
	}
	if got != "port 8080" {
		t.Fatalf("ParseKey() = %q, want %q", got, "port 8080")
	}
}

func TestParseKeyNamesTheKeysFullPathInParsesError(t *testing.T) {
	errOutOfRange := errors.New("must be between 1 and 65535")
	server, err := mustData(t, "[server]\nport = 0\n").Table("server")
	if err != nil {
		t.Fatalf("Table() error = %v", err)
	}

	_, err = tomlconfig.ParseKey(server, "port", tomlconfig.Data.Int, func(int) (int, error) {
		return 0, errOutOfRange
	})
	if !errors.Is(err, errOutOfRange) {
		t.Fatalf("ParseKey() error = %v, want it to wrap %v", err, errOutOfRange)
	}
	if want := "server.port: must be between 1 and 65535"; err.Error() != want {
		t.Fatalf("ParseKey() error = %q, want %q", err, want)
	}
}

func TestParseKeyReturnsReadsErrorWithoutCallingParse(t *testing.T) {
	data := mustData(t, "")

	_, err := tomlconfig.ParseKey(data, "port", tomlconfig.Data.Int, func(int) (int, error) {
		t.Fatal("parse was called after read failed")
		return 0, nil
	})
	if !errors.Is(err, tomlconfig.ErrMissingKey) {
		t.Fatalf("ParseKey() error = %v, want ErrMissingKey", err)
	}
	if want := "port: missing key"; err.Error() != want {
		t.Fatalf("ParseKey() error = %q, want %q", err, want)
	}
}

func TestOneDataCanBeReadFromSeveralGoroutinesAtOnce(t *testing.T) {
	data := mustData(t, "name = \"example\"\n")

	var readers sync.WaitGroup
	for range 8 {
		readers.Go(func() {
			if _, err := data.String("name"); err != nil {
				t.Errorf("String() error = %v", err)
			}
		})
	}
	readers.Wait()
}
