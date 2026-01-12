// Package gharchive contains functions for downloading achive files from
// gharchive.org
package gharchive

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Download downloads an archive with the timestamp into the directory.
func Download(dir string, t Timestamp) error {
	f := file{dir: dir}

	exists, err := f.exists(t.filename())
	if err != nil || exists {
		return err
	}

	resp, err := http.Get(t.url())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("donwloading %s: %s", t.url(), resp.Status)
	}

	w, tmp, err := f.tempWriter(t.filename())
	if err != nil {
		return err
	}
	defer w.Close()

	if _, err := io.Copy(w, resp.Body); err != nil {
		return err
	}

	return f.commit(tmp, t.filename())
}

type file struct {
	dir string
}

func (f *file) exists(name string) (bool, error) {
	_, err := os.Stat(filepath.Join(f.dir, name))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (f *file) tempWriter(name string) (io.WriteCloser, string, error) {
	tmp := filepath.Join(f.dir, name+".tmp")
	fi, err := os.Create(tmp)
	return fi, tmp, err
}

func (f *file) commit(tmp, final string) error {
	return os.Rename(tmp, filepath.Join(f.dir, final))
}

// Timestamp represents archive file timestamp.
type Timestamp struct {
	Time time.Time
}

// String returns the gharchive.org archive file timestamp as "YYYY-MM-DD-H"
// where H is the hour (0-23). This method implements the flag.Value interface,
// allowing Timestamp to be used as a command-line flag.
func (t *Timestamp) String() string {
	return fmt.Sprintf(
		"%04d-%02d-%02d-%d",
		t.Time.Year(),
		t.Time.Month(),
		t.Time.Day(),
		t.Time.Hour(),
	)
}

// Set parses a timestamp string in "YYYY-MM-DD-HH" format and sets the
// receiver's Time field. This method implements the flag.Value interface,
// allowing Timestamp to be used as a command-line flag.
func (t *Timestamp) Set(value string) error {
	ts, err := time.Parse("2006-01-02-15", value)
	if err != nil {
		return err
	}
	*t = Timestamp{Time: ts}
	return nil
}

func (t *Timestamp) basename() string {
	return fmt.Sprintf("%s.json.gz", t)
}

func (t *Timestamp) filename() string {
	return t.basename()
}

func (t *Timestamp) url() string {
	return "https://data.gharchive.org/" + t.basename()
}

// TimestampsBetween returns timestamps for each hour between two times. t2 is
// not included.
func TimestampsBetween(t1, t2 time.Time) []Timestamp {
	start := t1.Truncate(time.Hour)
	end := t2.Truncate(time.Hour)

	var timestamps []Timestamp

	for t := start; t.Before(end); t = t.Add(time.Hour) {
		timestamps = append(timestamps, Timestamp{Time: t})
	}

	return timestamps
}
